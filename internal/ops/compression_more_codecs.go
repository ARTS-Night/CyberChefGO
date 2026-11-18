package ops

import (
	"fmt"
	"io"

	"github.com/dsnet/compress/bzip2"
	"github.com/pierrec/lz4/v4"
	"github.com/ulikunitz/xz/lzma"
)

// compressionMoreNewBzip2Writer wraps the pure-Go bzip2 encoder. The encoder
// level is the same 1-9 block-size scale used by CyberChef.
func compressionMoreNewBzip2Writer(w io.Writer, level int) (io.WriteCloser, error) {
	return bzip2.NewWriter(w, &bzip2.WriterConfig{Level: level})
}

// compressionMoreNewLZ4Writer produces a standard LZ4 frame. CyberChef's
// lz4js writes 4 MiB blocks with no checksums; matching that keeps output
// interchangeable in both directions.
func compressionMoreNewLZ4Writer(w io.Writer) (io.WriteCloser, error) {
	zw := lz4.NewWriter(w)
	if err := zw.Apply(lz4.BlockSizeOption(lz4.Block4Mb), lz4.ChecksumOption(false)); err != nil {
		return nil, err
	}
	return zw, nil
}

func compressionMoreLZ4Reader(r io.Reader) io.Reader {
	return lz4.NewReader(r)
}

// compressionMoreNewLZMAWriter writes the classic LZMA format (13-byte
// property/size header plus EOS marker), which is what LZMA-JS consumes.
// Modes 1-4 select a hash-table matcher and 5-9 a binary-tree matcher; both
// produce a standard, interoperable LZMA stream.
func compressionMoreNewLZMAWriter(w io.Writer, mode int) (io.WriteCloser, error) {
	var matcher lzma.MatchAlgorithm = lzma.HashTable4
	if mode > 4 {
		matcher = lzma.BinaryTree
	}
	cfg := lzma.WriterConfig{Matcher: matcher}
	return cfg.NewWriter(w)
}

func compressionMoreLZMAReader(r io.Reader) (io.Reader, error) {
	zr, err := lzma.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("invalid LZMA data: %w", err)
	}
	return zr, nil
}
