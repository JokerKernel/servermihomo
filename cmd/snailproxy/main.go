//go:build linux

package main

import (
	"context"
	"os"

	"snailproxy/internal/app"
	"snailproxy/internal/features"
	"snailproxy/internal/terminal"
)

func main() {
	if err := app.Run(context.Background(), os.Args[1:], features.Default()); err != nil {
		terminal.Error(err.Error())
		os.Exit(1)
	}
}
