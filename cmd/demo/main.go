package main

import (
	"log/slog"

	"github.com/dsx137/e2ee_demo/internal/logging"
)

func main() {
	logging.Init()
	slog.Info("hello world")
}
