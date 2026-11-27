package subscription

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"snailproxy/internal/domain/mihomo"
	"snailproxy/internal/terminal"
)

var errReturnToSubscriptionMenu = errors.New("返回订阅管理菜单")

type Action int

const (
	ActionReturn Action = iota
	ActionCreate
	ActionUpdate
	ActionModify
	ActionDelete
	ActionApply
)

func Select(store mihomo.Store, labels []string) (Action, error) {
	options := []terminal.MenuOption[Action]{
		{Number: 1, Label: "新增订阅", Description: "下载并保存新的 Clash 订阅", Value: ActionCreate},
	}
	if len(labels) > 0 {
		options = append(options,
			terminal.MenuOption[Action]{Number: 2, Label: "更新订阅", Description: "重新下载已有订阅", Value: ActionUpdate},
			terminal.MenuOption[Action]{Number: 3, Label: "修改订阅", Description: "修改名称或下载链接", Value: ActionModify},
			terminal.MenuOption[Action]{Number: 4, Label: "删除订阅", Description: "删除元数据和本地文件", Value: ActionDelete},
			terminal.MenuOption[Action]{Number: 5, Label: "应用订阅", Description: "设为 mihomo 当前配置并重启", Value: ActionApply},
		)
	}
	options = append(options, terminal.MenuOption[Action]{Number: 0, Label: "返回", Value: ActionReturn})

	return terminal.Select("订阅管理", 0, options, func() {
		configPath := store.FinalConfigPath()
		configStatus := "无法读取"
		if info, err := os.Stat(configPath); os.IsNotExist(err) {
			configStatus = "不存在"
		} else if err == nil && info.Mode().IsRegular() {
			configStatus = "已存在"
		}
		rows := [][2]string{
			{"订阅数量", fmt.Sprint(len(labels))},
			{"保存目录", store.ProfilesDir()},
			{"当前配置", configStatus},
			{"配置文件", configPath},
		}
		if len(labels) == 0 {
			rows = append(rows, [2]string{"订阅列表", "无"})
		}
		for i, label := range labels {
			rows = append(rows, [2]string{fmt.Sprintf("订阅 %d", i+1), label})
		}
		terminal.Card("当前订阅", rows)
	})
}

func SelectSubscription(labels []string) (int, error) {
	options := make([]terminal.MenuOption[int], 0, len(labels)+1)
	for i, label := range labels {
		options = append(options, terminal.MenuOption[int]{
			Number: i + 1,
			Label:  label,
			Value:  i,
		})
	}
	options = append(options, terminal.MenuOption[int]{Number: 0, Label: "返回", Value: -1})
	return terminal.Select("订阅管理 › 选择订阅", -1, options)
}

func PromptSubscriptionURL() (string, error) {
	return PromptSubscriptionURLDefault("")
}

func PromptSubscriptionURLDefault(defaultURL string) (string, error) {
	return promptSubscriptionField("Clash 订阅链接", defaultURL)
}

func PromptSubscriptionName(defaultName string) (string, error) {
	return promptSubscriptionField("订阅名称", defaultName)
}

func promptSubscriptionField(label, defaultValue string) (string, error) {
	defaultValue = strings.TrimSpace(defaultValue)
	prompt := label + "（q/0 返回）"
	if defaultValue != "" {
		prompt += " [" + defaultValue + "]"
	}
	for {
		value, err := terminal.Ask(prompt + "：")
		if err != nil {
			return "", fmt.Errorf("读取用户输入失败: %w", err)
		}
		if strings.EqualFold(value, "q") || value == "0" {
			return "", errReturnToSubscriptionMenu
		}
		if value == "" {
			value = defaultValue
		}
		if value == "" {
			terminal.Warning(label + "不能为空。")
			continue
		}
		return value, nil
	}
}

func ConfirmDeleteSubscription(label string) (bool, error) {
	terminal.BeforeAction("订阅管理", "危险操作确认")
	terminal.Card("删除订阅", [][2]string{{"订阅", label}})
	return terminal.ConfirmNoDefault("是否删除订阅及本地文件？")
}
