package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/e2engine/mcp/internal/service"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	p := service.NewProvider()
	defer func() {
		if err := p.Close(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
		}
	}()

	s, err := p.Get(ctx)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if errRun := s.Run(ctx); errRun != nil {
		_, _ = fmt.Fprintln(os.Stderr, errRun)
		return 1
	}
	return 0
}
