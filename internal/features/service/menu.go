package service

import (
	"snailproxy/internal/infra/platform"
	"snailproxy/internal/terminal"
)

type Action int

const (
	ActionReturn Action = iota
	ActionStart
	ActionRestart
	ActionStop
	ActionWriteProxyEnv
	ActionClearProxyEnv
)

func Select(status platform.ServiceStatus, proxy platform.ProxyEnvironmentStatus, proxyErr error) (Action, error) {
	return terminal.Select("mihomo 服务与代理", 0, []terminal.MenuOption[Action]{
		{Number: 1, Label: "启动 mihomo 服务", Description: "启动已安装的 systemd 服务", Value: ActionStart},
		{Number: 2, Label: "重启 mihomo 服务", Description: "重新加载当前配置", Value: ActionRestart},
		{Number: 3, Label: "停止 mihomo 服务", Description: "停止代理服务", Value: ActionStop},
		{Number: 4, Label: "写入代理环境变量", Description: "配置当前用户 Shell 代理", Value: ActionWriteProxyEnv},
		{Number: 5, Label: "清除代理环境变量", Description: "移除本工具写入的代理配置", Value: ActionClearProxyEnv},
		{Number: 0, Label: "返回", Value: ActionReturn},
	}, func() {
		serviceState := displayServiceState(status.ActiveState)
		startupState := displayServiceState(status.Startup)
		if status.LoadState == "not-found" {
			serviceState = "未安装"
			startupState = "不适用"
		}
		proxyState := "未写入"
		if proxyErr != nil {
			proxyState = "无法读取"
		} else if proxy.Managed {
			proxyState = "已写入"
		}
		rows := [][2]string{
			{"systemd 单元", status.Unit},
			{"服务状态", serviceState},
			{"开机启动", startupState},
			{"Shell 代理", proxyState},
		}
		if proxy.Path != "" {
			rows = append(rows, [2]string{"配置文件", proxy.Path})
		}
		terminal.Card("服务与代理状态", rows)
	})
}

func displayServiceState(state string) string {
	switch state {
	case "active":
		return "运行中"
	case "inactive":
		return "已停止"
	case "activating":
		return "启动中"
	case "deactivating":
		return "停止中"
	case "reloading":
		return "重载中"
	case "failed":
		return "已失败"
	case "enabled":
		return "已启用"
	case "enabled-runtime":
		return "临时启用"
	case "disabled":
		return "未启用"
	case "masked", "masked-runtime":
		return "已屏蔽"
	case "static":
		return "静态单元"
	case "":
		return "无法读取"
	default:
		return state
	}
}
