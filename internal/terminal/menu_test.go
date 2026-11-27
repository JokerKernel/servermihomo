package terminal

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSelectRetriesWithoutRedrawingMenu(t *testing.T) {
	withInput(t, "\n9\n1\n")

	var action int
	var err error
	output := captureStdout(t, func() {
		action, err = Select("测试菜单", -1, []MenuOption[int]{
			{Number: 1, Label: "继续", Value: 42},
			{Number: 0, Label: "返回", Value: 0},
		})
	})
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}
	if action != 42 {
		t.Fatalf("action = %d, want 42", action)
	}
	if count := strings.Count(output, "ServerMihomo  ›  测试菜单"); count != 1 {
		t.Fatalf("menu prints = %d, want 1\n%s", count, output)
	}
	for _, want := range []string{"无效选择，请输入 0 到 1 之间的数字。"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
	}
}

func TestSelectAcceptsReturnAliases(t *testing.T) {
	for _, input := range []string{"q\n", "Q\n", "exit\n", " EXIT \n"} {
		t.Run(strings.TrimSpace(input), func(t *testing.T) {
			withInput(t, input)

			action, err := Select("测试菜单", -1, []MenuOption[int]{
				{Number: 1, Label: "继续", Value: 1},
				{Number: 0, Label: "返回", Value: 0},
			})
			if err != nil {
				t.Fatalf("Select() error = %v", err)
			}
			if action != 0 {
				t.Fatalf("action = %d, want return action", action)
			}
		})
	}
}

func TestSelectRendersDescriptionAndDistinctReturn(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	withInput(t, "0\n")

	output := captureStdout(t, func() {
		_, _ = Select("安装与更新", -1, []MenuOption[int]{
			{Number: 1, Label: "本地安装", Description: "使用内嵌资源", Value: 1},
			{Number: 0, Label: "返回", Value: 0},
		})
	})

	for _, want := range []string{
		"ServerMihomo  ›  安装与更新",
		"1   本地安装          -- 使用内嵌资源",
		"0/q 返回",
		"❯ 请选择：",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
	}
	if strings.Contains(output, "\033[") {
		t.Fatalf("NO_COLOR output contains ANSI escape sequence: %q", output)
	}
}

func TestHomeTitleIncludesVersionAndPlatform(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	output := captureStdout(t, func() {
		HomeTitle("v1.2.3", "linux/arm64")
	})
	for _, want := range []string{"ServerMihomo", "[版本 v1.2.3]", "[linux/arm64]"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
	}
}

func TestConfirmationShortcuts(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  bool
		err   error
	}{
		{input: "\n"},
		{input: "n\n"},
		{input: "Q\n", err: ErrBack},
		{input: "0\n", err: ErrBack},
		{input: "1\n", want: true},
		{input: "invalid\ny\n", want: true},
	} {
		t.Run(strings.TrimSpace(tt.input), func(t *testing.T) {
			withInput(t, tt.input)
			got, err := ConfirmNoDefault("确认安装？")
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Fatalf("ConfirmNoDefault() = %t, %v; want %t, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestMenuSemanticColorsAndExplicitOverride(t *testing.T) {
	t.Setenv("TERM", "dumb")
	t.Setenv("NO_COLOR", "1")
	withInput(t, "0\n0\n")
	options := []MenuOption[int]{
		{Number: 1, Label: "安装", Description: "准备内核"},
		{Number: 2, Label: "卸载"},
		{Number: 0, Label: "退出"},
	}

	t.Setenv("SERVERMIHOMO_COLOR", "always")
	output := captureStdout(t, func() {
		_, _ = SelectHome("v1.2.3", "linux/amd64", options)
	})
	for _, want := range []string{
		boldOrange + "╭─ ServerMihomo" + reset,
		boldGreen + "[版本 v1.2.3] [linux/amd64]" + reset,
		blue + "1" + reset,
		gray + "-- 准备内核" + reset,
		yellow + "2" + reset,
		boldYellow + "0/q" + reset,
		blue + "❯ 请选择 [1]：" + reset,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q: %q", want, output)
		}
	}

	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("SERVERMIHOMO_COLOR", "never")
	output = captureStdout(t, func() {
		_, _ = SelectHome("v1.2.3", "linux/amd64", options)
	})
	if strings.Contains(output, "\033[") {
		t.Fatalf("explicitly disabled output contains ANSI escape sequences: %q", output)
	}
}

func withInput(t *testing.T, input string) {
	t.Helper()
	restore := SetInput(strings.NewReader(input))
	t.Cleanup(restore)
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	os.Stdout = writer
	defer func() {
		os.Stdout = originalStdout
	}()

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("close stdout writer error = %v", err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read stdout error = %v", err)
	}
	return string(data)
}
