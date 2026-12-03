package config_test

import (
	"context"
	"testing"

	"github.com/ygrebnov/log"

	"github.com/e2engine/mcp/internal/config"
)

func TestLoad_DBNameValidation(t *testing.T) {
	t.Setenv("E2ENGINE_MCP_DB_NAME", "../outside.sqlite")
	if _, err := config.Load(context.Background(), nil); err == nil {
		t.Fatal("accepted unsafe database name")
	}
	t.Setenv("E2ENGINE_MCP_DB_NAME", "e2engine-2.sqlite")
	if _, err := config.Load(context.Background(), nil); err != nil {
		t.Fatalf("rejected valid database name: %v", err)
	}
}

func TestGetDefaultLoggerConfig(t *testing.T) {
	cfg, err := config.GetDefaultLoggerConfig()
	if err != nil {
		t.Fatalf("GetDefaultLoggerConfig() error = %v", err)
	}

	if cfg == nil {
		t.Fatal("GetDefaultLoggerConfig() = nil")
	}

	if cfg.AppName != "e2engine-mcp" {
		t.Errorf(
			"AppName = %q, want %q",
			cfg.AppName,
			"e2engine-mcp",
		)
	}

	if len(cfg.Sinks) != 2 {
		t.Fatalf(
			"len(Sinks) = %d, want 2",
			len(cfg.Sinks),
		)
	}

	if cfg.Sinks[0].Kind != log.KindStdErr {
		t.Errorf(
			"Sinks[0].Kind = %q, want %q",
			cfg.Sinks[0].Kind,
			log.KindStdErr,
		)
	}

	if cfg.Sinks[1].Kind != log.KindFile {
		t.Errorf(
			"Sinks[1].Kind = %q, want %q",
			cfg.Sinks[1].Kind,
			log.KindFile,
		)
	}

	if cfg.Sinks[1].Level != log.LevelDebug {
		t.Errorf(
			"Sinks[1].Level = %q, want %q",
			cfg.Sinks[1].Level,
			log.LevelDebug,
		)
	}
}

func TestConfig_Validate_NilOptionalConfigs(t *testing.T) {
	cfg := &config.Config{}

	err := cfg.Validate(context.Background())
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestConfig_Validate_DefaultLoggerConfig(t *testing.T) {
	loggerCfg, err := config.GetDefaultLoggerConfig()
	if err != nil {
		t.Fatalf("GetDefaultLoggerConfig() error = %v", err)
	}

	cfg := &config.Config{
		Logger: loggerCfg,
	}

	if err := cfg.Validate(context.Background()); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestLoad_Defaults(t *testing.T) {
	cfg, err := config.Load(
		context.Background(),
		nil,
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg == nil {
		t.Fatal("Load() = nil")
	}

	if cfg.DB == nil {
		t.Error("DB = nil, want default config")
	}

	if cfg.Runtime == nil {
		t.Error("Runtime = nil, want default config")
	}

	if cfg.Telemetry == nil {
		t.Error("Telemetry = nil, want default config")
	}
}

func TestLoad_EnvironmentPrefix(t *testing.T) {
	t.Setenv(
		"E2ENGINE_MCP_DB_NAME",
		"test.sqlite",
	)

	cfg, err := config.Load(
		context.Background(),
		nil,
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg == nil {
		t.Fatal("Load() = nil")
	}

	if cfg.DB == nil {
		t.Fatal("DB = nil")
	}

	if cfg.DB.Name != "test.sqlite" {
		t.Errorf(
			"DB.Name = %q, want %q",
			cfg.DB.Name,
			"test.sqlite",
		)
	}
}
