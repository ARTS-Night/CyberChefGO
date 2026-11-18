package ops

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestFinalCQRKnownVector(t *testing.T) {
	v, d, e := finalCQRData([]byte("HELLO WORLD"), 1)
	if e != nil || v != 1 {
		t.Fatal(v, e)
	}
	want, _ := hex.DecodeString("205b0b78d172dc4d4340ec11ec11ec11")
	if !bytes.Equal(d, want) {
		t.Fatalf("data %x", d)
	}
	ecc := finalCQRRS(d, 10)
	want, _ = hex.DecodeString("c4232777ebd7e7e25d17")
	if !bytes.Equal(ecc, want) {
		t.Fatalf("ECC: %x", ecc)
	}
	for i := 0; i < 10; i++ {
		x := finalCQRPower(i)
		v := byte(0)
		for _, b := range append(append([]byte{}, d...), ecc...) {
			v = finalCQRGFMul(v, x) ^ b
		}
		if v != 0 {
			t.Fatalf("syndrome %d = %x", i, v)
		}
	}
}

func TestFinalCQRRoundTrip(t *testing.T) {
	for _, n := range []int{1, 20, 100, 300, 700, 1400, 2300} {
		for level := 0; level < 4; level++ {
			input := bytes.Repeat([]byte("a"), n)
			v, data, e := finalCQRData(input, level)
			if e != nil {
				continue
			}
			raw := finalCQRInterleave(v, level, data)
			for mask := 0; mask < 8; mask++ {
				q := finalCQRNew(v)
				q.format(level, mask)
				q.place(raw, mask)
				got, e := finalCQRReadMatrix(q.val)
				if e != nil || !bytes.Equal(got, input) {
					t.Fatalf("size %d version %d level %d mask %d: %v", n, v, level, mask, e)
				}
			}
		}
	}
}
func TestFinalCQRErrorCorrection(t *testing.T) {
	data := []byte("error correction test")
	ec := finalCQRRS(data, 12)
	p := append(append([]byte{}, data...), ec...)
	p[0] ^= 17
	p[5] ^= 128
	p[len(p)-1] ^= 1
	if e := finalCQRFix(p, 12); e != nil || !bytes.Equal(p[:len(data)], data) {
		t.Fatalf("repair %x: %v", p, e)
	}
}
func TestFinalCQRImageRoundTrip(t *testing.T) {
	for _, s := range []int{1, 2, 5} {
		args := []any{"PNG", s, 4, "Quartile"}
		png, e := finalCTestRun(t, "Generate_QR_Code", args, []byte("HELLO WORLD"))
		if e != nil {
			t.Fatal(e)
		}
		out, e := finalCTestRun(t, "Parse_QR_Code", nil, png)
		if e != nil || string(out) != "HELLO WORLD" {
			t.Fatalf("scale %d: %q %v", s, out, e)
		}
	}
}
func TestFinalCQRAllVersionBlocks(t *testing.T) {
	for v := 1; v <= 40; v++ {
		for level := 0; level < 4; level++ {
			p := finalCQRBlocks[v-1][level]
			capacity := p[1]*p[2] + p[3]*p[4]
			data := make([]byte, capacity)
			if v < 10 {
				copy(data, []byte{0x40, 0x14, 0x10})
			} else {
				copy(data, []byte{0x40, 0x00, 0x14, 0x10})
			}
			raw := finalCQRInterleave(v, level, data)
			for mask := 0; mask < 8; mask++ {
				q := finalCQRNew(v)
				q.format(level, mask)
				q.place(raw, mask)
				got, e := finalCQRReadMatrix(q.val)
				if e != nil || string(got) != "A" {
					t.Fatalf("version %d level %d mask %d: %q %v", v, level, mask, got, e)
				}
			}
		}
	}
}
func TestFinalCQRCorrectionCapacity(t *testing.T) {
	for _, ec := range []int{7, 10, 18, 30} {
		data := bytes.Repeat([]byte{0x31, 0x57, 0x9a, 0xc1}, 25)
		orig := append(append([]byte{}, data...), finalCQRRS(data, ec)...)
		for n := 1; n <= ec/2; n++ {
			damaged := append([]byte{}, orig...)
			for k := 0; k < n; k++ {
				damaged[(k*13)%len(damaged)] ^= byte(19 + k)
			}
			if e := finalCQRFix(damaged, ec); e != nil || !bytes.Equal(damaged, orig) {
				t.Fatalf("ec %d errors %d: %v", ec, n, e)
			}
		}
	}
}
