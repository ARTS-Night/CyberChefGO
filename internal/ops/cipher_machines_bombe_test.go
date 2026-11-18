package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCipherMachinesBombePublishedCrib(t *testing.T) {
	// Published CyberChef guide's rotor III, II, IV example and crib.
	// https://github.com/gchq/CyberChef/wiki/Enigma,-the-Bombe,-and-Typex
	var rs []cipherMachinesRotor
	for _, i := range []int{2, 1, 3} {
		r, err := cipherMachinesMakeRotor(cipherMachinesRotors[i], "A", "A")
		if err != nil {
			t.Fatal(err)
		}
		rs = append(rs, r)
	}
	ref, err := cipherMachinesPairs(cipherMachinesReflectors[0], true)
	if err != nil {
		t.Fatal(err)
	}
	out, err := cipherMachinesBombe(context.Background(), "XTSYNWAEUGEZALYNRQIMAMLZXMFUODAWXLYLZCUZQOQBQJLCPKNDDRWF", "HELLOCYBERCHEFUSER", 0, rs, ref, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range out.Result {
		if r[0] == "ECG" {
			return
		}
	}
	t.Fatalf("expected published stop missing: %v", out.Result)
}

func TestCipherMachinesMultipleBombeCancellation(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("Multiple_Bombe")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	args := []any{"User defined", strings.Join(cipherMachinesRotors[:3], "\n"), "", cipherMachinesReflectors[0], "HELLOCYBERCHEFUSER", 0, true}
	_, err := op.Runner(ctx, args, engine.FromString("XTSYNWAEUGEZALYNRQIMAMLZXMFUODAWXLYLZCUZQOQBQJLCPKNDDRWF"), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestCipherMachinesMultipleBombeOrders(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("Multiple_Bombe")
	args := []any{"User defined", strings.Join([]string{cipherMachinesRotors[2], cipherMachinesRotors[1], cipherMachinesRotors[3]}, "\n"), "", cipherMachinesReflectors[0], "HELLOCYBERCHEFUSER", 0, true}
	stream, err := op.Runner(context.Background(), args, engine.FromString("XTSYNWAEUGEZALYNRQIMAMLZXMFUODAWXLYLZCUZQOQBQJLCPKNDDRWF"), nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(stream.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		BombeRuns []cipherMachinesBombeRun `json:"bombeRuns"`
	}
	if err = json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	for _, run := range out.BombeRuns {
		if len(run.Rotors) == 3 && run.Rotors[0] == strings.Split(cipherMachinesRotors[3], "<")[0] && run.Rotors[1] == strings.Split(cipherMachinesRotors[1], "<")[0] && run.Rotors[2] == strings.Split(cipherMachinesRotors[2], "<")[0] {
			for _, stop := range run.Result {
				if stop[0] == "ECG" {
					return
				}
			}
		}
	}
	t.Fatal("published rotor order and stop not found")
}
