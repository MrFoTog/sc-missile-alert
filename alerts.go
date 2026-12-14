package main

import "github.com/MrFoTog/sc-missile-alert/sounds"

type alert int

// Ordered by increasing priority.
const (
	noAlert alert = iota
	radarWarning
	missileLock
	missileIncoming
)

type alertDefinition struct {
	name          string
	sound         []byte
	loop          bool
	fromClearOnly bool
}

var alerts = [...]alertDefinition{
	noAlert:         {name: "Alerts clear"},
	radarWarning:    {name: "Radar warning", sound: sounds.Radar(), fromClearOnly: true},
	missileLock:     {name: "Missile lock", sound: sounds.Lock(), loop: true},
	missileIncoming: {name: "Missile incoming", sound: sounds.Incoming(), loop: true},
}

func (a alert) String() string {
	return alerts[a].name
}
