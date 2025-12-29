package static

import (
	"embed"
	"io/fs"
)

//go:embed dist/* dist/assets/*
var embedded embed.FS

func DistFS() (fs.FS, error) {
	return fs.Sub(embedded, "dist")
}

func HasIndex() bool {
	_, err := fs.Stat(embedded, "dist/index.html")
	return err == nil
}
