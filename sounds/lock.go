package sounds

import "math"

func Lock() []byte {
	return render(0.23077, lockTone)
}

func lockTone(t float64) float64 {
	phase := 2 * math.Pi * 784 * t
	return envelope(t, 0.110, 0.005) * (3950 - 4400*t) *
		(math.Sin(phase-1.79) + 0.065*math.Sin(3*phase+0.48))
}
