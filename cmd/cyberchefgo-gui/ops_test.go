package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
)

// Every supported operation must survive the GUI: its argument widgets hand the engine the same
// arguments the web UI sent, its card draws, and baking gives the same result.
func TestEveryOperation(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	h := newHarness(t)
	u := h.u
	run := func(steps []engine.Step) (string, string) {
		steps, err := snapshot(steps)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		out, err := bake(ctx, u.reg, u.temp, engine.BakeRequest{
			Source: engine.Source{Kind: "text", Text: "Hello, CyberChefGO 123\n"}, Recipe: steps, InputEncoding: "utf-8", PreviewBytes: 4096})
		if err != nil {
			return "", err.Error()
		}
		_ = u.temp.Remove(out.id)
		return string(out.preview), ""
	}
	tested, failing := 0, 0
	for _, o := range u.ops {
		if !o.Supported {
			continue
		}
		tested++
		u.setRecipe(nil)
		if !u.add(o.ID, 0) {
			t.Errorf("%s: cannot be added", o.ID)
			continue
		}
		h.frames(1)

		reference := engine.Step{ID: o.ID}
		for _, ing := range o.Ingredients {
			reference.Args = append(reference.Args, defaultArg(ing))
		}
		want, _ := json.Marshal(reference.Args)
		got, _ := json.Marshal(u.recipe()[0].Args)
		if string(want) != string(got) {
			t.Errorf("%s: arguments changed by the widgets\n want %s\n got  %s", o.ID, want, got)
		}

		output, message := run(u.recipe())
		if message != "" {
			failing++
		}
		wantOutput, wantMessage := run([]engine.Step{reference})
		if output != wantOutput || message != wantMessage {
			// Random or time based operations differ from themselves too.
			// Several reruns: some pick from a short list and repeat by chance.
			stable := true
			for range 20 {
				again, _ := run([]engine.Step{reference})
				stable = stable && again == wantOutput
			}
			if stable {
				t.Errorf("%s: GUI result differs: %.60q %s / %.60q %s", o.ID, output, message, wantOutput, wantMessage)
			}
		}
		// The output must survive the views, including the HTML parser.
		u.showOutput(storedOutput(t, u, output))
		h.frames(1)
	}
	t.Logf("%d operations; %d reject the sample input", tested, failing)
}

// storedOutput stores text as a finished bake so that showOutput can display it.
func storedOutput(t *testing.T, u *ui, text string) output {
	f, obj, err := u.temp.Create("output", "o")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(text)
	_ = f.Close()
	return output{id: obj.ID, size: int64(len(text)), preview: []byte(text)}
}
