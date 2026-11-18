package ops

import (
	"context"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
)

// Packed substitution sets from RFC 4357 appendix 11.1 and 11.2.
var blockciphersGOSTPacked = map[string]string{
	"E-TEST": "4cde389c2989efb6ffeb56c55ec29b029875613b113f896003970c798aa1d55de210ad43375db38eb42c77e7cd46cafad66a201f70f41ea4ab03f22165b844d8",
	"E-A":    "93eeb31b67475ada3e6a1d2f292c9c9588bd8170ba31d2ac1fd3f06e70890b08a5c0e78642f245c2e65b2943fca43459cb0fc8f104787f37dd15aebd519666e4",
	"E-B":    "80e7285041c57324b200c2ab1aadf6be349b94985d265d1305d1aec79cb2bb3129731c7ae75a4142a38c07d9cfffdf06db346a6f686e80fd7619e985fe4835ec",
	"E-C":    "10838ca7b126d994c750bb602d0101859b4548dad49d5ee205fa122ff2a8240e483b97fc5e7233368fc9c651ecd7e5bba96e6a4d7aeff019661cafc333b47d78",
	"E-D":    "fb110831c6c5c00a23be8f66a40c93f86cfad21f4fe725eb5e60ae90025dbb2477a671dc9dd23a83e84b64c5d084574915994cb7ba33e9ad897ffd523128167e",
	"D-TEST": "4e5764d1ab8dcbbf941a7a4d2cd11010d6a057358d38f2f70f49d15aea2f8d9462ee4309b3f4a6a218c698e3c17ce57e706b0966f7023c8b5595bf2839b32ecc",
	"D-A":    "a57477d14ffa66e354c7424a60ecb41982909d751d4fc90b3b122f547908a0afd13e1a38c7b181c6e65605870325ebfe9c6df86d2eabde20ba893c92f8d353bc",
}

type blockciphersGOST89 struct {
	k [32]uint32
	s [8][16]byte
}

func blockciphersNewGOST89(key []byte, name string) (*blockciphersGOST89, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("GOST key must be 32 bytes")
	}
	c := new(blockciphersGOST89)
	if name == "E-Z" {
		c.s = blockciphersMagmaS
	} else {
		p, ok := blockciphersGOSTPacked[name]
		if !ok {
			return nil, fmt.Errorf("unsupported GOST S-box %q", name)
		}
		data, e := hex.DecodeString(p)
		if e != nil {
			return nil, e
		}
		for x := 0; x < 16; x++ {
			for j := 0; j < 4; j++ {
				v := data[x*4+j]
				c.s[j*2][x] = v >> 4
				c.s[j*2+1][x] = v & 15
			}
		}
	}
	for i := 0; i < 32; i++ {
		j := i % 8
		if i >= 24 {
			j = 7 - j
		}
		c.k[i] = binary.LittleEndian.Uint32(key[4*j:])
	}
	return c, nil
}
func (*blockciphersGOST89) BlockSize() int            { return 8 }
func (c *blockciphersGOST89) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }
func (c *blockciphersGOST89) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }
func (c *blockciphersGOST89) crypt(dst, src []byte, dec bool) {
	a, b := binary.LittleEndian.Uint32(src), binary.LittleEndian.Uint32(src[4:])
	for i := 0; i < 32; i++ {
		j := i
		if dec {
			j = 31 - i
		}
		x := a + c.k[j]
		var y uint32
		for n := 0; n < 8; n++ {
			y |= uint32(c.s[n][(x>>uint(4*n))&15]) << uint(4*n)
		}
		a, b = b^bits.RotateLeft32(y, 11), a
	}
	binary.LittleEndian.PutUint32(dst, b)
	binary.LittleEndian.PutUint32(dst[4:], a)
}
func blockciphersGOSTCounter(ctx context.Context, c cipher.Block, b, iv []byte) ([]byte, error) {
	var state, stream [8]byte
	c.Encrypt(state[:], iv)
	a, bv := binary.LittleEndian.Uint32(state[:]), binary.LittleEndian.Uint32(state[4:])
	out := make([]byte, len(b))
	for pos := 0; pos < len(b); pos += 8 {
		if pos%65536 == 0 {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
		}
		a += 0x01010101
		old := bv
		bv += 0x01010104
		if bv < old {
			bv++
		}
		binary.LittleEndian.PutUint32(state[:], a)
		binary.LittleEndian.PutUint32(state[4:], bv)
		c.Encrypt(stream[:], state[:])
		for i := 0; i < 8 && pos+i < len(b); i++ {
			out[pos+i] = b[pos+i] ^ stream[i]
		}
	}
	return out, nil
}
