package ops

import (
	"encoding/binary"
	"math/bits"
)

type hashesBArgonBlock [128]uint64

func hashesBBlake(data []byte, n int) []byte {
	h := newHashesABLAKE2b(n, nil)
	h.Write(data)
	return h.Sum(nil)
}
func hashesBLongHash(data []byte, n uint32) []byte {
	p := make([]byte, 4, len(data)+4)
	binary.LittleEndian.PutUint32(p, n)
	p = append(p, data...)
	if n <= 64 {
		return hashesBBlake(p, int(n))
	}
	v := hashesBBlake(p, 64)
	out := make([]byte, 0, n)
	for n > 64 {
		out = append(out, v[:32]...)
		n -= 32
		if n > 64 {
			v = hashesBBlake(v, 64)
		}
	}
	return append(out, hashesBBlake(v, int(n))...)
}
func hashesBArgonG(a, b, c, d *uint64) {
	f := func(x, y uint64) uint64 { return x + y + 2*uint64(uint32(x))*uint64(uint32(y)) }
	*a = f(*a, *b)
	*d = bits.RotateLeft64(*d^*a, -32)
	*c = f(*c, *d)
	*b = bits.RotateLeft64(*b^*c, -24)
	*a = f(*a, *b)
	*d = bits.RotateLeft64(*d^*a, -16)
	*c = f(*c, *d)
	*b = bits.RotateLeft64(*b^*c, -63)
}
func hashesBArgonRound(v *[16]uint64) {
	hashesBArgonG(&v[0], &v[4], &v[8], &v[12])
	hashesBArgonG(&v[1], &v[5], &v[9], &v[13])
	hashesBArgonG(&v[2], &v[6], &v[10], &v[14])
	hashesBArgonG(&v[3], &v[7], &v[11], &v[15])
	hashesBArgonG(&v[0], &v[5], &v[10], &v[15])
	hashesBArgonG(&v[1], &v[6], &v[11], &v[12])
	hashesBArgonG(&v[2], &v[7], &v[8], &v[13])
	hashesBArgonG(&v[3], &v[4], &v[9], &v[14])
}
func hashesBArgonFill(out, a, b *hashesBArgonBlock, xor bool) {
	var r, z hashesBArgonBlock
	for i := range r {
		r[i] = a[i] ^ b[i]
		z[i] = r[i]
	}
	for i := 0; i < 8; i++ {
		var v [16]uint64
		copy(v[:], z[i*16:i*16+16])
		hashesBArgonRound(&v)
		copy(z[i*16:i*16+16], v[:])
	}
	for i := 0; i < 8; i++ {
		var v [16]uint64
		for j := 0; j < 8; j++ {
			v[2*j] = z[16*j+2*i]
			v[2*j+1] = z[16*j+2*i+1]
		}
		hashesBArgonRound(&v)
		for j := 0; j < 8; j++ {
			z[16*j+2*i] = v[2*j]
			z[16*j+2*i+1] = v[2*j+1]
		}
	}
	for i := range z {
		x := z[i] ^ r[i]
		if xor {
			x ^= out[i]
		}
		out[i] = x
	}
}
func hashesBArgon2Key(password, salt []byte, iterations, memory uint32, threads uint8, keyLen uint32, mode int) []byte {
	return hashesBArgon2WithSecret(password, salt, nil, nil, iterations, memory, threads, keyLen, mode)
}

func hashesBArgon2WithSecret(password, salt, secret, associated []byte, iterations, memory uint32, threads uint8, keyLen uint32, mode int) []byte {
	p := uint32(threads)
	var init []byte
	put := func(n uint32) { var b [4]byte; binary.LittleEndian.PutUint32(b[:], n); init = append(init, b[:]...) }
	put(p)
	put(keyLen)
	put(memory)
	put(iterations)
	put(0x13)
	put(uint32(mode))
	put(uint32(len(password)))
	init = append(init, password...)
	put(uint32(len(salt)))
	init = append(init, salt...)
	put(uint32(len(secret)))
	init = append(init, secret...)
	put(uint32(len(associated)))
	init = append(init, associated...)
	h := hashesBBlake(init, 64)
	memory = memory / (4 * p) * (4 * p)
	segment := memory / (p * 4)
	laneLen := segment * 4
	blocks := make([]hashesBArgonBlock, memory)
	for lane := uint32(0); lane < p; lane++ {
		for j := uint32(0); j < 2; j++ {
			var suffix [8]byte
			binary.LittleEndian.PutUint32(suffix[:], j)
			binary.LittleEndian.PutUint32(suffix[4:], lane)
			b := hashesBLongHash(append(append([]byte{}, h...), suffix[:]...), 1024)
			for k := 0; k < 128; k++ {
				blocks[lane*laneLen+j][k] = binary.LittleEndian.Uint64(b[k*8:])
			}
		}
	}
	for pass := uint32(0); pass < iterations; pass++ {
		for slice := uint32(0); slice < 4; slice++ {
			for lane := uint32(0); lane < p; lane++ {
				independent := mode == 1 || (mode == 2 && pass == 0 && slice < 2)
				var zero, input, addresses hashesBArgonBlock
				input[0] = uint64(pass)
				input[1] = uint64(lane)
				input[2] = uint64(slice)
				input[3] = uint64(memory)
				input[4] = uint64(iterations)
				input[5] = uint64(mode)
				next := func() {
					input[6]++
					hashesBArgonFill(&addresses, &zero, &input, false)
					hashesBArgonFill(&addresses, &zero, &addresses, false)
				}
				start := uint32(0)
				if pass == 0 && slice == 0 {
					start = 2
					if independent {
						next()
					}
				}
				for i := start; i < segment; i++ {
					pos := slice*segment + i
					prev := (pos + laneLen - 1) % laneLen
					random := blocks[lane*laneLen+prev][0]
					if independent {
						if i%128 == 0 {
							next()
						}
						random = addresses[i%128]
					}
					refLane := uint32(random>>32) % p
					if pass == 0 && slice == 0 {
						refLane = lane
					}
					same := refLane == lane
					var area, startPos uint32
					if pass == 0 {
						if slice == 0 {
							area = i - 1
						} else {
							area = slice * segment
							if same {
								area += i - 1
							} else if i == 0 {
								area--
							}
						}
					} else {
						startPos = ((slice + 1) * segment) % laneLen
						area = laneLen - segment
						if same {
							area += i - 1
						} else if i == 0 {
							area--
						}
					}
					x := uint64(uint32(random))
					x = x * x >> 32
					x = uint64(area-1) - (uint64(area) * x >> 32)
					ref := (startPos + uint32(x)) % laneLen
					hashesBArgonFill(&blocks[lane*laneLen+pos], &blocks[lane*laneLen+prev], &blocks[refLane*laneLen+ref], pass != 0)
				}
			}
		}
	}
	final := blocks[laneLen-1]
	for lane := uint32(1); lane < p; lane++ {
		for j := range final {
			final[j] ^= blocks[lane*laneLen+laneLen-1][j]
		}
	}
	buf := make([]byte, 1024)
	for i, v := range final {
		binary.LittleEndian.PutUint64(buf[i*8:], v)
	}
	return hashesBLongHash(buf, keyLen)
}
