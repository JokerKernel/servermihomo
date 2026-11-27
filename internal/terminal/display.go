package terminal

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

const (
	reset      = "\033[0m"
	boldOrange = "\033[1;38;5;208m"
	orange     = "\033[38;5;208m"
	boldGreen  = "\033[1;32m"
	boldYellow = "\033[1;33m"
	boldRed    = "\033[1;31m"
	yellow     = "\033[33m"
	dim        = "\033[2m"
	blue       = "\033[34m"
	gray       = "\033[90m"
	white      = "\033[37m"
	headerRule = "╰──────────────────────────────────────────────"
)

func HomeTitle(buildVersion, platform string) {
	if buildVersion = strings.TrimSpace(buildVersion); buildVersion == "" {
		buildVersion = "dev"
	}
	metadata := "[版本 " + buildVersion + "]"
	if platform = strings.TrimSpace(platform); platform != "" {
		metadata += " [" + platform + "]"
	}
	fmt.Println(paint(boldOrange, "╭─ ServerMihomo"))
	fmt.Println(paint(orange, "│ mihomo 安装与配置工具  ") + paint(boldGreen, metadata))
	fmt.Println(paint(boldOrange, headerRule))
	fmt.Println()
}

func MenuTitle(parts ...string) {
	title := []string{"ServerMihomo"}
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			title = append(title, part)
		}
	}
	fmt.Println(paint(boldOrange, "╭─ "+strings.Join(title, "  ›  ")))
	fmt.Println(paint(boldOrange, headerRule))
	fmt.Println()
}

func Card(title string, rows [][2]string) {
	labelWidth := 10
	for _, row := range rows {
		if width := displayWidth(row[0]); width > 10 {
			labelWidth = max(labelWidth, width+2)
		}
	}
	fmt.Println(paint(boldOrange, "╭─ "+title))
	for _, row := range rows {
		label, value := row[0], row[1]
		switch value {
		case "未内置", "未安装", "无", "未启用", "未写入", "不存在", "不适用":
			value = paint(gray, value)
		case "无法读取", "已失败":
			value = paint(boldRed, value)
		case "运行中", "已启用", "已写入":
			value = paint(orange, value)
		case "已停止", "已屏蔽":
			value = paint(boldYellow, value)
		default:
			if label == "版本号" {
				value = paint(white, value)
			}
		}
		fmt.Printf("%s %s%s%s\n", paint(orange, "│"), label, strings.Repeat(" ", max(1, labelWidth-displayWidth(label))), value)
	}
	fmt.Println(paint(boldOrange, headerRule))
	fmt.Println()
}

func printMenuOption(number int, label, description string) {
	if number == 0 {
		fmt.Printf("  %s %s\n", paint(boldYellow, "0/q"), paint(dim, label))
		return
	}

	keyColor := blue
	if strings.Contains(label, "卸载") || strings.Contains(label, "删除") || strings.Contains(label, "清理数据") {
		keyColor = yellow
	}
	key := strconv.Itoa(number)
	fmt.Printf("  %s%s %s", paint(keyColor, key), strings.Repeat(" ", max(0, 3-len(key))), label)
	if description != "" {
		fmt.Print(strings.Repeat(" ", max(2, 18-displayWidth(label))) + paint(gray, "-- "+description))
	}
	fmt.Println()
}

func Info(message string) {
	detail(os.Stdout, blue, "提示", message)
}

func Success(message string) {
	detail(os.Stdout, boldGreen, "操作结果", message)
}

func Warning(message string) {
	detail(os.Stdout, boldYellow, "警告", message)
}

func Error(message string) {
	detail(os.Stderr, boldRed, "操作失败", message)
}

func detail(output io.Writer, style, label, text string) {
	width := max(22, displayWidth(label))
	bar := " " + paintFor(output, gray, "│") + " "
	continuation := strings.Repeat(" ", width) + bar
	fmt.Fprintln(output, paintFor(output, style, label)+strings.Repeat(" ", width-displayWidth(label))+bar+strings.ReplaceAll(text, "\n", "\n"+continuation))
}

func paint(style, text string) string {
	return paintFor(os.Stdout, style, text)
}

func paintFor(output io.Writer, style, text string) string {
	if !ColorEnabled(output) {
		return text
	}
	return style + text + reset
}

func ColorEnabled(output io.Writer) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SERVERMIHOMO_COLOR"))) {
	case "always", "1", "true", "yes":
		return true
	case "never", "0", "false", "no":
		return false
	}
	if _, disabled := os.LookupEnv("NO_COLOR"); disabled || strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return false
	}
	if forced := os.Getenv("CLICOLOR_FORCE"); forced != "" && forced != "0" {
		return true
	}
	return Interactive(output)
}

func displayWidth(value string) int {
	width := 0
	for _, r := range value {
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.IsControl(r) {
			continue
		}
		width++
		if r >= 0x1100 && (r <= 0x115f || r == 0x2329 || r == 0x232a ||
			(r >= 0x2e80 && r <= 0xa4cf && r != 0x303f) ||
			(r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) ||
			(r >= 0xfe10 && r <= 0xfe19) || (r >= 0xfe30 && r <= 0xfe6f) ||
			(r >= 0xff00 && r <= 0xff60) || (r >= 0xffe0 && r <= 0xffe6) ||
			(r >= 0x1f300 && r <= 0x1faff) || (r >= 0x20000 && r <= 0x3fffd)) {
			width++
		}
	}
	return width
}
