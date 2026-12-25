package ops

import (
	"context"
	"math/big"
)

// digitsToBig reads digit values, most significant first. It splits in halves so
// that long numbers take far less than quadratic time, and can be cancelled.
// base is at most 62.
func digitsToBig(ctx context.Context, digits []byte, base int) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	const leaf, chunk = 1000, 10 // 62^10 fits in an int64
	if len(digits) <= leaf {
		n := new(big.Int)
		for len(digits) > 0 {
			v, scale := int64(0), int64(1)
			for _, d := range digits[:min(chunk, len(digits))] {
				v, scale = v*int64(base)+int64(d), scale*int64(base)
			}
			n.Mul(n, big.NewInt(scale)).Add(n, big.NewInt(v))
			digits = digits[min(chunk, len(digits)):]
		}
		return n, nil
	}
	low := len(digits) / 2
	hi, err := digitsToBig(ctx, digits[:len(digits)-low], base)
	if err != nil {
		return nil, err
	}
	lo, err := digitsToBig(ctx, digits[len(digits)-low:], base)
	if err != nil {
		return nil, err
	}
	scale := new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(low)), nil)
	return hi.Mul(hi, scale).Add(hi, lo), nil
}
