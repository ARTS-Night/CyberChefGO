package webbake

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func TestBake(t *testing.T) {
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	reg := ops.NewRegistry()
	for _, c := range []struct {
		request, file, want string
		ok                  bool
	}{
		{`{"source":{"kind":"text","text":"hello"},"recipe":[{"id":"To_Base64"}]}`, "", "aGVsbG8=", true},
		{`{"source":{"kind":"file"},"recipe":[{"id":"To_Hex"}]}`, "hi", "6869", true},
		{`{"source":{"kind":"text","text":"x"},"recipe":[{"id":"nope"}]}`, "", "", false},
	} {
		raw, out := Bake(reg, temp, []byte(c.request), []byte(c.file))
		var resp response
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.OK != c.ok || string(out) != c.want {
			t.Errorf("%s: ok=%v error=%q output=%q", c.request, resp.OK, resp.Error, out)
		}
	}
	if left, _ := os.ReadDir(temp.Dir()); len(left) != 0 {
		t.Errorf("temporary files left behind: %d", len(left))
	}
	if !strings.Contains(string(Meta(reg)), `"To_Base64"`) {
		t.Error("meta lists no operations")
	}
}
