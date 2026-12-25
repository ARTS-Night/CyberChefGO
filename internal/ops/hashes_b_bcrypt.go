package ops

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strconv"
)

var hashesBBcryptEncoding = base64.NewEncoding("./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789").WithPadding(base64.NoPadding)

func hashesBBcryptCost(s string) (int, error) {
	if len(s) != 60 || (s[:4] != "$2a$" && s[:4] != "$2b$") || s[6] != '$' {
		return 0, fmt.Errorf("invalid bcrypt hash")
	}
	cost, e := strconv.Atoi(s[4:6])
	if e != nil || cost < 4 || cost > 31 {
		return 0, fmt.Errorf("invalid bcrypt cost")
	}
	salt, e := hashesBBcryptEncoding.DecodeString(s[7:29])
	if e != nil || len(salt) != 16 || hashesBBcryptEncoding.EncodeToString(salt) != s[7:29] {
		return 0, fmt.Errorf("invalid bcrypt salt")
	}
	digest, e := hashesBBcryptEncoding.DecodeString(s[29:])
	if e != nil || len(digest) != 23 || hashesBBcryptEncoding.EncodeToString(digest) != s[29:] {
		return 0, fmt.Errorf("invalid bcrypt digest")
	}
	return cost, nil
}
func hashesBBcryptExpand(c *blockciphersBlowfish, key, salt []byte) {
	word := func(data []byte, pos *int) uint32 {
		var x uint32
		for i := 0; i < 4; i++ {
			x = x<<8 | uint32(data[*pos])
			*pos = (*pos + 1) % len(data)
		}
		return x
	}
	k := 0
	for i := range c.p {
		c.p[i] ^= word(key, &k)
	}
	var l, r uint32
	n := 0
	update := func() (uint32, uint32) {
		if len(salt) > 0 {
			l ^= word(salt, &n)
			r ^= word(salt, &n)
		}
		l, r = c.encrypt(l, r)
		return l, r
	}
	for i := 0; i < 18; i += 2 {
		c.p[i], c.p[i+1] = update()
	}
	for i := range c.s {
		for j := 0; j < 256; j += 2 {
			c.s[i][j], c.s[i][j+1] = update()
		}
	}
}
func hashesBBcryptHash(ctx context.Context, password, salt []byte, cost int) string {
	blockciphersBlowfishOnce.Do(blockciphersBlowfishPi)
	c := new(blockciphersBlowfish)
	copy(c.p[:], blockciphersBlowfishInitial[:18])
	for i := range c.s {
		copy(c.s[i][:], blockciphersBlowfishInitial[18+i*256:18+(i+1)*256])
	}
	if len(password) > 72 {
		password = password[:72]
	}
	key := append(append([]byte{}, password...), 0)
	hashesBBcryptExpand(c, key, salt)
	for i := uint64(0); i < uint64(1)<<uint(cost); i++ {
		if i%64 == 0 && ctx.Err() != nil {
			return "" // the caller reports ctx.Err
		}
		hashesBBcryptExpand(c, key, nil)
		hashesBBcryptExpand(c, salt, nil)
	}
	data := []byte("OrpheanBeholderScryDoubt")
	for i := 0; i < 64; i++ {
		for j := 0; j < 24; j += 8 {
			l, r := c.encrypt(binary.BigEndian.Uint32(data[j:]), binary.BigEndian.Uint32(data[j+4:]))
			binary.BigEndian.PutUint32(data[j:], l)
			binary.BigEndian.PutUint32(data[j+4:], r)
		}
	}
	return hashesBBcryptEncoding.EncodeToString(data[:23])
}
func hashesBBcryptCompare(ctx context.Context, encoded string, password []byte) bool {
	cost, e := hashesBBcryptCost(encoded)
	if e != nil {
		return false
	}
	salt, e := hashesBBcryptEncoding.DecodeString(encoded[7:29])
	if e != nil {
		return false
	}
	return subtleBytesEqual([]byte(hashesBBcryptHash(ctx, password, salt, cost)), []byte(encoded[29:]))
}
