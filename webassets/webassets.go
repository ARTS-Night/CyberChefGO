// Package webassets embeds the built frontend. Build it with `npm run build`
// in web/ before producing a release binary.
package webassets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

func FS() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
