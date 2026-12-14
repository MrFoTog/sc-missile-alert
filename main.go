package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/MrFoTog/sc-missile-alert/telemetry"
)

type options struct {
	address string
	demo    bool
}

func main() {
	var opts options
	flag.StringVar(&opts.address, "addr", "127.0.0.1:2942", "Star Citizen telemetry address")
	flag.BoolVar(&opts.demo, "demo", false, "play all warning sounds and exit")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, opts); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, opts options) error {
	play, err := newAudioPlayer(ctx)
	if err != nil {
		return err
	}

	if opts.demo {
		return playDemo(ctx, play)
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	player := alertPlayer{ctx: ctx, play: play, onError: cancel}
	defer player.stop()
	tracker := warningTracker{onChange: player.transition}
	return listen(ctx, opts.address, func(frame *telemetry.TelemetryStreamResponse) {
		tracker.update(frame, time.Now())
	}, tracker.reset)
}

func playDemo(ctx context.Context, play playFunc) error {
	for _, def := range alerts {
		if def.sound == nil {
			continue
		}
		log.Print(def.name)
		plays := 1
		if def.loop {
			plays = 5
		}
		for range plays {
			if err := play(ctx, def.sound, false); err != nil {
				return err
			}
		}
	}
	return nil
}
