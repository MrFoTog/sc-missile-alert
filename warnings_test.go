package main

import (
	"testing"
	"time"

	"github.com/MrFoTog/sc-missile-alert/telemetry"
)

func TestActiveAlert(t *testing.T) {
	tests := []struct {
		radar, missile int32
		want           alert
	}{
		{1, 1, noAlert},
		{3, 1, radarWarning},
		{4, 1, radarWarning},
		{5, 0, radarWarning},
		{6, 0, radarWarning},
		{4, 3, missileLock},
		{4, 4, missileLock},
		{4, 5, missileIncoming},
		{4, 6, missileLock},
		{1, 6, missileLock},
		{1, 5, missileIncoming},
		{99, 99, noAlert},
	}
	for _, tt := range tests {
		if got := activeAlert(tt.radar, tt.missile); got != tt.want {
			t.Errorf("radar=%d missile=%d: got %v, want %v", tt.radar, tt.missile, got, tt.want)
		}
	}
}

func TestWarningTracker(t *testing.T) {
	var got alert
	tracker := warningTracker{onChange: func(_, current alert) { got = current }}
	now := time.Unix(1, 0)
	steps := []struct {
		name  string
		frame *telemetry.TelemetryStreamResponse
		want  alert
	}{
		{"lock", warningFrame("ship", 1, 6), missileLock},
		{"launch", warningFrame("ship", 1, 5), missileIncoming},
		{"missing vehicle", &telemetry.TelemetryStreamResponse{}, missileIncoming},
		{"missing panel", &telemetry.TelemetryStreamResponse{Vehicle: &telemetry.VehicleFrame{State: &telemetry.VehicleState{Name: "ship"}}}, missileIncoming},
		{"pending downgrade", warningFrame("ship", 1, 6), missileIncoming},
		{"change ship", warningFrame("other", 4, 1), radarWarning},
		{"new lock", warningFrame("other", 4, 6), missileLock},
		{"leave ship", &telemetry.TelemetryStreamResponse{Vehicle: &telemetry.VehicleFrame{}}, noAlert},
	}
	for _, step := range steps {
		tracker.update(step.frame, now)
		if got != step.want {
			t.Fatalf("%s: got %v, want %v", step.name, got, step.want)
		}
		now = now.Add(time.Millisecond)
	}
}

func warningFrame(name string, radar, missile int32) *telemetry.TelemetryStreamResponse {
	return &telemetry.TelemetryStreamResponse{Vehicle: &telemetry.VehicleFrame{State: &telemetry.VehicleState{
		Name:         name,
		Annunciators: &telemetry.VehicleAnnunciator{Radr: radar, Misl: missile},
	}}}
}

func TestWarningPriorityAndClearing(t *testing.T) {
	var got alert
	tracker := warningTracker{onChange: func(_, current alert) { got = current }}
	var now time.Time
	steps := []struct {
		advance     time.Duration
		input, want alert
	}{
		{0, missileLock, missileLock},
		{0, noAlert, missileLock},
		{warningClearDelay, noAlert, noAlert},
		{0, missileIncoming, missileIncoming},
		{0, noAlert, missileIncoming},
		// A different downgrade restarts the delay.
		{time.Millisecond, missileLock, missileIncoming},
		{warningClearDelay - time.Millisecond, missileLock, missileIncoming},
		{time.Millisecond, missileLock, missileLock},
		{time.Millisecond, noAlert, missileLock},
		{warningClearDelay, noAlert, noAlert},
	}
	for index, step := range steps {
		now = now.Add(step.advance)
		tracker.observe(step.input, now)
		if got != step.want {
			t.Fatalf("step %d: got %v, want %v", index, got, step.want)
		}
	}
}
