package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io"
	"io/fs"
	"path"
)

//go:generate go run ../../cmd/resourcegen -target mihomo

//go:embed all:mihomo
var embeddedFiles embed.FS

const mihomoBundleRoot = "mihomo"

type MihomoPackageInfo struct {
	Name   string
	Size   int64
	SHA256 string
}

func BundledMihomoPackage(pattern string) (MihomoPackageInfo, error) {
	matches, err := fs.Glob(embeddedFiles, path.Join(mihomoBundleRoot, "packages", pattern))
	if err != nil {
		return MihomoPackageInfo{}, err
	}
	if len(matches) == 0 {
		return MihomoPackageInfo{}, fs.ErrNotExist
	}
	file, err := embeddedFiles.Open(matches[0])
	if err != nil {
		return MihomoPackageInfo{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return MihomoPackageInfo{}, err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return MihomoPackageInfo{}, err
	}
	return MihomoPackageInfo{
		Name:   info.Name(),
		Size:   info.Size(),
		SHA256: hex.EncodeToString(hash.Sum(nil)),
	}, nil
}
