package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"dz2/internal/di"
)

func main() {
	strategy := flag.String("strategy", "all", "правило итога: all (неоценённый критерий = 0) | graded (только оценённые)")
	decimals := flag.Int("decimals", 2, "округление итога до N знаков")
	demo := flag.Bool("demo", false, "прогнать сквозной сценарий и выйти")
	flag.Parse()

	container, err := di.Build(di.Config{Strategy: *strategy, Decimals: *decimals})
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка конфигурации:", err)
		os.Exit(2)
	}

	// Ctrl+C / SIGTERM: первый сигнал — мягкое завершение (текущая команда доделывается), второй — обычное аварийное поведение процесса.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()

	ui := di.NewConsole(container, os.Stdin, os.Stdout)
	if *demo {
		ui.Demo(ctx)
		return
	}
	ui.Run(ctx)
}
