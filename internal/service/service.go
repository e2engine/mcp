package service

import (
	"context"
	"errors"

	"github.com/e2engine/core/pkg/log"

	"github.com/e2engine/mcp/internal/config"
	"github.com/e2engine/mcp/internal/server"
)

type Service struct {
	cfg    *config.Config
	logger log.Logger
	closer *closerStack

	server *server.Server
}

func newService(
	cfg *config.Config,
	logger log.Logger,
	closer *closerStack,
	s *server.Server,
) *Service {
	return &Service{
		cfg:    cfg,
		logger: logger,
		closer: closer,
		server: s,
	}
}

func (s *Service) Run(ctx context.Context) error {
	return s.server.Run(ctx)
}

func (s *Service) GetConfig() *config.Config {
	return s.cfg
}

func (s *Service) GetLogger() log.Logger {
	return s.logger
}

func (s *Service) Close() error {
	if s.closer == nil {
		return nil
	}

	return s.closer.Close()
}

type closerStack struct {
	stack []closer
}

type closer interface {
	Close() error
}

func newCloser(stack ...closer) *closerStack {
	return &closerStack{
		stack: stack,
	}
}

func (c *closerStack) Add(resource closer) {
	if resource == nil {
		return
	}
	c.stack = append(c.stack, resource)
}

func (c *closerStack) Close() error {
	var closeErr error
	for i := len(c.stack) - 1; i >= 0; i-- {
		closeErr = errors.Join(
			closeErr,
			c.stack[i].Close(),
		)
	}
	return closeErr
}
