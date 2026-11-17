// Package catalog embeds the factual name/category list generated from the
// official CyberChef Categories.json snapshot. No official code is included.
package catalog

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed official_ops.json
var officialOpsJSON []byte

type OfficialOperation struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

var (
	once sync.Once
	list []OfficialOperation
)

func List() []OfficialOperation {
	once.Do(func() {
		if err := json.Unmarshal(officialOpsJSON, &list); err != nil {
			panic("invalid embedded operation catalogue: " + err.Error())
		}
	})
	return list
}

// ID converts an official operation name to the recipe ID used by CyberChef
// and CyberChefGO (spaces become underscores).
func ID(name string) string {
	out := make([]rune, 0, len(name))
	for _, r := range name {
		if r == ' ' {
			out = append(out, '_')
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}
