package main

import (
	"time"

	"github.com/MrFoTog/sc-missile-alert/telemetry"
)

func activeAlert(radar, missile int32) alert {
	switch missile {
	case 5:
		return missileIncoming
	case 3, 4, 6:
		return missileLock
	}
	switch radar {
	case 3, 4, 5, 6:
		return radarWarning
	}
	return noAlert
}

const warningClearDelay = 250 * time.Millisecond

type warningTracker struct {
	ship     string
	current  alert
	observed alert
	since    time.Time
	onChange func(previous, current alert)
}

func (t *warningTracker) reset() {
	previous := t.current
	*t = warningTracker{onChange: t.onChange}
	if previous != noAlert {
		t.onChange(previous, noAlert)
	}
}

func (t *warningTracker) update(frame *telemetry.TelemetryStreamResponse, now time.Time) {
	vehicle := frame.GetVehicle()
	state := vehicle.GetState()
	if vehicle != nil && (state == nil || state.GetName() != t.ship) {
		t.reset()
		t.ship = state.GetName()
	}

	observed := t.observed
	if panel := state.GetAnnunciators(); panel != nil {
		observed = activeAlert(panel.GetRadr(), panel.GetMisl())
	}
	t.observe(observed, now)
}

func (t *warningTracker) observe(warning alert, now time.Time) {
	if warning != t.observed {
		t.observed = warning
		t.since = now
	}
	if warning == t.current || (warning < t.current && now.Sub(t.since) < warningClearDelay) {
		return
	}
	previous := t.current
	t.current = warning
	t.onChange(previous, warning)
}
