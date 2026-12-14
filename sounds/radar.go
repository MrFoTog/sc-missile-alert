package sounds

import "math"

func Radar() []byte {
	return render(0.5, radarChirp)
}

func radarChirp(t float64) float64 {
	local := math.Mod(t, 0.25)
	return 5097 * envelope(local, 0.16, 0.01) * math.Sin(2*math.Pi*(660+440*local)*t)
}
