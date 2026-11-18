package ops

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestFinalBScriptSample(t *testing.T) {
	s := "#@~^RQAAAA==-mD~sX|:/TP{~J:+dYbxL~@!F@*@!+@*@!&@*eEI@#@&@#@&\x7fjm.raY 214Wv:zms/obI0xEAAA==^#~@"
	want := "var my_msg = \"Testing <1><2><3>!\";\r\n\r\nWScript.Echo(my_msg);"
	if got := finalBDecodeScript(s); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFinalBScriptRoundTrip(t *testing.T) {
	table, err := hex.DecodeString(finalBScrencTriples)
	if err != nil || len(table) != 96*3 || len(finalBScrencPick) != 64 {
		t.Fatal("invalid screnc tables", err, len(table))
	}
	const plain = "var message = \"Hello <world>!\";\r\n\t@"
	var encoded strings.Builder
	for i, c := range []byte(plain) {
		switch c {
		case '\n':
			encoded.WriteString("@&")
			continue
		case '\r':
			encoded.WriteString("@#")
			continue
		case '<':
			encoded.WriteString("@!")
			continue
		case '>':
			encoded.WriteString("@*")
			continue
		case '@':
			encoded.WriteString("@$")
			continue
		}
		pattern := int(finalBScrencPick[i%64] - '0')
		if c == []byte{0x7b, 0x57, 0x6e}[pattern] {
			encoded.WriteByte('\t')
			continue
		}
		found := false
		for x := 32; x < 128; x++ {
			if x != '<' && x != '>' && x != '@' && table[(x-32)*3+pattern] == c {
				encoded.WriteByte(byte(x))
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("cannot encode %q at %d", c, i)
		}
	}
	block := "#@~^AAAAAA==" + encoded.String() + "AAAAAA==^#~@"
	if got := finalBDecodeScript(block); got != plain {
		t.Fatalf("round trip: got %q, want %q", got, plain)
	}
}
