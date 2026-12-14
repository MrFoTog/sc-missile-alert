package sounds

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestGeneratedClips(t *testing.T) {
	for name, clip := range map[string][]byte{
		"radar": Radar(), "lock": Lock(), "incoming": Incoming(),
	} {
		if len(clip) == 0 || len(clip)%4 != 0 {
			t.Fatalf("%s: invalid stereo PCM length %d", name, len(clip))
		}
		if !bytes.Equal(clip[:4], []byte{0, 0, 0, 0}) || !bytes.Equal(clip[len(clip)-4:], []byte{0, 0, 0, 0}) {
			t.Errorf("%v: loop must start and end in silence", name)
		}
		peak := 0
		for i := 0; i < len(clip); i += 4 {
			left := binary.LittleEndian.Uint16(clip[i:])
			right := binary.LittleEndian.Uint16(clip[i+2:])
			if left != right {
				t.Fatalf("%v: unequal channels at frame %d", name, i/4)
			}
			peak = max(peak, int(int16(left)))
		}
		if peak == 0 {
			t.Errorf("%v: no audible pulse", name)
		}
	}
}
