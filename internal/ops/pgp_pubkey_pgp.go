package ops

import (
	"bytes"
	"compress/zlib"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math/big"
	"strings"
	"time"
)

type pgpKey struct {
	pub     *rsa.PublicKey
	priv    *rsa.PrivateKey
	body    []byte
	id      []byte
	fp      []byte
	name    string
	created time.Time
}
type pgpPacket struct {
	tag  byte
	body []byte
}

func pgpPacketEncode(tag byte, b []byte) []byte {
	out := []byte{0xc0 | tag}
	n := len(b)
	if n < 192 {
		out = append(out, byte(n))
	} else if n < 8384 {
		n -= 192
		out = append(out, byte(n/256+192), byte(n))
	} else {
		out = append(out, 255, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	return append(out, b...)
}
func pgpPackets(b []byte) ([]pgpPacket, error) {
	var out []pgpPacket
	for len(b) > 0 {
		c := b[0]
		b = b[1:]
		if c&128 == 0 {
			return nil, fmt.Errorf("invalid packet header")
		}
		var tag byte
		var n int
		if c&64 != 0 {
			tag = c & 63
			if len(b) < 1 {
				return nil, io.ErrUnexpectedEOF
			}
			x := int(b[0])
			b = b[1:]
			switch {
			case x < 192:
				n = x
			case x < 224:
				if len(b) < 1 {
					return nil, io.ErrUnexpectedEOF
				}
				n = (x-192)*256 + int(b[0]) + 192
				b = b[1:]
			case x == 255:
				if len(b) < 4 {
					return nil, io.ErrUnexpectedEOF
				}
				n = int(binary.BigEndian.Uint32(b))
				b = b[4:]
			default:
				return nil, fmt.Errorf("partial packet lengths unsupported")
			}
		} else {
			tag = (c >> 2) & 15
			k := c & 3
			if k == 3 {
				n = len(b)
			} else {
				size := 1 << k
				if len(b) < size {
					return nil, io.ErrUnexpectedEOF
				}
				for _, v := range b[:size] {
					n = n*256 + int(v)
				}
				b = b[size:]
			}
		}
		if n < 0 || n > len(b) {
			return nil, io.ErrUnexpectedEOF
		}
		out = append(out, pgpPacket{tag, b[:n]})
		b = b[n:]
	}
	return out, nil
}
func pgpMPI(n *big.Int) []byte {
	b := n.Bytes()
	return append([]byte{byte(n.BitLen() >> 8), byte(n.BitLen())}, b...)
}
func pgpReadMPI(b []byte) (*big.Int, []byte, error) {
	if len(b) < 2 {
		return nil, nil, io.ErrUnexpectedEOF
	}
	bits := int(binary.BigEndian.Uint16(b))
	n := (bits + 7) / 8
	if n > len(b)-2 {
		return nil, nil, io.ErrUnexpectedEOF
	}
	v := new(big.Int).SetBytes(b[2 : 2+n])
	if v.BitLen() != bits {
		return nil, nil, fmt.Errorf("invalid MPI")
	}
	return v, b[2+n:], nil
}
func pgpCRC(b []byte) uint32 {
	c := uint32(0xb704ce)
	for _, v := range b {
		c ^= uint32(v) << 16
		for i := 0; i < 8; i++ {
			c <<= 1
			if c&0x1000000 != 0 {
				c ^= 0x1864cfb
			}
		}
	}
	return c & 0xffffff
}
func pgpArmor(kind string, b []byte) []byte {
	s := base64.StdEncoding.EncodeToString(b)
	var o strings.Builder
	fmt.Fprintf(&o, "-----BEGIN %s-----\n\n", kind)
	for len(s) > 64 {
		o.WriteString(s[:64] + "\n")
		s = s[64:]
	}
	o.WriteString(s + "\n")
	c := pgpCRC(b)
	fmt.Fprintf(&o, "=%s\n-----END %s-----\n", base64.StdEncoding.EncodeToString([]byte{byte(c >> 16), byte(c >> 8), byte(c)}), kind)
	return []byte(o.String())
}
func pgpUnarmor(b []byte, kind string) ([]byte, error) {
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	begin := "-----BEGIN " + kind + "-----"
	i := strings.Index(s, begin)
	if i < 0 {
		return nil, fmt.Errorf("missing %s armor", kind)
	}
	s = s[i+len(begin):]
	j := strings.Index(s, "\n\n")
	if j < 0 {
		return nil, fmt.Errorf("invalid armor headers")
	}
	s = s[j+2:]
	end := "-----END " + kind + "-----"
	j = strings.Index(s, end)
	if j < 0 {
		return nil, fmt.Errorf("missing armor end")
	}
	var data, check string
	for _, line := range strings.Split(s[:j], "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "=") {
			check = line[1:]
		} else {
			data += line
		}
	}
	raw, e := base64.StdEncoding.DecodeString(data)
	if e != nil {
		return nil, e
	}
	if check != "" {
		c, e := base64.StdEncoding.DecodeString(check)
		v := pgpCRC(raw)
		if e != nil || len(c) != 3 || c[0] != byte(v>>16) || c[1] != byte(v>>8) || c[2] != byte(v) {
			return nil, fmt.Errorf("armor CRC mismatch")
		}
	}
	return raw, nil
}
func pgpS2K(password, salt []byte, count int) []byte {
	m := append(append([]byte{}, salt...), password...)
	if count < len(m) {
		count = len(m)
	}
	h := sha256.New()
	for count > 0 {
		n := len(m)
		if n > count {
			n = count
		}
		h.Write(m[:n])
		count -= n
	}
	return h.Sum(nil)
}
func pgpPubKeyRead(s, pass string, private bool) ([]*pgpKey, error) {
	kind := "PGP PUBLIC KEY BLOCK"
	if private || !strings.Contains(s, "-----BEGIN "+kind) {
		kind = "PGP PRIVATE KEY BLOCK"
	}
	raw, e := pgpUnarmor([]byte(s), kind)
	if e != nil {
		return nil, e
	}
	ps, e := pgpPackets(raw)
	if e != nil {
		return nil, e
	}
	var keys []*pgpKey
	var k *pgpKey
	for _, p := range ps {
		switch p.tag {
		case 6, 5:
			if len(p.body) < 6 || p.body[0] != 4 || p.body[5] != 1 {
				return nil, fmt.Errorf("only version 4 RSA keys supported")
			}
			n, rest, e := pgpReadMPI(p.body[6:])
			if e != nil {
				return nil, e
			}
			ex, rest, e := pgpReadMPI(rest)
			if e != nil || !ex.IsInt64() || ex.Int64() < 3 || ex.Int64() > 2147483647 || n.Sign() <= 0 {
				return nil, fmt.Errorf("invalid RSA key")
			}
			pos := len(p.body) - len(rest)
			body := p.body[:pos]
			if len(body) > 65535 {
				return nil, fmt.Errorf("key too large")
			}
			h := sha1.New()
			h.Write([]byte{0x99, byte(len(body) >> 8), byte(len(body))})
			h.Write(body)
			fp := h.Sum(nil)
			k = &pgpKey{pub: &rsa.PublicKey{N: n, E: int(ex.Int64())}, body: body, fp: fp, id: fp[12:], created: time.Unix(int64(binary.BigEndian.Uint32(body[1:5])), 0)}
			keys = append(keys, k)
			if private {
				if p.tag != 5 || len(rest) < 1 {
					return nil, fmt.Errorf("private key required")
				}
				var sec []byte
				switch rest[0] {
				case 0:
					if len(rest) < 3 {
						return nil, io.ErrUnexpectedEOF
					}
					sec = rest[1 : len(rest)-2]
					var sum uint16
					for _, v := range sec {
						sum += uint16(v)
					}
					if sum != binary.BigEndian.Uint16(rest[len(rest)-2:]) {
						return nil, fmt.Errorf("secret key checksum mismatch")
					}
				case 254:
					if len(rest) < 29 || rest[1] != 9 || rest[2] != 3 || rest[3] != 8 {
						return nil, fmt.Errorf("unsupported secret key protection")
					}
					count := (16 + int(rest[12]&15)) << ((rest[12] >> 4) + 6)
					block, _ := aes.NewCipher(pgpS2K([]byte(pass), rest[4:12], count))
					sec = make([]byte, len(rest)-29)
					cipher.NewCFBDecrypter(block, rest[13:29]).XORKeyStream(sec, rest[29:])
					if len(sec) < 20 {
						return nil, fmt.Errorf("invalid protected key")
					}
					h := sha1.Sum(sec[:len(sec)-20])
					if subtle.ConstantTimeCompare(h[:], sec[len(sec)-20:]) != 1 {
						return nil, fmt.Errorf("incorrect passphrase or corrupt key")
					}
					sec = sec[:len(sec)-20]
				default:
					return nil, fmt.Errorf("unsupported secret key protection")
				}
				d, r, e := pgpReadMPI(sec)
				if e != nil {
					return nil, e
				}
				a, r, e := pgpReadMPI(r)
				if e != nil {
					return nil, e
				}
				b, r, e := pgpReadMPI(r)
				if e != nil {
					return nil, e
				}
				_, r, e = pgpReadMPI(r)
				if e != nil || len(r) != 0 {
					return nil, fmt.Errorf("invalid RSA secret key")
				}
				k.priv = &rsa.PrivateKey{PublicKey: *k.pub, D: d, Primes: []*big.Int{a, b}}
				if e = k.priv.Validate(); e != nil {
					return nil, e
				}
			}
		case 13:
			if k != nil && k.name == "" {
				k.name = string(p.body)
			}
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no PGP key")
	}
	return keys, nil
}
func pgpPubKeyGenerate(_ []byte, args []any) ([]byte, error) {
	bits := 0
	switch engine.ArgString(args, 0, "RSA-1024") {
	case "RSA-1024":
		bits = 1024
	case "RSA-2048":
		bits = 2048
	case "RSA-4096":
		bits = 4096
	default:
		return nil, fmt.Errorf("only RSA keys supported")
	}
	k, e := rsa.GenerateKey(rand.Reader, bits)
	if e != nil {
		return nil, e
	}
	now := uint32(time.Now().Unix())
	body := []byte{4, byte(now >> 24), byte(now >> 16), byte(now >> 8), byte(now), 1}
	body = append(body, pgpMPI(k.N)...)
	body = append(body, pgpMPI(big.NewInt(int64(k.E)))...)
	name := engine.ArgString(args, 2, "")
	email := engine.ArgString(args, 3, "")
	if email != "" {
		name += " <" + email + ">"
	}
	if name == "" {
		name = "OpenPGP user"
	}
	uid := pgpPacketEncode(13, []byte(name))
	certData := append([]byte{0x99, byte(len(body) >> 8), byte(len(body))}, body...)
	certData = append(certData, 0xb4, byte(len(name)>>24), byte(len(name)>>16), byte(len(name)>>8), byte(len(name)))
	certData = append(certData, []byte(name)...)
	sig, e := pgpSignature(k, certData, 0x13)
	if e != nil {
		return nil, e
	}
	pub := append(pgpPacketEncode(6, body), uid...)
	pub = append(pub, sig...)
	sec := append(pgpMPI(k.D), pgpMPI(k.Primes[0])...)
	sec = append(sec, pgpMPI(k.Primes[1])...)
	sec = append(sec, pgpMPI(new(big.Int).ModInverse(k.Primes[0], k.Primes[1]))...)
	pass := engine.ArgString(args, 1, "")
	secret := append([]byte{}, body...)
	if pass == "" {
		var sum uint16
		for _, v := range sec {
			sum += uint16(v)
		}
		secret = append(secret, 0)
		secret = append(secret, sec...)
		secret = append(secret, byte(sum>>8), byte(sum))
	} else {
		salt := make([]byte, 8)
		iv := make([]byte, 16)
		if _, e = rand.Read(salt); e != nil {
			return nil, e
		}
		if _, e = rand.Read(iv); e != nil {
			return nil, e
		}
		h := sha1.Sum(sec)
		sec = append(sec, h[:]...)
		block, _ := aes.NewCipher(pgpS2K([]byte(pass), salt, 65536))
		cipher.NewCFBEncrypter(block, iv).XORKeyStream(sec, sec)
		secret = append(secret, 254, 9, 3, 8)
		secret = append(secret, salt...)
		secret = append(secret, 96)
		secret = append(secret, iv...)
		secret = append(secret, sec...)
	}
	priv := append(pgpPacketEncode(5, secret), uid...)
	priv = append(priv, sig...)
	return bytes.TrimSpace(append(append(pgpArmor("PGP PRIVATE KEY BLOCK", priv), '\n'), pgpArmor("PGP PUBLIC KEY BLOCK", pub)...)), nil
}
func pgpSignature(k *rsa.PrivateKey, data []byte, typ byte) ([]byte, error) {
	now := uint32(time.Now().Unix())
	hashed := []byte{4, typ, 1, 8, 0, 6, 5, 2, byte(now >> 24), byte(now >> 16), byte(now >> 8), byte(now)}
	h := sha256.New()
	h.Write(data)
	h.Write(hashed)
	h.Write([]byte{4, 255, 0, 0, 0, byte(len(hashed))})
	digest := h.Sum(nil)
	s, e := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, digest)
	if e != nil {
		return nil, e
	}
	body := append(hashed, 0, 0, digest[0], digest[1])
	body = append(body, pgpMPI(new(big.Int).SetBytes(s))...)
	return pgpPacketEncode(2, body), nil
}
func pgpVerifySig(k *pgpKey, data, body []byte) (time.Time, error) {
	if len(body) < 10 || body[0] != 4 || body[2] != 1 || (body[3] != 8 && body[3] != 2) {
		return time.Time{}, fmt.Errorf("unsupported signature")
	}
	n := int(binary.BigEndian.Uint16(body[4:6]))
	if n > len(body)-8 {
		return time.Time{}, io.ErrUnexpectedEOF
	}
	hashed := body[:6+n]
	pos := 6 + n
	un := int(binary.BigEndian.Uint16(body[pos:]))
	pos += 2
	if un > len(body)-pos-2 {
		return time.Time{}, io.ErrUnexpectedEOF
	}
	pos += un
	var digest []byte
	trailer := []byte{4, 255, byte(len(hashed) >> 24), byte(len(hashed) >> 16), byte(len(hashed) >> 8), byte(len(hashed))}
	var hash crypto.Hash
	if body[3] == 8 {
		h := sha256.New()
		h.Write(data)
		h.Write(hashed)
		h.Write(trailer)
		digest = h.Sum(nil)
		hash = crypto.SHA256
	} else {
		h := sha1.New()
		h.Write(data)
		h.Write(hashed)
		h.Write(trailer)
		digest = h.Sum(nil)
		hash = crypto.SHA1
	}
	if !bytes.Equal(digest[:2], body[pos:pos+2]) {
		return time.Time{}, fmt.Errorf("signature digest mismatch")
	}
	v, r, e := pgpReadMPI(body[pos+2:])
	if e != nil || len(r) != 0 {
		return time.Time{}, fmt.Errorf("invalid signature MPI")
	}
	if v.BitLen() > k.pub.Size()*8 {
		return time.Time{}, fmt.Errorf("invalid signature size")
	}
	if e = rsa.VerifyPKCS1v15(k.pub, hash, digest, v.FillBytes(make([]byte, k.pub.Size()))); e != nil {
		return time.Time{}, e
	}
	var ts uint32
	for p := body[6 : 6+n]; len(p) > 1; {
		l := int(p[0])
		if l == 0 || l >= len(p) {
			break
		}
		if p[1] == 2 && l == 5 {
			ts = binary.BigEndian.Uint32(p[2:6])
		}
		p = p[1+l:]
	}
	return time.Unix(int64(ts), 0), nil
}
func pgpPubKeyReport(k *pgpKey, t time.Time, b []byte) []byte {
	return []byte(fmt.Sprintf("Signed by %s\nPGP key ID: %08X\nPGP fingerprint: %x\nSigned on %s\n----------------------------------\n%s", k.name, binary.BigEndian.Uint32(k.id[4:]), k.fp, t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"), b))
}
func pgpCanonical(b []byte) []byte {
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return []byte(strings.Join(lines, "\r\n"))
}
func pgpPubKeySign(b []byte, args []any) ([]byte, error) {
	ks, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), engine.ArgString(args, 1, ""), true)
	if e != nil {
		return nil, e
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	sig, e := pgpSignature(ks[0].priv, pgpCanonical([]byte(s)), 1)
	if e != nil {
		return nil, e
	}
	lines := strings.Split(s, "\n")
	for i := range lines {
		if strings.HasPrefix(lines[i], "-") {
			lines[i] = "- " + lines[i]
		}
	}
	return []byte("-----BEGIN PGP SIGNED MESSAGE-----\nHash: SHA256\n\n" + strings.Join(lines, "\n") + "\n" + string(pgpArmor("PGP SIGNATURE", sig))), nil
}
func pgpPubKeyVerify(b []byte, args []any) ([]byte, error) {
	ks, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), "", false)
	if e != nil {
		return nil, e
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.HasPrefix(s, "-----BEGIN PGP SIGNED MESSAGE-----\n") {
		return nil, fmt.Errorf("invalid clear signature")
	}
	i := strings.Index(s, "\n\n")
	j := strings.Index(s, "\n-----BEGIN PGP SIGNATURE-----")
	if i < 0 || j < i {
		return nil, fmt.Errorf("invalid clear signature")
	}
	lines := strings.Split(s[i+2:j], "\n")
	for i := range lines {
		if strings.HasPrefix(lines[i], "- ") {
			lines[i] = lines[i][2:]
		}
	}
	plain := []byte(strings.Join(lines, "\n"))
	raw, e := pgpUnarmor([]byte(s[j+1:]), "PGP SIGNATURE")
	if e != nil {
		return nil, e
	}
	ps, e := pgpPackets(raw)
	if e != nil || len(ps) != 1 || ps[0].tag != 2 || len(ps[0].body) < 2 || ps[0].body[1] != 1 {
		return nil, fmt.Errorf("invalid signature packet")
	}
	t, e := pgpVerifySig(ks[0], pgpCanonical(plain), ps[0].body)
	if e != nil {
		return nil, e
	}
	return pgpPubKeyReport(ks[0], t, plain), nil
}
func pgpPubKeyEncrypt(b []byte, args []any, sign bool) ([]byte, error) {
	idx := 0
	var signer *pgpKey
	if sign {
		ks, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), engine.ArgString(args, 1, ""), true)
		if e != nil {
			return nil, e
		}
		signer = ks[0]
		idx = 2
	}
	ks, e := pgpPubKeyRead(engine.ArgString(args, idx, ""), "", false)
	if e != nil {
		return nil, e
	}
	key := make([]byte, 32)
	if _, e = rand.Read(key); e != nil {
		return nil, e
	}
	session := append([]byte{9}, key...)
	var sum uint16
	for _, v := range key {
		sum += uint16(v)
	}
	session = append(session, byte(sum>>8), byte(sum))
	enc, e := rsa.EncryptPKCS1v15(rand.Reader, ks[0].pub, session)
	if e != nil {
		return nil, e
	}
	pk := append([]byte{3}, ks[0].id...)
	pk = append(pk, 1)
	pk = append(pk, pgpMPI(new(big.Int).SetBytes(enc))...)
	literal := append([]byte{'b', 0, 0, 0, 0, 0}, b...)
	payload := pgpPacketEncode(11, literal)
	if sign {
		one := append([]byte{3, 0, 8, 1}, signer.id...)
		one = append(one, 1)
		sig, e := pgpSignature(signer.priv, b, 0)
		if e != nil {
			return nil, e
		}
		payload = append(pgpPacketEncode(4, one), payload...)
		payload = append(payload, sig...)
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	if _, e = zw.Write(payload); e != nil {
		return nil, e
	}
	if e = zw.Close(); e != nil {
		return nil, e
	}
	payload = pgpPacketEncode(8, append([]byte{2}, z.Bytes()...))
	prefix := make([]byte, 18)
	if _, e = rand.Read(prefix[:16]); e != nil {
		return nil, e
	}
	copy(prefix[16:], prefix[14:16])
	plain := append(prefix, payload...)
	plain = append(plain, 0xd3, 0x14)
	h := sha1.Sum(plain)
	plain = append(plain, h[:]...)
	block, _ := aes.NewCipher(key)
	cipher.NewCFBEncrypter(block, make([]byte, 16)).XORKeyStream(plain, plain)
	data := append(pgpPacketEncode(1, pk), pgpPacketEncode(18, append([]byte{1}, plain...))...)
	return pgpArmor("PGP MESSAGE", data), nil
}
func pgpPubKeyDecrypt(b []byte, args []any, verify bool) ([]byte, error) {
	idx := 0
	var signer *pgpKey
	if verify {
		ks, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), "", false)
		if e != nil {
			return nil, e
		}
		signer = ks[0]
		idx = 1
	}
	ks, e := pgpPubKeyRead(engine.ArgString(args, idx, ""), engine.ArgString(args, idx+1, ""), true)
	if e != nil {
		return nil, e
	}
	raw, e := pgpUnarmor(b, "PGP MESSAGE")
	if e != nil {
		return nil, e
	}
	ps, e := pgpPackets(raw)
	if e != nil {
		return nil, e
	}
	var key, encrypted []byte
	for _, p := range ps {
		if p.tag == 1 && len(p.body) > 10 && p.body[0] == 3 && p.body[9] == 1 && (bytes.Equal(p.body[1:9], ks[0].id) || bytes.Equal(p.body[1:9], make([]byte, 8))) {
			v, r, err := pgpReadMPI(p.body[10:])
			if err != nil || len(r) != 0 || v.BitLen() > ks[0].pub.Size()*8 {
				return nil, fmt.Errorf("invalid session key")
			}
			session, err := rsa.DecryptPKCS1v15(rand.Reader, ks[0].priv, v.FillBytes(make([]byte, ks[0].pub.Size())))
			if err == nil && len(session) >= 3 {
				size := 0
				if session[0] == 7 {
					size = 16
				} else if session[0] == 9 {
					size = 32
				}
				if len(session) == size+3 && size > 0 {
					var sum uint16
					for _, v := range session[1 : 1+size] {
						sum += uint16(v)
					}
					if sum == binary.BigEndian.Uint16(session[1+size:]) {
						key = session[1 : 1+size]
					}
				}
			}
		}
		if p.tag == 18 && len(p.body) > 1 && p.body[0] == 1 {
			encrypted = p.body[1:]
		}
	}
	if len(key) == 0 || len(encrypted) < 40 {
		return nil, fmt.Errorf("missing supported encrypted data or session key")
	}
	block, _ := aes.NewCipher(key)
	plain := make([]byte, len(encrypted))
	cipher.NewCFBDecrypter(block, make([]byte, 16)).XORKeyStream(plain, encrypted)
	h := sha1.Sum(plain[:len(plain)-20])
	if subtle.ConstantTimeCompare(h[:], plain[len(plain)-20:]) != 1 || !bytes.Equal(plain[len(plain)-22:len(plain)-20], []byte{0xd3, 0x14}) || !bytes.Equal(plain[14:16], plain[16:18]) {
		return nil, fmt.Errorf("encrypted data integrity check failed")
	}
	payload := plain[18 : len(plain)-22]
	for depth := 0; depth < 4; depth++ {
		ps, e = pgpPackets(payload)
		if e != nil {
			return nil, e
		}
		if len(ps) == 1 && ps[0].tag == 8 {
			if len(ps[0].body) < 1 || ps[0].body[0] != 2 {
				return nil, fmt.Errorf("unsupported compression")
			}
			zr, e := zlib.NewReader(bytes.NewReader(ps[0].body[1:]))
			if e != nil {
				return nil, e
			}
			payload, e = io.ReadAll(io.LimitReader(zr, engine.Unlimited))
			zr.Close()
			if e != nil || len(payload) > engine.Unlimited {
				return nil, fmt.Errorf("invalid or oversized compressed data")
			}
			continue
		}
		break
	}
	var msg, sig []byte
	for _, p := range ps {
		if p.tag == 11 {
			if len(p.body) < 6 || int(p.body[1])+6 > len(p.body) {
				return nil, fmt.Errorf("invalid literal data")
			}
			msg = p.body[6+int(p.body[1]):]
		} else if p.tag == 2 {
			sig = p.body
		}
	}
	if msg == nil {
		return nil, fmt.Errorf("missing literal data")
	}
	if verify {
		if len(sig) < 2 || sig[1] != 0 {
			return nil, fmt.Errorf("missing supported signature")
		}
		t, e := pgpVerifySig(signer, msg, sig)
		if e != nil {
			return nil, e
		}
		return pgpPubKeyReport(signer, t, msg), nil
	}
	return msg, nil
}
func pgpPubKeyParse(b []byte, _ []any) ([]byte, error) {
	ks, e := pgpPubKeyRead(string(b), "", false)
	if e != nil {
		return nil, e
	}
	var out strings.Builder
	for _, k := range ks {
		fmt.Fprintf(&out, "PGP Key\n  Key ID: %X\n  Fingerprint: %X\n  Algorithm: RSA\n  Created: %s\n", k.id, k.fp, k.created.UTC().Format(time.RFC3339))
		if k.name != "" {
			fmt.Fprintf(&out, "  User ID: %s\n", k.name)
		}
	}
	return []byte(out.String()), nil
}
func pgpPubKeyArgs(names ...string) []engine.Ingredient {
	out := make([]engine.Ingredient, len(names))
	for i, n := range names {
		typ := "text"
		if strings.Contains(n, "passphrase") || strings.Contains(n, "password") {
			typ = "string"
		}
		out[i] = engine.Ingredient{Name: n, Type: typ, Value: ""}
	}
	return out
}
