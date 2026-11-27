package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"

	"snailproxy/internal/domain/mihomo"
	"snailproxy/internal/feature"
	"snailproxy/internal/infra/platform"
	"snailproxy/internal/selfmanage"
	"snailproxy/internal/terminal"
	"snailproxy/internal/version"
)

type appRuntime struct{}

var (
	uninstallSelfFunc = selfmanage.Uninstall
	updateSelfFunc    = selfmanage.Update
)

func (appRuntime) Terminal() terminal.Terminal {
	return terminal.Default()
}

func (appRuntime) NewMihomoStore() mihomo.Store {
	return mihomo.NewStore()
}

func (appRuntime) NewPlatformManager() (platform.Manager, error) {
	return platform.NewManager()
}

type mainMenuAction struct {
	feature feature.Feature
	exit    bool
}

func Run(ctx context.Context, args []string, registry feature.Registry) error {
	if handleVersionArg(args) {
		fmt.Println(version.Info())
		return nil
	}
	if handleSelfUpdateArg(args) {
		return updateSelfFunc(ctx)
	}
	if handleSelfUninstallArg(args) {
		return uninstallSelfFunc(ctx)
	}

	if err := platform.RequireSudo(); err != nil {
		return err
	}

	runtimeEnv := appRuntime{}
	for {
		action, err := selectMainMenu(registry)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if action.exit {
			terminal.Info("已退出。")
			return nil
		}

		if err := runSelectedFeature(ctx, runtimeEnv, action.feature); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func runSelectedFeature(ctx context.Context, runtimeEnv feature.Runtime, selected feature.Feature) error {
	err := selected.Run(ctx, runtimeEnv)
	if errors.Is(err, feature.ErrReturn) {
		return nil
	}
	return terminal.ReportAction(err)
}

func selectMainMenu(registry feature.Registry) (mainMenuAction, error) {
	features := registry.Features()
	options := make([]terminal.MenuOption[mainMenuAction], 0, len(features)+1)
	for i, feature := range features {
		description := ""
		if described, ok := feature.(interface{ Description() string }); ok {
			description = described.Description()
		}
		options = append(options, terminal.MenuOption[mainMenuAction]{
			Number:      i + 1,
			Label:       feature.Label(),
			Description: description,
			Value:       mainMenuAction{feature: feature},
		})
	}
	options = append(options, terminal.MenuOption[mainMenuAction]{
		Number: 0,
		Label:  "退出",
		Value:  mainMenuAction{exit: true},
	})

	return terminal.SelectHome(version.Version, "linux/"+runtime.GOARCH, options)
}

func handleVersionArg(args []string) bool {
	if len(args) != 1 {
		return false
	}

	switch strings.TrimSpace(args[0]) {
	case "-v", "--version", "version":
		return true
	default:
		return false
	}
}

func handleSelfUninstallArg(args []string) bool {
	if len(args) != 1 {
		return false
	}

	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "uninstall", "--uninstall":
		return true
	default:
		return false
	}
}

func handleSelfUpdateArg(args []string) bool {
	if len(args) != 1 {
		return false
	}

	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "update", "--update":
		return true
	default:
		return false
	}
}
