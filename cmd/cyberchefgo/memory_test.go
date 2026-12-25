package main

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// Showing results over and over must not keep the old ones.
func TestResultsDoNotAccumulate(t *testing.T) {
	h := newHarness(t)
	h.u.autoBake.Value = false
	var m runtime.MemStats
	heap := func() int64 { runtime.GC(); runtime.ReadMemStats(&m); return int64(m.HeapAlloc) }
	show := func(n int) {
		for i := range n {
			h.u.showOutput(output{preview: []byte(fmt.Sprint(i) + strings.Repeat("x\n", 32<<10)), size: 64 << 10})
			h.frames(1)
		}
	}
	show(10)
	before := heap()
	show(100)
	if grown := heap() - before; grown > 8<<20 {
		t.Errorf("heap grew by %d MB over 100 results", grown>>20)
	}
	runtime.KeepAlive(h)
}
