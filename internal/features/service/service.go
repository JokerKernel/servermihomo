package service

import (
	"context"
	"fmt"

	"snailproxy/internal/feature"
	"snailproxy/internal/infra/platform"
	"snailproxy/internal/terminal"
)

type Feature struct{}

func (Feature) ID() string {
	return "service"
}

func (Feature) Label() string {
	return "mihomo 服务与代理"
}

func (Feature) Description() string {
	return "控制服务并管理代理环境"
}

func (Feature) Order() int {
	return 30
}

func (Feature) Run(ctx context.Context, runtime feature.Runtime) error {
	manager, err := runtime.NewPlatformManager()
	if err != nil {
		return err
	}

	for {
		status := platform.ReadServiceStatus(ctx)
		proxy, proxyErr := platform.ReadProxyEnvironmentStatus()
		action, err := Select(status, proxy, proxyErr)
		if err != nil {
			return err
		}
		if action == ActionReturn {
			return feature.ErrReturn
		}

		terminal.BeforeAction("mihomo 服务与代理")
		if err := terminal.ReportAction(runServiceAction(ctx, manager, action)); err != nil {
			return err
		}
	}
}

func runServiceAction(ctx context.Context, manager platform.Manager, action Action) error {
	switch action {
	case ActionStart:
		return manager.StartService(ctx)
	case ActionRestart:
		return manager.RestartService(ctx)
	case ActionStop:
		return manager.StopService(ctx)
	case ActionWriteProxyEnv:
		return manager.WriteProxyEnvironment(ctx)
	case ActionClearProxyEnv:
		return manager.ClearProxyEnvironment(ctx)
	default:
		return fmt.Errorf("未知 mihomo 服务操作: %d", action)
	}
}
