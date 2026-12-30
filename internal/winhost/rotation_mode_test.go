package winhost

import (
	"testing"
	"unsafe"
)

func TestRotationMode(t *testing.T) {
	if unsafe.Sizeof(rotationMode{}) != 220 || unsafe.Offsetof(rotationMode{}.Orientation) != 84 || unsafe.Offsetof(rotationMode{}.Width) != 172 {
		t.Fatal("incorrect DEVMODEW layout")
	}
	for i := uint32(0); i < 4; i++ {
		original := rotationMode{Orientation: i, Width: 1920, Height: 1080, Frequency: 165, BitsPerPel: 32}
		if i%2 == 1 {
			original.Width, original.Height = original.Height, original.Width
		}
		mode := original
		for step := uint32(1); step <= 4; step++ {
			next, err := nextRotation(mode)
			if err != nil || next.Orientation != (i+step)%4 || next.Width != mode.Height || next.Height != mode.Width || next.Frequency != original.Frequency || next.BitsPerPel != original.BitsPerPel {
				t.Fatalf("bad rotation from %d at step %d: %+v %v", i, step, next, err)
			}
			mode = next
		}
		if mode.Orientation != original.Orientation || mode.Width != original.Width || mode.Height != original.Height {
			t.Fatal("four rotations did not restore original geometry")
		}
	}
	if _, err := nextRotation(rotationMode{}); err == nil {
		t.Fatal("invalid mode accepted")
	}
}

func TestCenteredWindowPosition(t *testing.T) {
	for _, work := range [][4]int32{{0, 0, 1080, 1880}, {-1080, 0, 0, 1880}, {0, -1080, 1920, -40}} {
		x, y, ok := centeredWindowPosition(work, [4]int32{10, 20, 810, 620})
		if !ok || x != work[0]+(work[2]-work[0]-800)/2 || y != work[1]+(work[3]-work[1]-600)/2 {
			t.Fatalf("incorrect center %v: %d %d %v", work, x, y, ok)
		}
	}
	if _, _, ok := centeredWindowPosition([4]int32{0, 0, 1080, 1880}, [4]int32{0, 0, 1200, 600}); ok {
		t.Fatal("oversized window must remain native-managed")
	}
}
