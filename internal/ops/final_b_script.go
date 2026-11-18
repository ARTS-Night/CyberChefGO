package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"regexp"
	"strings"
)

// The three fixed substitution alphabets and rotation are properties of screnc.
// See https://www.cs.cmu.edu/~wit/javadoc/org/htmlparser/scanners/ScriptDecoder.html.
const finalBScrencTriples = "322e2d304775217a522956605b4271386a5e332f493d265c5849623a417d353429653236395b205c767c56727a73437f66386b4e39634570336b452b626868597151784f665e09767d62314a44646d2354717543000000607e3a000000535e7e000000427745274a2c48612a725d74752227314b37376f444d4e79523b59224c2f54506f6a6726472a72647d6a2d743920547b7f2b3f2e2d384c2c775d30677e6e536c6b476f663479357874255d432130266423764d5a25525b24636c2b3f48287b5523787041296934282e09734c2a59214433243f7f4e776d503b5509555356697c73613a35635f6150654b67465851583b4931574f6922466c6d685a4d7c4825362728705c466e3d4a7a24322f79415f373d4b605f5a514f2c2042573665"
const finalBScrencPick = "1201202002021020102011200210200211020201011201021020112001120102"

var finalBScrencBlock = regexp.MustCompile(`#@~\^[A-Za-z0-9+/]{6}==([\s\S]*?)[A-Za-z0-9+/]{6}==\^#~@`)

func finalBDecodeScript(s string) string {
	table, _ := hex.DecodeString(finalBScrencTriples)
	var result strings.Builder
	for len(s) > 0 {
		match := finalBScrencBlock.FindStringSubmatchIndex(s)
		if match == nil {
			break
		}
		data := s[match[2]:match[3]]
		s = s[match[1]:]
		pos := 0
		for i := 0; i < len(data); i++ {
			c := data[i]
			escaped := false
			if c == '@' && i+1 < len(data) {
				switch data[i+1] {
				case '&':
					c = '\n'
					escaped = true
				case '#':
					c = '\r'
					escaped = true
				case '*':
					c = '>'
					escaped = true
				case '!':
					c = '<'
					escaped = true
				case '$':
					c = '@'
					escaped = true
				}
				if escaped {
					i++
				}
			}
			if c < 128 {
				if !escaped && c == 9 {
					c = []byte{0x7b, 0x57, 0x6e}[finalBScrencPick[pos%64]-'0']
				} else if !escaped && c >= 32 && c < 128 && c != '<' && c != '>' && c != '@' {
					c = table[int(c-32)*3+int(finalBScrencPick[pos%64]-'0')]
				}
				pos++
			}
			result.WriteByte(c)
		}
	}
	return result.String()
}
func registerFinalBScript(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "Microsoft_Script_Decoder", Name: "Microsoft Script Decoder", Category: "Code", Description: "Decodes Microsoft Script Encoder blocks.", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) { return []byte(finalBDecodeScript(string(b))), nil })
	}})
}
