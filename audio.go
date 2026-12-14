package main

import (
	"bytes"
	"context"
	"io"
	"time"

	"github.com/MrFoTog/sc-missile-alert/sounds"

	"github.com/ebitengine/oto/v3"
)

// Playback must return on cancellation.
type playFunc func(ctx context.Context, data []byte, loop bool) error

type loopReader struct {
	data   []byte
	offset int
}

func (r *loopReader) Read(p []byte) (int, error) {
	n := copy(p, r.data[r.offset:])
	r.offset += n
	if r.offset == len(r.data) {
		r.offset = 0
	}
	return n, nil
}

func newAudioPlayer(ctx context.Context) (playFunc, error) {
	audio, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:      sounds.SampleRate,
		ChannelCount:    2,
		Format:          oto.FormatSignedInt16LE,
		BufferSize:      30 * time.Millisecond,
		ApplicationName: "SC Missile Alert",
	})
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ready:
		if err := audio.Err(); err != nil {
			return nil, err
		}
	}

	return func(ctx context.Context, data []byte, loop bool) error {
		return playPCM(ctx, audio, data, loop)
	}, nil
}

func playPCM(ctx context.Context, audio *oto.Context, data []byte, loop bool) error {
	var source io.Reader = bytes.NewReader(data)
	interval := 10 * time.Millisecond
	if loop {
		source = &loopReader{data: data}
		interval = time.Second
	}
	player := audio.NewPlayer(source)
	player.Play()
	defer player.Pause()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for player.IsPlaying() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := audio.Err(); err != nil {
				return err
			}
		}
	}
	return player.Err()
}
