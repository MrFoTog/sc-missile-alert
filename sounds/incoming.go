package sounds

import "math"

func Incoming() []byte {
	return render(0.34669, incomingTone)
}

func incomingTone(t float64) float64 {
	phase := 2 * math.Pi * 196 * t
	wave := 1200*math.Sin(phase-1.61) +
		960*math.Sin(2*phase+0.5) +
		1900*math.Sin(4*phase+2.83) +
		930*math.Sin(5*phase-1.34) +
		910*math.Sin(7*phase+1.38) +
		240*math.Sin(8*phase-2.84) +
		460*math.Sin(10*phase+0.46) +
		200*math.Sin(13*phase-0.33)
	return envelope(t, 0.245, 0.004) * (1.1 - 0.8*t) * wave
}
