// Package sounds generates signed 16-bit little-endian stereo PCM.
package sounds

import (
	"encoding/binary"
	"math"
)

const SampleRate = 48000

func render(seconds float64, wave func(float64) float64) []byte {
	frames := int(math.Round(seconds * SampleRate))
	data := make([]byte, frames*4)
	for i := range frames {
		sample := uint16(int16(math.Round(wave(float64(i) / SampleRate))))
		binary.LittleEndian.PutUint16(data[4*i:], sample)
		binary.LittleEndian.PutUint16(data[4*i+2:], sample)
	}
	return data
}

// Fade pulse edges to prevent clicks.
func envelope(t, duration, fade float64) float64 {
	return max(0, min(1, t/fade, (duration-t)/fade))
}
