package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"hash"
	"math/bits"
)

func registerFinalD(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "Streebog", Name: "Streebog", Category: "Hashing", Description: "GOST R 34.11-2012 digest.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Digest length", Type: "option", Value: "256", Options: []string{"256", "512"}}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		s := engine.ArgString(args, 0, "256")
		if s != "256" && s != "512" {
			return nil, fmt.Errorf("invalid Streebog digest length %q", s)
		}
		return hashesAHashRunner(ctx, in, func() hash.Hash { return newFinalDStreebog(s == "256") }, "Hex")
	}})
	// Extend the existing operation without changing its implementation or its defaults.
	if original, ok := reg.Get("GOST_Hash"); ok && original.Supported {
		op := *original
		op.Ingredients = append([]engine.Ingredient(nil), original.Ingredients...)
		op.Ingredients[0].Options = append(append([]string(nil), original.Ingredients[0].Options...), "GOST R 34.11 (Streebog, 2012)")
		op.Description = "GOST R 34.11-94 and GOST R 34.11-2012 (Streebog) hashes."
		previous := original.Runner
		op.Runner = func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			algorithm := engine.ArgString(args, 0, "GOST 28147 (1994)")
			if algorithm != "GOST R 34.11 (Streebog, 2012)" {
				return previous(ctx, args, in, env)
			}
			s := engine.ArgString(args, 1, "256")
			if s != "256" && s != "512" {
				return nil, fmt.Errorf("invalid Streebog digest length %q", s)
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newFinalDStreebog(s == "256") }, "Hex")
		}
		reg.Register(op)
	}
}

type finalDStreebog struct {
	h, n, s [8]uint64
	buf     [64]byte
	used    int
	short   bool
}

func newFinalDStreebog(short bool) hash.Hash { d := &finalDStreebog{short: short}; d.Reset(); return d }
func (d *finalDStreebog) Reset() {
	d.h = [8]uint64{}
	d.n = [8]uint64{}
	d.s = [8]uint64{}
	d.used = 0
	if d.short {
		for i := range d.h {
			d.h[i] = 0x0101010101010101
		}
	}
}
func (d *finalDStreebog) Size() int {
	if d.short {
		return 32
	}
	return 64
}
func (d *finalDStreebog) BlockSize() int { return 64 }
func finalDAdd(x *[8]uint64, y [8]uint64) {
	var c uint64
	for i := range x {
		x[i], c = bits.Add64(x[i], y[i], c)
	}
}
func finalDLPS(a, b [8]uint64) (r [8]uint64) {
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			r[i] ^= finalDAx[j*256+int(byte((a[j]^b[j])>>uint(i*8)))]
		}
	}
	return
}
func finalDCompress(h *[8]uint64, n, m [8]uint64) {
	k := finalDLPS(*h, n)
	v := m
	for r := 0; r < 12; r++ {
		v = finalDLPS(v, k)
		var c [8]uint64
		copy(c[:], finalDC[r*8:r*8+8])
		k = finalDLPS(k, c)
	}
	for i := range h {
		h[i] ^= v[i] ^ k[i] ^ m[i]
	}
}
func (d *finalDStreebog) block(p []byte) {
	var m [8]uint64
	for i := range m {
		m[i] = binary.LittleEndian.Uint64(p[i*8:])
	}
	finalDCompress(&d.h, d.n, m)
	finalDAdd(&d.n, [8]uint64{512})
	finalDAdd(&d.s, m)
}
func (d *finalDStreebog) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		k := copy(d.buf[d.used:], p)
		d.used += k
		p = p[k:]
		if d.used == 64 {
			d.block(d.buf[:])
			d.used = 0
		}
	}
	return n, nil
}
func (d *finalDStreebog) Sum(b []byte) []byte {
	c := *d
	var block [64]byte
	copy(block[:], c.buf[:c.used])
	block[c.used] = 1
	var m [8]uint64
	for i := range m {
		m[i] = binary.LittleEndian.Uint64(block[i*8:])
	}
	finalDCompress(&c.h, c.n, m)
	finalDAdd(&c.n, [8]uint64{uint64(c.used) * 8})
	finalDAdd(&c.s, m)
	finalDCompress(&c.h, [8]uint64{}, c.n)
	finalDCompress(&c.h, [8]uint64{}, c.s)
	var out [64]byte
	for i, x := range c.h {
		binary.LittleEndian.PutUint64(out[i*8:], x)
	}
	if c.short {
		return append(b, out[32:]...)
	}
	return append(b, out[:]...)
}
