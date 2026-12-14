package main

import (
	"context"
	"log"
)

type alertPlayer struct {
	ctx     context.Context
	play    playFunc
	onError func(error)
	cancel  context.CancelFunc
	done    chan struct{}
}

func (player *alertPlayer) stop() {
	if player.cancel != nil {
		player.cancel()
		<-player.done
		player.cancel = nil
	}
}

func (player *alertPlayer) transition(previous, warning alert) {
	player.stop()
	log.Print(warning)
	def := alerts[warning]
	if def.sound == nil {
		return
	}
	if def.fromClearOnly && previous != noAlert {
		return
	}
	ctx, cancel := context.WithCancel(player.ctx)
	player.cancel = cancel
	done := make(chan struct{})
	player.done = done
	go func() {
		defer close(done)
		if ctx.Err() != nil {
			return
		}
		if err := player.play(ctx, def.sound, def.loop); err != nil && err != ctx.Err() {
			player.onError(err)
		}
	}()
}
