// Package main запускает агент сбора метрик.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"go-musthave-metrics-tpl/internal/agent/config"
	"go-musthave-metrics-tpl/internal/agent/service"
	"go-musthave-metrics-tpl/internal/buildinfo"
)

// Информация о сборке задаётся при компиляции флагом -ldflags "-X main.<имя>=<значение>".
var buildVersion string
var buildDate string
var buildCommit string

func main() {
	buildinfo.Print(os.Stdout, buildVersion, buildDate, buildCommit)

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		exit(1)
	}
}

func run() error {
	cfg := config.ParseAgent()

	log, err := zap.NewProduction()
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	service.New(cfg, log.Named("agent")).Run(ctx)
	return nil
}

func exit(code int) {
	os.Exit(code)
}
