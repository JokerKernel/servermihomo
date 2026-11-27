package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"snailproxy/internal/feature"
	"snailproxy/internal/features"
	"snailproxy/internal/terminal"
)

func TestRunVersionArgReturnsBeforeSudoOrMenu(t *testing.T) {
	for _, arg := range []string{"--version", "-v", "version"} {
		t.Run(arg, func(t *testing.T) {
			if err := Run(context.Background(), []string{arg}, feature.Registry{}); err != nil {
				t.Fatalf("Run(%q) error = %v", arg, err)
			}
		})
	}
}

func TestHandleSelfUninstallArg(t *testing.T) {
	for _, arg := range []string{"uninstall", "--uninstall", " UNINSTALL "} {
		if !handleSelfUninstallArg([]string{arg}) {
			t.Errorf("handleSelfUninstallArg(%q) = false", arg)
		}
	}
	for _, args := range [][]string{nil, {"remove"}, {"uninstall", "extra"}} {
		if handleSelfUninstallArg(args) {
			t.Errorf("handleSelfUninstallArg(%q) = true", args)
		}
	}
}

func TestHandleSelfUpdateArg(t *testing.T) {
	for _, arg := range []string{"update", "--update", " UPDATE "} {
		if !handleSelfUpdateArg([]string{arg}) {
			t.Errorf("handleSelfUpdateArg(%q) = false", arg)
		}
	}
	for _, args := range [][]string{nil, {"upgrade"}, {"update", "extra"}} {
		if handleSelfUpdateArg(args) {
			t.Errorf("handleSelfUpdateArg(%q) = true", args)
		}
	}
}

func TestRunSelfUpdateDelegatesToRepositoryScript(t *testing.T) {
	original := updateSelfFunc
	t.Cleanup(func() { updateSelfFunc = original })

	called := false
	updateSelfFunc = func(context.Context) error {
		called = true
		return nil
	}
	if err := Run(context.Background(), []string{"update"}, feature.Registry{}); err != nil {
		t.Fatalf("Run(update) error = %v", err)
	}
	if !called {
		t.Fatal("repository install script was not delegated to")
	}
}

func TestRunSelfUninstallDelegatesToRepositoryScript(t *testing.T) {
	original := uninstallSelfFunc
	t.Cleanup(func() { uninstallSelfFunc = original })

	called := false
	uninstallSelfFunc = func(context.Context) error {
		called = true
		return nil
	}
	if err := Run(context.Background(), []string{"uninstall"}, feature.Registry{}); err != nil {
		t.Fatalf("Run(uninstall) error = %v", err)
	}
	if !called {
		t.Fatal("repository install script was not delegated to")
	}
}

func TestSelectMainMenuUsesDefaultRegistryOrder(t *testing.T) {
	tests := []struct {
		input  string
		wantID string
	}{
		{input: "\n", wantID: "install"},
		{input: "1\n", wantID: "install"},
		{input: "2\n", wantID: "subscription"},
		{input: "3\n", wantID: "service"},
		{input: "4\n", wantID: "uninstall"},
	}

	for _, tt := range tests {
		t.Run(strings.TrimSpace(tt.input), func(t *testing.T) {
			withInput(t, tt.input)

			action, err := selectMainMenu(features.Default())
			if err != nil {
				t.Fatalf("selectMainMenu() error = %v", err)
			}
			if action.exit {
				t.Fatal("action.exit = true, want feature")
			}
			if action.feature.ID() != tt.wantID {
				t.Fatalf("feature ID = %q, want %q", action.feature.ID(), tt.wantID)
			}
		})
	}

	withInput(t, "0\n")
	action, err := selectMainMenu(features.Default())
	if err != nil {
		t.Fatalf("selectMainMenu() exit error = %v", err)
	}
	if !action.exit {
		t.Fatal("action.exit = false, want true")
	}
}

func TestSelectMainMenuIsGeneratedFromRegistry(t *testing.T) {
	registry := feature.MustRegistry(
		testFeature{id: "install", label: "安装与更新", order: 10},
		testFeature{id: "service", label: "mihomo 服务与代理", order: 30},
	)
	withInput(t, "9\n2\n")

	var action mainMenuAction
	var err error
	output := captureStdout(t, func() {
		action, err = selectMainMenu(registry)
	})
	if err != nil {
		t.Fatalf("selectMainMenu() error = %v", err)
	}
	if action.feature.ID() != "service" {
		t.Fatalf("feature ID = %q, want service", action.feature.ID())
	}
	if strings.Contains(output, "订阅管理") {
		t.Fatalf("output contains unregistered feature:\n%s", output)
	}
	if !strings.Contains(output, "无效选择，请输入 0 到 2 之间的数字。") {
		t.Fatalf("output prompt range should follow registry size:\n%s", output)
	}
	for _, want := range []string{"ServerMihomo", "[版本 dev]", "[linux/"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing home detail %q:\n%s", want, output)
		}
	}
}

func TestRunSelectedFeatureReturnSkipsCompletionAndPause(t *testing.T) {
	selected := testFeature{
		run: func(context.Context, feature.Runtime) error {
			fmt.Println("已返回。")
			return feature.ErrReturn
		},
	}

	var err error
	output := captureStdout(t, func() {
		err = runSelectedFeature(context.Background(), nil, selected)
	})
	if err != nil {
		t.Fatalf("runSelectedFeature() error = %v", err)
	}
	if !strings.Contains(output, "已返回。") {
		t.Fatalf("output should contain return message:\n%s", output)
	}
	for _, unwanted := range []string{"操作完成。", "按 Enter 返回菜单……"} {
		if strings.Contains(output, unwanted) {
			t.Fatalf("output should not contain %q:\n%s", unwanted, output)
		}
	}
}

func TestRunSelectedFeatureSuccessDoesNotPauseRedirectedOutput(t *testing.T) {
	withInput(t, "\n")

	var err error
	output := captureStdout(t, func() {
		err = runSelectedFeature(context.Background(), nil, testFeature{})
	})
	if err != nil {
		t.Fatalf("runSelectedFeature() error = %v", err)
	}
	if !strings.Contains(output, "操作完成。") || strings.Contains(output, "按 Enter 返回菜单……") {
		t.Fatalf("expected completion without a pause:\n%s", output)
	}
}

type testFeature struct {
	id    string
	label string
	order int
	run   func(context.Context, feature.Runtime) error
}

func (f testFeature) ID() string {
	return f.id
}

func (f testFeature) Label() string {
	return f.label
}

func (f testFeature) Order() int {
	return f.order
}

func (f testFeature) Run(ctx context.Context, runtime feature.Runtime) error {
	if f.run != nil {
		return f.run(ctx, runtime)
	}
	return nil
}

func withInput(t *testing.T, input string) {
	t.Helper()
	restore := terminal.SetInput(strings.NewReader(input))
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
