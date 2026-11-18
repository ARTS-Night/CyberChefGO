package ops

import (
	"io"
	"runtime"
	"sync"
	"testing"
	"time"
)

type memoryZeroReader struct{ remaining int64 }

func (r *memoryZeroReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	clear(p)
	r.remaining -= int64(len(p))
	return len(p), nil
}

func TestMemoryMD4Stream(t *testing.T) {
	if testing.Short() {
		t.Skip("96 MiB streaming memory check")
	}
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	var peak uint64
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				if m.HeapAlloc > peak {
					peak = m.HeapAlloc
				}
			}
		}
	}()
	_, err := io.CopyBuffer(newHashesAMD4(), &memoryZeroReader{remaining: 96 << 20}, make([]byte, 32<<10))
	close(done)
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if peak > baseline.HeapAlloc+32<<20 {
		t.Fatalf("heap grew by %d bytes", peak-baseline.HeapAlloc)
	}
}
