package ops

import (
	"testing"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func TestHashesBCatalogIDs(t *testing.T) {
	reg := engine.NewRegistry()
	registerHashesB(reg)
	names := []string{
		"HMAC", "CMAC", "CRC Checksum", "Luhn Checksum", "Parity Bit",
		"MurmurHash3", "NT Hash", "LM Hash", "Analyse hash",
		"Generate all checksums", "Generate all hashes", "SSDEEP", "CTPH",
		"Compare SSDEEP hashes", "Compare CTPH hashes", "Bcrypt compare",
		"Bcrypt parse", "Argon2", "Argon2 compare", "Ascon Hash", "Ascon MAC",
	}
	for _, name := range names {
		id := catalog.ID(name)
		op, ok := reg.Get(id)
		if !ok {
			t.Errorf("missing operation %s (id %s)", name, id)
			continue
		}
		if op.Name != name {
			t.Errorf("id %s: name = %q, want %q", id, op.Name, name)
		}
		if !op.Supported {
			t.Errorf("id %s: not marked supported", id)
		}
	}
}
