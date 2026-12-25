package engine

import (
	"runtime"
	"runtime/debug"
)

// releaseAbove is the heap a finished bake may leave resident without a release.
const releaseAbove = 200 << 20

// ReleaseMemory gives memory back to the system after a large bake, instead of
// whenever the collector next runs. Call it when the result is no longer held.
func ReleaseMemory() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	if m.HeapSys-m.HeapReleased > releaseAbove {
		debug.FreeOSMemory()
	}
}
