package engine

import (
	"runtime"
	"testing"
)

func TestReleaseMemory(t *testing.T) {
	big := make([]byte, 2*releaseAbove)
	for i := 0; i < len(big); i += 4096 {
		big[i] = 1
	}
	big = nil
	ReleaseMemory()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	if resident := m.HeapSys - m.HeapReleased; resident > releaseAbove {
		t.Errorf("%d MB still resident", resident>>20)
	}
}
