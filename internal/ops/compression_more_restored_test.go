package ops_test

import (
	"cyberchefgo/internal/ops"
	"testing"
)

func TestCompressionMoreRestoredOperations(t *testing.T) {
	reg := ops.NewRegistry()
	for _, id := range []string{"Bzip2_Compress", "LZMA_Compress", "LZMA_Decompress"} {
		op, ok := reg.Get(id)
		if !ok || !op.Supported {
			t.Fatalf("%s is not supported", id)
		}
	}
	for _, tc := range []struct{ compress, decompress string }{{"Bzip2_Compress", "Bzip2_Decompress"}, {"LZMA_Compress", "LZMA_Decompress"}} {
		input := "Hello, world! A short interoperable stream with repetitions: hello hello."
		got, _, _, err := bake(t, input, step(tc.compress), step(tc.decompress))
		if err != nil || got != input {
			t.Fatalf("%s: %q, %v", tc.compress, got, err)
		}
	}
}
