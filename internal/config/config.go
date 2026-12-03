package config

import (
	"context"
	"strings"

	runtimeconfig "github.com/e2engine/core/execute/runtime/config"
	coremodel "github.com/e2engine/core/model"
	"github.com/e2engine/core/pkg/log"
	dbconfig "github.com/e2engine/repository/sqlite/config"
	telemetry "github.com/e2engine/telemetry-go"
	configlib "github.com/ygrebnov/config"
	"github.com/ygrebnov/errorc"
	loglib "github.com/ygrebnov/log"

	"github.com/e2engine/mcp/pkg/errors"
)

const appName = "e2engine-mcp"

type Config struct {
	// Logger is optional. If not provided, a default logger config will be used.
	// Default logger config is provided not via tags, but via GetDefaultLoggerConfig() function.
	Logger    *loglib.Config        `json:"logger,omitempty" yaml:"logger,omitempty" validateElem:"omitempty"`
	DB        *dbconfig.Config      `json:"db" yaml:"db" default:"dive" validateElem:"omitempty"`
	Runtime   *runtimeconfig.Config `json:"runtime" yaml:"runtime" default:"dive" validateElem:"omitempty"`
	Telemetry *telemetry.Config     `json:"telemetry,omitempty" yaml:"telemetry,omitempty" default:"dive"`
}

func (c *Config) Validate(ctx context.Context) error {
	if c.Logger != nil {
		if err := c.Logger.Validate(ctx); err != nil {
			return err
		}
	}

	return nil
}

func GetDefaultLoggerConfig() (*loglib.Config, error) {
	cfg := &loglib.Config{
		AppName: appName,
		Sinks: []loglib.SinkConfig{
			{Kind: loglib.KindStdErr},
			{Kind: loglib.KindFile, Level: loglib.LevelDebug},
		},
	}

	if err := cfg.ApplyDefaults(); err != nil {
		return nil, errorc.WithCause(errors.ErrCannotConfigureLogger, err)
	}

	return cfg, nil
}

func Load(ctx context.Context, logger log.Logger) (*Config, error) {
	var cfg Config
	if err := configlib.Load(
		ctx,
		&cfg,
		configlib.WithEnvPrefix(
			strings.ReplaceAll(strings.ToUpper(appName), "-", "_"),
		),
		configlib.WithAppName(appName),
		configlib.WithValidationRules(append(
			coremodel.GetValidationRules(),
			dbconfig.GetValidationRules()...,
		)...),
		configlib.WithLogger(logger),
	); err != nil {
		return nil, errorc.WithCause(errors.ErrCannotLoadConfig, err)
	}

	if err := cfg.Validate(ctx); err != nil {
		return nil, err
	}

	return &cfg, nil
}
