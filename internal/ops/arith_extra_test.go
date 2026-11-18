package ops_test

import (
	"cyberchefgo/internal/engine"
	"testing"
)

func TestArithExtraOperations(t *testing.T) {
	key := map[string]any{"option": "Hex", "string": "0f"}
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"AND", "AB", "\x01\x02", []any{key}}, {"OR", "AB", "OO", []any{key}}, {"NOT", "A", "\xbe", nil}, {"ADD", "A", "P", []any{key}}, {"SUB", "A", "2", []any{key}},
		{"Sum", "1\n2\n3", "6", nil}, {"Subtract", "9\n2\n3", "4", nil}, {"Multiply", "2\n3\n4", "24", nil}, {"Divide", "24\n3\n2", "4", nil}, {"MOD", "5\n6", "1 0", nil}, {"Mean", "1\n2\n3", "2", nil}, {"Median", "1\n5\n3\n7", "4", nil}, {"Standard_Deviation", "1\n3", "1", nil},
		{"Bit_shift_left", "A", "\x82", nil}, {"Bit_shift_right", "A", " ", nil}, {"Rotate_left", "\x81", "\x03", nil}, {"Rotate_right", "\x81", "\xc0", nil},
		{"Set_Union", "a,b\n\nb,c", "a,b,c", nil}, {"Set_Intersection", "a,b\n\nb,c", "b", nil}, {"Set_Difference", "a,b\n\nb,c", "a", nil}, {"Symmetric_Difference", "a,b\n\nb,c", "a,c", nil}, {"Cartesian_Product", "a,b\n\nc,d", "(a,c),(a,d),(b,c),(b,d)", nil}, {"Power_Set", "a,b", "\nb\na\na,b\n", nil},
		{"Modular_Inverse", "3", "4", []any{"", "11"}}, {"Modular_Exponentiation", "2", "9", []any{"", "29", "10"}}, {"Extended_GCD", "30", "gcd: 6\nx: 1\ny: -2", []any{"", "12"}},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, engine.Step{ID: tc.id, Args: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestArithExtraEdges(t *testing.T) {
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"ADD", "\xff\x00\xff", "\x00\x02\x00", []any{map[string]any{"option": "Hex", "string": "01 02"}}},
		{"Bit_shift_right", "\x80", "\xc0", []any{float64(1), "Arithmetic shift"}},
		{"Rotate_left", "\x80\x01", "\x00\x03", []any{float64(1), true}},
		{"Rotate_right", "\x80\x01", "\xc0\x00", []any{float64(1), true}},
		{"Sum", "9007199254740993\n0.5\nbad", "9007199254740993.5", nil},
		{"MOD", "-7\n7", "-1 1", []any{float64(3)}},
		{"Set_Intersection", "a,a,b\n\na", "a,a", nil},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, engine.Step{ID: tc.id, Args: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		id, input string
		args      []any
	}{{"MOD", "1", []any{float64(0)}}, {"Set_Union", "one set", nil}, {"Modular_Inverse", "2", []any{"", "4"}}, {"Modular_Exponentiation", "2", []any{"", "29", ""}}} {
		t.Run(tc.id+"_error", func(t *testing.T) {
			_, _, _, err := bake(t, tc.input, engine.Step{ID: tc.id, Args: tc.args})
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
