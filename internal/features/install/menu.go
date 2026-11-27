package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"snailproxy/internal/assets"
	"snailproxy/internal/infra/github"
	"snailproxy/internal/terminal"
)

type Action int

const (
	ActionReturn Action = iota
	ActionLocal
	ActionOnline
	ActionService
)

func Select(ctx context.Context, binaryPath string) (Action, error) {
	return terminal.Select("安装与更新", -1, []terminal.MenuOption[Action]{
		{Number: 1, Label: "本地安装", Description: "使用程序内嵌资源，无需联网", Value: ActionLocal},
		{Number: 2, Label: "在线安装 mihomo", Description: "从 GitHub 获取当前架构版本", Value: ActionOnline},
		{Number: 3, Label: "安装/更新 systemd 服务", Description: "写入服务配置，默认不启动", Value: ActionService},
		{Number: 0, Label: "返回", Value: ActionReturn},
	}, func() {
		terminal.Card("已安装的 mihomo", installedMihomoCardRows(ctx, binaryPath))
	})
}

func installedMihomoCardRows(ctx context.Context, binaryPath string) [][2]string {
	info, err := os.Stat(binaryPath)
	rows := [][2]string{{"程序路径", binaryPath}}
	if errors.Is(err, fs.ErrNotExist) {
		return append(rows, [2]string{"安装状态", "未安装"})
	}
	if err != nil || !info.Mode().IsRegular() {
		return append(rows, [2]string{"安装状态", "无法读取"})
	}

	return append(rows,
		[2]string{"安装状态", "已安装"},
		[2]string{"版本号", installedMihomoVersion(ctx, binaryPath)},
		[2]string{"大小", formatAssetSize(info.Size())},
	)
}

func installedMihomoVersion(ctx context.Context, binaryPath string) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, binaryPath, "-v").Output()
	if err != nil {
		return "无法读取"
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\n")
	for _, field := range strings.Fields(line) {
		if len(field) > 1 && field[0] == 'v' && field[1] >= '0' && field[1] <= '9' {
			return field
		}
	}
	return "无法读取"
}

var bundledMihomoPackage = sync.OnceValues(func() (assets.MihomoPackageInfo, error) {
	return assets.BundledMihomoPackage(bundledMihomoPackagePattern())
})

func printBundledMihomoCard(pkg assets.MihomoPackageInfo, err error) {
	rows := [][2]string{{"架构", "linux/" + runtime.GOARCH}}
	if errors.Is(err, fs.ErrNotExist) {
		terminal.Card("内置 mihomo", append(rows, [2]string{"安装包", "未内置"}))
		return
	}
	if err != nil {
		terminal.Card("内置 mihomo", append(rows, [2]string{"安装包", "无法读取"}))
		return
	}

	prefix, suffix, _ := strings.Cut(bundledMihomoPackagePattern(), "*")
	version := strings.TrimSuffix(strings.TrimPrefix(pkg.Name, prefix), suffix)
	if strings.HasSuffix(prefix, "-v") {
		version = "v" + version
	}
	terminal.Card("内置 mihomo", append(rows,
		[2]string{"版本号", version},
		[2]string{"安装包", pkg.Name},
		[2]string{"大小", formatAssetSize(pkg.Size)},
		[2]string{"SHA-256", pkg.SHA256},
	))
}

func SelectAsset(assets []github.Asset) (github.Asset, error) {
	options := make([]terminal.MenuOption[github.Asset], 0, len(assets)+1)
	for i, asset := range assets {
		options = append(options, terminal.MenuOption[github.Asset]{
			Number:      i + 1,
			Label:       asset.Name,
			Description: formatAssetSize(asset.Size),
			Value:       asset,
		})
	}
	options = append(options, terminal.MenuOption[github.Asset]{Number: 0, Label: "返回"})

	asset, err := terminal.Select("安装与更新 › 选择安装包", -1, options)
	if err != nil {
		return github.Asset{}, err
	}
	if asset.Name == "" {
		return github.Asset{}, errReturnToInstallMenu
	}
	return asset, nil
}

func formatAssetSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for value := size / unit; value >= unit; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func ConfirmOverwrite(path string) (bool, error) {
	fmt.Printf("本地文件已存在: %s\n", path)
	return terminal.ConfirmNoDefault("是否覆盖重新下载？回车使用已有安装包。")
}

func ConfirmOverwriteInstall(path string) (bool, error) {
	fmt.Printf("安装目录中已存在程序文件: %s\n", path)
	return terminal.ConfirmNoDefault("是否覆盖安装？回车取消。")
}
