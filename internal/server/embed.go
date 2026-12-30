package server

import (
	"embed"
	"io/fs"
)

//go:embed dist
var distRaw embed.FS

func distFS() fs.FS {
	sub, err := fs.Sub(distRaw, "dist")
	if err != nil {
		return distRaw
	}
	return sub
}
