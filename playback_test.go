package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

type playbackEvent struct {
	data []byte
	loop bool
}

func blockingPlayer(t *testing.T, ctx context.Context) (*alertPlayer, <-chan playbackEvent, <-chan playbackEvent) {
	started, stopped := make(chan playbackEvent, 10), make(chan playbackEvent, 10)
	player := &alertPlayer{
		ctx: ctx,
		play: func(ctx context.Context, data []byte, loop bool) error {
			event := playbackEvent{data, loop}
			started <- event
			<-ctx.Done()
			stopped <- event
			return ctx.Err()
		},
	}
	t.Cleanup(player.stop)
	return player, started, stopped
}

func expectPlayback(t *testing.T, events <-chan playbackEvent, want alert, loop bool) {
	t.Helper()
	select {
	case got := <-events:
		if !bytes.Equal(got.data, alerts[want].sound) || got.loop != loop {
			t.Fatalf("got %d-byte clip (loop=%v), want %v (loop=%v)", len(got.data), got.loop, want, loop)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %v", want)
	}
}

func TestPlaybackInterrupts(t *testing.T) {
	player, started, stopped := blockingPlayer(t, t.Context())
	player.transition(noAlert, radarWarning)
	expectPlayback(t, started, radarWarning, false)
	player.transition(radarWarning, missileLock)
	expectPlayback(t, stopped, radarWarning, false)
	expectPlayback(t, started, missileLock, true)
	player.transition(missileLock, missileIncoming)
	expectPlayback(t, stopped, missileLock, true)
	expectPlayback(t, started, missileIncoming, true)
	player.transition(missileIncoming, missileLock)
	expectPlayback(t, stopped, missileIncoming, true)
	expectPlayback(t, started, missileLock, true)
	player.transition(missileLock, noAlert)
	expectPlayback(t, stopped, missileLock, true)
}

func TestRadarPlaybackDoesNotLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan playbackEvent, 2)
		player := alertPlayer{
			ctx: t.Context(),
			play: func(_ context.Context, data []byte, loop bool) error {
				started <- playbackEvent{data, loop}
				return nil
			},
		}
		defer player.stop()
		tracker := warningTracker{onChange: player.transition}
		radar := warningFrame("ship", 4, 1)
		tracker.update(radar, time.Now())
		expectPlayback(t, started, radarWarning, false)
		synctest.Wait()
		tracker.update(radar, time.Now())
		synctest.Wait()
		if len(started) != 0 {
			t.Fatal("unchanged radar warning played again")
		}
		tracker.reset()
		tracker.update(radar, time.Now())
		expectPlayback(t, started, radarWarning, false)
	})
}

func TestShipChangeRestartsSameWarning(t *testing.T) {
	player, started, stopped := blockingPlayer(t, t.Context())
	tracker := warningTracker{onChange: player.transition}
	now := time.Now()
	tracker.update(warningFrame("first", 4, 1), now)
	expectPlayback(t, started, radarWarning, false)
	tracker.update(warningFrame("second", 4, 1), now)
	expectPlayback(t, stopped, radarWarning, false)
	expectPlayback(t, started, radarWarning, false)
}

func TestPlaybackStopsOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	player, started, stopped := blockingPlayer(t, ctx)
	player.transition(noAlert, missileIncoming)
	expectPlayback(t, started, missileIncoming, true)
	cancel()
	expectPlayback(t, stopped, missileIncoming, true)
}

func TestIncomingSurvivesBriefTelemetryDrops(t *testing.T) {
	player, started, stopped := blockingPlayer(t, t.Context())
	tracker := warningTracker{onChange: player.transition}
	now := time.Now()
	incoming := warningFrame("ship", 4, 5)
	radar := warningFrame("ship", 4, 1)
	tracker.update(incoming, now)
	expectPlayback(t, started, missileIncoming, true)
	tracker.update(radar, now.Add(10*time.Millisecond))
	tracker.update(incoming, now.Add(20*time.Millisecond))
	now = now.Add(40 * time.Millisecond)
	tracker.update(radar, now)
	tracker.update(radar, now.Add(warningClearDelay-time.Millisecond))
	select {
	case <-stopped:
		t.Fatal("brief telemetry drop canceled playback")
	default:
	}
	tracker.update(radar, now.Add(warningClearDelay))
	expectPlayback(t, stopped, missileIncoming, true)
}

func TestRadarPlaybackSuppressedAfterMissileWarnings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		player, started, stopped := blockingPlayer(t, t.Context())
		for _, missile := range []alert{missileLock, missileIncoming} {
			player.transition(noAlert, missile)
			expectPlayback(t, started, missile, true)
			player.transition(missile, radarWarning)
			expectPlayback(t, stopped, missile, true)
			synctest.Wait()
			if len(started) != 0 {
				t.Fatalf("radar played after %v", missile)
			}
		}
	})
}

func TestPlaybackFailureCancelsSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		failure := errors.New("audio device failed")
		player := alertPlayer{
			ctx:     ctx,
			onError: cancel,
			play:    func(context.Context, []byte, bool) error { return failure },
		}
		defer player.stop()
		player.transition(noAlert, missileIncoming)
		synctest.Wait()
		if got := context.Cause(ctx); got != failure {
			t.Fatalf("got %v, want %v", got, failure)
		}
	})
}
