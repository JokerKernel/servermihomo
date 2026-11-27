package assets

import (
	"embed"
	"io/fs"
	"path"
)

//go:generate go run ../../cmd/resourcegen -target mihomo

//go:embed all:mihomo
var embeddedFiles embed.FS

const mihomoBundleRoot = "mihomo"

func BundledMihomoPackage(pattern string) (fs.FileInfo, error) {
	matches, err := fs.Glob(embeddedFiles, path.Join(mihomoBundleRoot, "packages", pattern))
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fs.ErrNotExist
	}
	return fs.Stat(embeddedFiles, matches[0])
}
