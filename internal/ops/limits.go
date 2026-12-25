package ops

import (
	"bytes"
	"fmt"
	"image"
)

// Upper bounds for numbers that size memory or CPU work. A recipe can come from
// someone else, and an out-of-memory crash cannot be recovered.
const (
	maxEscapePadding = 1024
	maxWordLength    = 65536
	maxHexdumpWidth  = 65536 // upstream's To Hexdump limit
	maxShakeBits     = 8 << 20
	maxPadLength     = 1 << 20
	maxPadTotal      = 64 << 20
	maxKDFRounds     = 20_000_000 // iterations times output blocks
	maxBcryptCost    = 16
	maxBuiltOutput   = 256 << 20 // text assembled in memory
	maxKDFBytes      = 256 << 20 // passphrase and salt, hashed once per block
)

// decodeImage reads the dimensions first: a tiny file can declare an image of
// many gigabytes, and the decoders allocate it from the header.
func decodeImage(data []byte) (image.Image, string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if !multimediaSize(cfg.Width, cfg.Height) {
		return nil, "", fmt.Errorf("image is too large: %dx%d (limit %d pixels)", cfg.Width, cfg.Height, multimediaMaxPixels)
	}
	return image.Decode(bytes.NewReader(data))
}
