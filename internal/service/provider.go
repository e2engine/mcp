package service

import (
	"context"
	"sync"

	"github.com/ygrebnov/errorc"

	"github.com/e2engine/mcp/pkg/errors"
)

type Provider struct {
	once sync.Once

	app *Service
	err error
}

func NewProvider() *Provider {
	return &Provider{}
}

func (p *Provider) Get(ctx context.Context) (*Service, error) {
	p.once.Do(func() {
		p.app, p.err = build(ctx)
	})

	if p.err != nil {
		return nil, p.err
	}

	return p.app, nil
}

func (p *Provider) Close() error {
	if p == nil {
		return nil
	}
	if p.app == nil {
		return nil
	}

	if err := p.app.Close(); err != nil {
		return errorc.WithCause(errors.ErrFailedToCloseService, err)
	}

	return nil
}
