package main

//go:generate go run -mod=mod github.com/google/wire/cmd/wire ./internal/app

import (
	"os"

	"clomery/cmd"
)

func main() {
	// 执行命令
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
