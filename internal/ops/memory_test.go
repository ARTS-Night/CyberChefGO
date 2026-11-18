package ops

import (
	"context"
	"io"
	"runtime"
	"sync"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
)

type memoryZeroReader struct {
	remaining int64
	value     byte
}

func (r *memoryZeroReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	for i := range p {
		p[i] = r.value
	}
	r.remaining -= int64(len(p))
	return len(p), nil
}
func TestMemoryStreaming(t *testing.T) {
	if testing.Short() {
		t.Skip("96 MiB streaming memory checks")
	}
	key := map[string]any{"option": "Hex", "string": "000102030405060708090a0b0c0d0e0f"}
	iv := map[string]any{"option": "Hex", "string": "101112131415161718191a1b1c1d1e1f"}
	rcKey := map[string]any{"option": "UTF8", "string": "key"}
	cases := []struct {
		name, id string
		args     []any
		fill     byte
	}{
		{"MD4", "MD4", nil, 0}, {"SHA0", "SHA0", nil, 0}, {"SHA2", "SHA2", nil, 0},
		{"CRC32", "CRC_Checksum", []any{"CRC-32"}, 0},
		{"AES-CTR", "AES_Encrypt", []any{key, iv, "CTR", "Raw", "Raw"}, 0},
		{"AES-CBC", "AES_Encrypt", []any{key, iv, "CBC", "Raw", "Raw"}, 0},
		{"RC4", "RC4", []any{rcKey, "UTF8", "Hex"}, 0},
		{"To Hex", "To_Hex", []any{"None"}, 0}, {"From Hex", "From_Hex", nil, '0'},
		{"To Base64", "To_Base64", nil, 0}, {"From Base64", "From_Base64", nil, 'A'},
		{"Gzip", "Gzip", nil, 0},
	}
	reg := NewRegistry()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtime.GC()
			var base runtime.MemStats
			runtime.ReadMemStats(&base)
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
			stream, err := reg.GetMust(tc.id).Runner(context.Background(), tc.args, engine.NewStream(&memoryZeroReader{remaining: 96 << 20, value: tc.fill}, 96<<20), nil)
			if err == nil {
				_, err = io.Copy(io.Discard, stream.Reader)
				stream.Close()
			}
			close(done)
			wg.Wait()
			if err != nil {
				t.Fatal(err)
			}
			if peak > base.HeapAlloc+32<<20 {
				t.Fatalf("heap grew by %d bytes", peak-base.HeapAlloc)
			}
		})
	}
}
