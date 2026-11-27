package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type MenuOption[T any] struct {
	Number      int
	Label       string
	Description string
	Value       T
}

type Terminal interface {
	ReadLine() (string, error)
	ConfirmNoDefault(prompt string) (bool, error)
}

type stdTerminal struct{}

var ErrBack = errors.New("返回菜单")

var (
	input       io.Reader = os.Stdin
	stdinReader           = bufio.NewReader(input)
)

func Default() Terminal {
	return stdTerminal{}
}

func SetInput(reader io.Reader) func() {
	previousInput, previousReader := input, stdinReader
	input, stdinReader = reader, bufio.NewReader(reader)
	return func() {
		input, stdinReader = previousInput, previousReader
	}
}

func Select[T any](title string, defaultChoice int, options []MenuOption[T], content ...func()) (T, error) {
	return selectMenu(func() {
		MenuTitle(strings.Split(title, "›")...)
		for _, printContent := range content {
			printContent()
		}
	}, defaultChoice, options)
}

func SelectHome[T any](buildVersion, platform string, options []MenuOption[T]) (T, error) {
	defaultChoice := 0
	for _, option := range options {
		if option.Number == 1 {
			defaultChoice = 1
			break
		}
	}
	return selectMenu(func() {
		HomeTitle(buildVersion, platform)
	}, defaultChoice, options)
}

func selectMenu[T any](printHeading func(), defaultChoice int, options []MenuOption[T]) (T, error) {
	var zero T
	if len(options) == 0 {
		return zero, fmt.Errorf("菜单选项不能为空")
	}
	actions := make(map[int]T, len(options))
	minChoice, maxChoice := options[0].Number, options[0].Number
	ClearScreen()
	printHeading()
	for _, option := range options {
		actions[option.Number] = option.Value
		minChoice = min(minChoice, option.Number)
		maxChoice = max(maxChoice, option.Number)
		printMenuOption(option.Number, option.Label, option.Description)
	}

	prompt := "❯ 请选择："
	if _, ok := actions[defaultChoice]; ok {
		prompt = fmt.Sprintf("❯ 请选择 [%d]：", defaultChoice)
	}
	fmt.Println()
	invalidShown := false
	for {
		fmt.Print(paint(blue, prompt))
		value, pasted, err := readChoice()
		if err != nil {
			return zero, err
		}
		number, parseErr := strconv.Atoi(value)
		switch {
		case value == "":
			number, parseErr = defaultChoice, nil
		case strings.EqualFold(value, "q"), strings.EqualFold(value, "exit"):
			number, parseErr = 0, nil
		}
		if action, ok := actions[number]; parseErr == nil && ok {
			return action, nil
		}

		eraseChoiceRetry()
		if pasted {
			Warning("检测到粘贴了多行内容，已忽略多余输入。")
			invalidShown = true
		} else if value != "" && !invalidShown {
			Warning(fmt.Sprintf("无效选择，请输入 %d 到 %d 之间的数字。", minChoice, maxChoice))
			invalidShown = true
		}
	}
}

func Ask(prompt string) (string, error) {
	fmt.Print(paint(blue, prompt))
	value, _, err := readChoice()
	return value, err
}

func ConfirmNoDefault(prompt string) (bool, error) {
	return Default().ConfirmNoDefault(prompt)
}

func (stdTerminal) ConfirmNoDefault(prompt string) (bool, error) {
	fmt.Println(strings.TrimSpace(prompt))
	invalidShown := false
	for {
		fmt.Print(paint(boldYellow, "确认操作？[Y/1=确认，Q/0=返回]： "))
		value, pasted, err := readChoice()
		if err != nil {
			return false, err
		}
		switch strings.ToLower(value) {
		case "1", "y", "yes":
			return true, nil
		case "0", "q":
			return false, ErrBack
		case "", "n", "no":
			return false, nil
		}
		eraseChoiceRetry()
		if pasted {
			Warning("检测到粘贴了多行内容，已忽略多余输入。")
			invalidShown = true
		} else if !invalidShown {
			Warning("输入无效，请输入 yes/y 或 1 确认，或输入 q/0 返回当前菜单。")
			invalidShown = true
		}
	}
}

func readChoice() (string, bool, error) {
	line, err := ReadLine()
	if err != nil && len(line) == 0 {
		return "", false, err
	}
	pasted := discardBufferedInput()
	return strings.TrimSpace(line), pasted, nil
}

func ReadLine() (string, error) {
	return Default().ReadLine()
}

func (stdTerminal) ReadLine() (string, error) {
	return stdinReader.ReadString('\n')
}

func Interactive(stream any) bool {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb") {
		return false
	}
	file, ok := stream.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func interactiveUI() bool {
	return Interactive(os.Stdout) && Interactive(input)
}

func discardBufferedInput() bool {
	if !interactiveUI() || stdinReader.Buffered() == 0 {
		return false
	}
	_, _ = stdinReader.Discard(stdinReader.Buffered())
	return true
}

func ClearScreen() {
	if interactiveUI() {
		fmt.Print("\033[H\033[2J\033[3J")
	}
}

func eraseChoiceRetry() {
	if interactiveUI() {
		fmt.Print("\033[1A\r\033[2K")
	}
}

func BeforeAction(parts ...string) {
	ClearScreen()
	MenuTitle(parts...)
}

func ReportAction(err error) error {
	if errors.Is(err, ErrBack) {
		return nil
	}
	if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
		return err
	}
	if err != nil {
		Error(err.Error())
	} else {
		Success("操作完成。")
	}
	if interactiveUI() {
		fmt.Print("\n按 Enter 返回菜单……")
		_, _, err := readChoice()
		return err
	}
	return nil
}
