package ops

import (
	"bytes"
	"fmt"
	"image"
)

// Sizes that are not about memory: these come from upstream and the formats.
const (
	maxHexdumpWidth = 65536 // upstream's To Hexdump limit
	maxBcryptCost   = 31    // the bcrypt format
)

// decodeImage refuses dimensions that would overflow before decoding.
func decodeImage(data []byte) (image.Image, string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if !multimediaSize(cfg.Width, cfg.Height) {
		return nil, "", fmt.Errorf("invalid image dimensions %dx%d", cfg.Width, cfg.Height)
	}
	return image.Decode(bytes.NewReader(data))
}
