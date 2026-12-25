package ops

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
)

// Values that make no sense must fail with an ordinary error, not panic.
func TestHostileArgumentsAreRefused(t *testing.T) {
	reg := NewRegistry()
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	cases := []struct {
		id, input string
		args      []any
	}{
		{"Parse_TLV", "a", []any{float64(1), float64(-1)}},
		{"Parse_TLV", "a", []any{float64(-1), float64(1)}},
		{"Parse_ASN.1_hex_string", "3000", []any{float64(-1)}},
		{"Bcrypt", "x", []any{float64(32)}},
	}
	for _, c := range cases {
		began := time.Now()
		res, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: c.input}, InputEncoding: "latin1", Recipe: []engine.Step{{ID: c.id, Args: c.args}}}, reg, store)
		if err == nil {
			_, err = io.Copy(io.Discard, res.Stream.Reader)
		}
		res.Cleanup()
		if err == nil {
			t.Errorf("%s %v: accepted", c.id, c.args)
		} else if strings.Contains(err.Error(), "internal error") {
			t.Errorf("%s: panicked: %v", c.id, err)
		}
		if d := time.Since(began); d > 5*time.Second {
			t.Errorf("%s: took %s", c.id, d)
		}
	}
}

// There is no time limit, so long work has to stop when the user cancels.
func TestLongWorkStopsWhenCancelled(t *testing.T) {
	reg := NewRegistry()
	for _, c := range []struct {
		id   string
		args []any
	}{
		{"Derive_PBKDF2_key", []any{nil, nil, float64(1 << 40)}},
		{"Bcrypt", []any{float64(31)}},
		{"Bcrypt_compare", []any{"$2a$31$" + strings.Repeat(".", 53)}},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		began := time.Now()
		res, err := engine.Execute(ctx, engine.BakeRequest{Source: engine.Source{Kind: "text", Text: "x"}, Recipe: []engine.Step{{ID: c.id, Args: c.args}}}, reg, nil)
		if err == nil {
			_, err = io.Copy(io.Discard, res.Stream.Reader)
		}
		res.Cleanup()
		cancel()
		if err == nil || time.Since(began) > 5*time.Second {
			t.Errorf("%s ignored cancellation: %v after %s", c.id, err, time.Since(began))
		}
	}
}

func TestSleepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	began := time.Now()
	res, err := engine.Execute(ctx, engine.BakeRequest{Source: engine.Source{Kind: "text"}, Recipe: []engine.Step{{ID: "Sleep", Args: []any{float64(60000)}}}}, NewRegistry(), nil)
	if err == nil {
		_, err = io.Copy(io.Discard, res.Stream.Reader)
	}
	res.Cleanup()
	if err == nil || time.Since(began) > 5*time.Second {
		t.Fatalf("sleep ignored cancellation: %v after %s", err, time.Since(began))
	}
}

func TestNetworkOperationsNeedManualBake(t *testing.T) {
	reg := NewRegistry()
	for _, id := range []string{"HTTP_request", "DNS_over_HTTPS"} {
		if op, ok := reg.Get(id); !ok || !op.ManualBake {
			t.Errorf("%s would run by itself", id)
		}
	}
}

// Sizes that used to be refused.
func TestOldCapsAreGone(t *testing.T) {
	reg := NewRegistry()
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	big := strings.Repeat("a", 65<<20)
	for _, c := range []struct {
		id, input string
		args      []any
	}{
		{"Ascon_Hash", big, nil},
		{"Fletcher-8_Checksum", big, nil},
		{"Generate_Lorem_Ipsum", "", []any{float64(200001), "Bytes"}},
		{"Get_All_Casings", strings.Repeat("a", 17), nil},
		{"Derive_PBKDF2_key", "", []any{nil, float64(8<<20 + 8)}},
	} {
		res, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: c.input}, Recipe: []engine.Step{{ID: c.id, Args: c.args}}}, reg, store)
		if err == nil {
			_, err = io.Copy(io.Discard, res.Stream.Reader)
		}
		res.Cleanup()
		if err != nil {
			t.Errorf("%s: %v", c.id, err)
		}
	}
}
