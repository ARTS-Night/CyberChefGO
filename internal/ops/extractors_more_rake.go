package ops

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// extractorsMoreRAKE implements Rapid Automatic Keyword Extraction following
// the reference algorithm: phrases are the runs between stop words, each word
// scores degree/frequency and a phrase scores the sum of its words.
func extractorsMoreRAKE(data []byte, args []any) ([]byte, error) {
	wordPattern := engine.ArgString(args, 0, `\s`)
	sentencePattern := engine.ArgString(args, 1, `\.\s|\n`)
	stopWordsRaw := engine.ArgString(args, 2, rakeStopWords)

	wordDelim, err := regexp.Compile(wordPattern)
	if err != nil {
		return nil, fmt.Errorf("invalid word delimiter regex: %w", err)
	}
	sentenceDelim, err := regexp.Compile(sentencePattern)
	if err != nil {
		return nil, fmt.Errorf("invalid sentence delimiter regex: %w", err)
	}

	stopSet := make(map[string]bool)
	stopSet[""] = true
	for _, w := range strings.Split(strings.ReplaceAll(strings.ToLower(stopWordsRaw), " ", ""), ",") {
		stopSet[w] = true
	}

	input := strings.ToLower(strings.TrimSpace(string(data)))
	var tokens []string
	freq := make(map[string]int)
	var phrases [][]string

	for _, sentence := range sentenceDelim.Split(input, -1) {
		split := wordDelim.Split(sentence, -1)
		start := 0
		for i, token := range split {
			if stopSet[token] {
				if i > start {
					phrases = append(phrases, split[start:i])
				}
				start = i + 1
				continue
			}
			freq[token]++
			if _, ok := freqMapIndex(freq, tokens, token); !ok {
				tokens = append(tokens, token)
			}
		}
		if start < len(split) {
			phrases = append(phrases, split[start:])
		}
	}

	// Remove duplicate phrases, keeping the first occurrence.
	seenPhrase := make(map[string]bool)
	uniquePhrases := make([][]string, 0, len(phrases))
	for _, p := range phrases {
		key := strings.Join(p, "\x00")
		if !seenPhrase[key] {
			seenPhrase[key] = true
			uniquePhrases = append(uniquePhrases, p)
		}
	}
	phrases = uniquePhrases

	index := make(map[string]int, len(tokens))
	for i, t := range tokens {
		index[t] = i
	}
	matrix := make([][]float64, len(tokens))
	for i := range matrix {
		matrix[i] = make([]float64, len(tokens))
	}
	for _, phrase := range phrases {
		for _, w1 := range phrase {
			i, ok1 := index[w1]
			if !ok1 {
				continue
			}
			for _, w2 := range phrase {
				if j, ok := index[w2]; ok {
					matrix[i][j]++
				}
			}
		}
	}
	degree := make([]float64, len(tokens))
	for i := range tokens {
		var d float64
		for j := range tokens {
			d += matrix[j][i]
		}
		if freq[tokens[i]] > 0 {
			degree[i] = d / float64(freq[tokens[i]])
		}
	}

	type row struct {
		score   float64
		keyword string
	}
	rows := make([]row, 0, len(phrases))
	for _, phrase := range phrases {
		var score float64
		for _, w := range phrase {
			if i, ok := index[w]; ok {
				score += degree[i]
			}
		}
		rows = append(rows, row{score, strings.Join(phrase, " ")})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].score > rows[j].score })

	var b strings.Builder
	b.WriteString("Scores: , Keywords: ")
	for _, r := range rows {
		b.WriteString("\n")
		b.WriteString(strconv.FormatFloat(r.score, 'f', -1, 64))
		b.WriteString(", ")
		b.WriteString(r.keyword)
	}
	return []byte(b.String()), nil
}

// freqMapIndex reports whether token is already present in tokens. The freq
// map argument is unused but kept to mirror the reference data structures.
func freqMapIndex(_ map[string]int, tokens []string, token string) (int, bool) {
	for i, t := range tokens {
		if t == token {
			return i, true
		}
	}
	return 0, false
}

const rakeStopWords = "i,me,my,myself,we,our,ours,ourselves,you,you're,you've,you'll,you'd,your,yours,yourself,yourselves,he,him,his,himself,she,she's,her,hers,herself,it,it's,its,itsef,they,them,their,theirs,themselves,what,which,who,whom,this,that,that'll,these,those,am,is,are,was,were,be,been,being,have,has,had,having,do,does',did,doing,a,an,the,and,but,if,or,because,as,until,while,of,at,by,for,with,about,against,between,into,through,during,before,after,above,below,to,from,up,down,in,out,on,off,over,under,again,further,then,once,here,there,when,where,why,how,all,any,both,each,few,more,most,other,some,such,no,nor,not,only,own,same,so,than,too,very,s,t,can,will,just,don,don't,should,should've,now,d,ll,m,o,re,ve,y,ain,aren,aren't,couldn,couldn't,didn,didn't,doesn,doesn't,hadn,hadn't,hasn,hasn't,haven,haven't,isn,isn't,ma,mightn,mightn't,mustn,mustn't,needn,needn't,shan,shan't,shouldn,shouldn't,wasn,wasn't,weren,weren't,won,won't,wouldn,wouldn't"
