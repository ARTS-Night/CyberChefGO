package ops

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
	"golang.org/x/crypto/openpgp/clearsign"
	"golang.org/x/crypto/openpgp/packet"
	"io"
	"sort"
	"strings"
	"time"
)

func pgpPubKeyRead(s string, pass string, private bool) (openpgp.EntityList, error) {
	list, e := openpgp.ReadArmoredKeyRing(strings.NewReader(s))
	if e != nil {
		return nil, fmt.Errorf("invalid PGP key: %w", e)
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no PGP key")
	}
	for _, entity := range list {
		if len(entity.Identities) == 0 {
			return nil, fmt.Errorf("PGP key has no identity")
		}
		if private {
			if entity.PrivateKey == nil {
				return nil, fmt.Errorf("private PGP key required")
			}
			keys := []*packet.PrivateKey{entity.PrivateKey}
			for _, sub := range entity.Subkeys {
				if sub.PrivateKey != nil {
					keys = append(keys, sub.PrivateKey)
				}
			}
			for _, key := range keys {
				if key.Encrypted {
					if e = key.Decrypt([]byte(pass)); e != nil {
						return nil, fmt.Errorf("unlock PGP key: %w", e)
					}
				}
			}
		}
	}
	return list, nil
}
func pgpPubKeyGenerate(_ []byte, args []any) ([]byte, error) {
	kind := engine.ArgString(args, 0, "RSA-1024")
	password := engine.ArgString(args, 1, "")
	var bits int
	switch kind {
	case "RSA-1024":
		bits = 1024
	case "RSA-2048":
		bits = 2048
	case "RSA-4096":
		bits = 4096
	default:
		return nil, fmt.Errorf("key type %q is unsupported by the available OpenPGP library", kind)
	}
	cfg := &packet.Config{RSABits: bits, DefaultHash: crypto.SHA256}
	entity, e := openpgp.NewEntity(engine.ArgString(args, 2, ""), "", engine.ArgString(args, 3, ""), cfg)
	if e != nil {
		return nil, e
	}
	var out bytes.Buffer
	w, e := armor.Encode(&out, openpgp.PrivateKeyType, nil)
	if e != nil {
		return nil, e
	}
	var secret bytes.Buffer
	if e = entity.SerializePrivate(&secret, cfg); e != nil {
		return nil, e
	}
	data := secret.Bytes()
	if password != "" {
		data, e = pgpPubKeyProtect(data, []byte(password))
		if e != nil {
			return nil, e
		}
	}
	if _, e = w.Write(data); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	out.WriteByte('\n')
	w, e = armor.Encode(&out, openpgp.PublicKeyType, nil)
	if e != nil {
		return nil, e
	}
	if e = entity.Serialize(w); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return bytes.TrimSpace(out.Bytes()), nil
}
func pgpPubKeyEncrypt(b []byte, args []any, sign bool) ([]byte, error) {
	idx := 0
	var signer *openpgp.Entity
	if sign {
		priv, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), engine.ArgString(args, 1, ""), true)
		if e != nil {
			return nil, e
		}
		signer = priv[0]
		idx = 2
	}
	pub, e := pgpPubKeyRead(engine.ArgString(args, idx, ""), "", false)
	if e != nil {
		return nil, e
	}
	var out bytes.Buffer
	aw, e := armor.Encode(&out, "PGP MESSAGE", nil)
	if e != nil {
		return nil, e
	}
	w, e := openpgp.Encrypt(aw, pub, signer, nil, &packet.Config{DefaultHash: crypto.SHA256})
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(b); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	if e = aw.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
func pgpPubKeySign(b []byte, args []any) ([]byte, error) {
	keys, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), engine.ArgString(args, 1, ""), true)
	if e != nil {
		return nil, e
	}
	var out bytes.Buffer
	w, e := clearsign.Encode(&out, keys[0].PrivateKey, &packet.Config{DefaultHash: crypto.SHA256})
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(b); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
func pgpPubKeyReport(entity *openpgp.Entity, signed time.Time, b []byte) []byte {
	names := make([]string, 0, len(entity.Identities))
	for name := range entity.Identities {
		names = append(names, name)
	}
	sort.Strings(names)
	name := ""
	if len(names) > 0 {
		name = names[0]
	}
	return []byte(fmt.Sprintf("Signed by %s\nPGP key ID: %08X\nPGP fingerprint: %x\nSigned on %s\n----------------------------------\n%s", name, uint32(entity.PrimaryKey.KeyId), entity.PrimaryKey.Fingerprint, signed.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"), b))
}
func pgpPubKeyVerify(b []byte, args []any) ([]byte, error) {
	keys, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), "", false)
	if e != nil {
		return nil, e
	}
	block, _ := clearsign.Decode(b)
	if block == nil {
		return nil, fmt.Errorf("invalid clear-signed PGP message")
	}
	sig, e := io.ReadAll(block.ArmoredSignature.Body)
	if e != nil {
		return nil, e
	}
	entity, e := openpgp.CheckDetachedSignature(keys, bytes.NewReader(block.Bytes), bytes.NewReader(sig))
	if e != nil {
		return nil, fmt.Errorf("PGP signature verification failed: %w", e)
	}
	p, e := packet.Read(bytes.NewReader(sig))
	if e != nil {
		return nil, e
	}
	s, ok := p.(*packet.Signature)
	if !ok {
		return nil, fmt.Errorf("invalid signature packet")
	}
	return pgpPubKeyReport(entity, s.CreationTime, block.Plaintext), nil
}
func pgpPubKeyDecrypt(b []byte, args []any, verify bool) ([]byte, error) {
	idx := 0
	var keys openpgp.EntityList
	if verify {
		pub, e := pgpPubKeyRead(engine.ArgString(args, 0, ""), "", false)
		if e != nil {
			return nil, e
		}
		keys = append(keys, pub...)
		idx = 1
	}
	priv, e := pgpPubKeyRead(engine.ArgString(args, idx, ""), engine.ArgString(args, idx+1, ""), true)
	if e != nil {
		return nil, e
	}
	keys = append(keys, priv...)
	ab, e := armor.Decode(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	if ab.Type != "PGP MESSAGE" {
		return nil, fmt.Errorf("expected PGP message")
	}
	md, e := openpgp.ReadMessage(ab.Body, keys, nil, nil)
	if e != nil {
		return nil, e
	}
	plain, e := io.ReadAll(md.UnverifiedBody)
	if e != nil {
		return nil, e
	}
	if verify {
		if !md.IsSigned || md.SignedBy == nil || md.Signature == nil {
			return nil, fmt.Errorf("message is not signed by the supplied key")
		}
		if md.SignatureError != nil {
			return nil, fmt.Errorf("PGP signature verification failed: %w", md.SignatureError)
		}
		found := false
		for _, p := range keys[:len(keys)-len(priv)] {
			if p.PrimaryKey.Fingerprint == md.SignedBy.Entity.PrimaryKey.Fingerprint {
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("signer does not match supplied key")
		}
		return pgpPubKeyReport(md.SignedBy.Entity, md.Signature.CreationTime, plain), nil
	}
	return plain, nil
}
func pgpPubKeyParse(b []byte, _ []any) ([]byte, error) {
	keys, e := pgpPubKeyRead(string(b), "", false)
	if e != nil {
		return nil, e
	}
	var out strings.Builder
	for _, key := range keys {
		fmt.Fprintf(&out, "PGP Key\n  Key ID: %016X\n  Fingerprint: %X\n  Algorithm: %v\n  Created: %s\n", key.PrimaryKey.KeyId, key.PrimaryKey.Fingerprint, key.PrimaryKey.PubKeyAlgo, key.PrimaryKey.CreationTime.UTC().Format(time.RFC3339))
		names := make([]string, 0, len(key.Identities))
		for n := range key.Identities {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(&out, "  User ID: %s\n", n)
		}
		for _, s := range key.Subkeys {
			fmt.Fprintf(&out, "  Subkey: %016X\n", s.PublicKey.KeyId)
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

// Protect serialized RSA secret packets using RFC 4880 iterated salted S2K and AES-256.
func pgpPubKeyProtect(src, password []byte) ([]byte, error) {
	var out bytes.Buffer
	for len(src) > 0 {
		if len(src) < 2 || src[0]&0xc0 != 0xc0 {
			return nil, fmt.Errorf("invalid secret key packet")
		}
		tag := src[0] & 63
		head := 2
		n := int(src[1])
		switch {
		case n < 192:
		case n < 224:
			if len(src) < 3 {
				return nil, fmt.Errorf("truncated packet")
			}
			n = (n-192)*256 + int(src[2]) + 192
			head = 3
		case n == 255:
			if len(src) < 6 {
				return nil, fmt.Errorf("truncated packet")
			}
			n = int(binary.BigEndian.Uint32(src[2:6]))
			head = 6
		default:
			return nil, fmt.Errorf("partial packet unsupported")
		}
		if n > len(src)-head {
			return nil, fmt.Errorf("truncated packet")
		}
		body := src[head : head+n]
		src = src[head+n:]
		if tag == 5 || tag == 7 {
			if len(body) < 7 || body[0] != 4 || body[5] != 1 {
				return nil, fmt.Errorf("unsupported secret key")
			}
			pos := 6
			for i := 0; i < 2; i++ {
				if pos+2 > len(body) {
					return nil, fmt.Errorf("truncated MPI")
				}
				bits := int(binary.BigEndian.Uint16(body[pos:]))
				pos += 2 + (bits+7)/8
				if pos > len(body) {
					return nil, fmt.Errorf("truncated MPI")
				}
			}
			if pos+3 > len(body) || body[pos] != 0 {
				return nil, fmt.Errorf("invalid secret key")
			}
			secret := body[pos+1 : len(body)-2]
			checksum := sha1.Sum(secret)
			plain := append(append([]byte{}, secret...), checksum[:]...)
			salt := make([]byte, 8)
			iv := make([]byte, 16)
			if _, e := rand.Read(salt); e != nil {
				return nil, e
			}
			if _, e := rand.Read(iv); e != nil {
				return nil, e
			}
			material := append(append([]byte{}, salt...), password...)
			h := sha256.New()
			count := 65536
			if len(material) > count {
				count = len(material)
			}
			for left := count; left > 0; {
				take := len(material)
				if take > left {
					take = left
				}
				_, _ = h.Write(material[:take])
				left -= take
			}
			block, e := aes.NewCipher(h.Sum(nil))
			if e != nil {
				return nil, e
			}
			encrypted := make([]byte, len(plain))
			cipher.NewCFBEncrypter(block, iv).XORKeyStream(encrypted, plain)
			body = append(append(append(append(append([]byte{}, body[:pos]...), 254, 9, 3, 8), salt...), 96), iv...)
			body = append(body, encrypted...)
		}
		out.WriteByte(0xc0 | tag)
		n = len(body)
		switch {
		case n < 192:
			out.WriteByte(byte(n))
		case n < 8384:
			n -= 192
			out.WriteByte(byte((n >> 8) + 192))
			out.WriteByte(byte(n))
		default:
			out.WriteByte(255)
			var length [4]byte
			binary.BigEndian.PutUint32(length[:], uint32(n))
			out.Write(length[:])
		}
		out.Write(body)
	}
	return out.Bytes(), nil
}
