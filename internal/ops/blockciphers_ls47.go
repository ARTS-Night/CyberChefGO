package ops

import (
	"context"
	"crypto/rand"
	"cyberchefgo/internal/engine"
	"fmt"
	"math/big"
	"strings"
)

const blockciphersLSAlphabet = "_abcdefghijklmnopqrstuvwxyz.0123456789,-+*/:?!'()"

func blockciphersLSRow(b []byte, row, n int) {
	for ; n > 0; n-- {
		x := b[row*7+6]
		copy(b[row*7+1:row*7+7], b[row*7:row*7+6])
		b[row*7] = x
	}
}
func blockciphersLSCol(b []byte, col, n int) {
	for ; n > 0; n-- {
		x := b[42+col]
		for i := 6; i > 0; i-- {
			b[i*7+col] = b[(i-1)*7+col]
		}
		b[col] = x
	}
}
func blockciphersLSKey(password string) ([]byte, error) {
	board := []byte(blockciphersLSAlphabet)
	for i, c := range []byte(password) {
		n := strings.IndexByte(blockciphersLSAlphabet, c)
		if n < 0 {
			return nil, fmt.Errorf("invalid LS47 password character %q", c)
		}
		blockciphersLSRow(board, i%7, n%7)
		blockciphersLSCol(board, i%7, n/7)
	}
	return board, nil
}
func blockciphersLSCrypt(ctx context.Context, board, b []byte, dec bool) ([]byte, error) {
	board = append([]byte(nil), board...)
	out := make([]byte, len(b))
	mx, my := 0, 0
	for i, c := range b {
		if i%4096 == 0 {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
		}
		pos := strings.IndexByte(string(board), c)
		if pos < 0 {
			return nil, fmt.Errorf("invalid LS47 character %q", c)
		}
		mark := strings.IndexByte(blockciphersLSAlphabet, board[my*7+mx])
		dx, dy := mark%7, mark/7
		px, py, cx, cy := 0, 0, 0, 0
		if dec {
			cx, cy = pos%7, pos/7
			px, py = (cx-dx+7)%7, (cy-dy+7)%7
			out[i] = board[py*7+px]
		} else {
			px, py = pos%7, pos/7
			cx, cy = (px+dx)%7, (py+dy)%7
			out[i] = board[cy*7+cx]
		}
		ct := board[cy*7+cx]
		blockciphersLSRow(board, py, 1)
		if py == cy {
			cx = (cx + 1) % 7
		}
		blockciphersLSCol(board, cx, 1)
		offset := strings.IndexByte(blockciphersLSAlphabet, ct)
		mx = (mx + offset%7) % 7
		my = (my + offset/7) % 7
	}
	return out, nil
}
func blockciphersRegisterLS(reg *engine.Registry, dec bool) {
	action := "Encrypt"
	if dec {
		action = "Decrypt"
	}
	name := "LS47 " + action
	ing := []engine.Ingredient{{Name: "Password", Type: "string", Value: ""}, {Name: "Padding", Type: "number", Value: 10}}
	if !dec {
		ing = append(ing, engine.Ingredient{Name: "Signature", Type: "string", Value: ""})
	}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "LS47 hand cipher.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ing, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersLSKey(engine.ArgString(args, 0, ""))
		if e != nil {
			return nil, e
		}
		n := engine.ArgInt(args, 1, 10)
		if n < 0 || n > engine.MaxTextInput {
			return nil, fmt.Errorf("invalid padding length")
		}
		if !dec {
			sig := engine.ArgString(args, 2, "")
			if len(b)+len(sig)+3+n > engine.MaxTextInput {
				return nil, engine.ErrLimitExceeded
			}
			p := make([]byte, n, n+len(b)+3+len(sig))
			for i := range p {
				v, err := rand.Int(rand.Reader, big.NewInt(49))
				if err != nil {
					return nil, err
				}
				p[i] = blockciphersLSAlphabet[v.Int64()]
			}
			p = append(p, b...)
			p = append(p, "---"...)
			p = append(p, sig...)
			b = p
		}
		out, e := blockciphersLSCrypt(ctx, key, b, dec)
		if e != nil {
			return nil, e
		}
		if dec {
			if n > len(out) {
				n = len(out)
			}
			out = out[n:]
		}
		return out, nil
	})})
}
