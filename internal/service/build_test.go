package service

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	runtimeconfig "github.com/e2engine/core/execute/runtime/config"
	corelog "github.com/e2engine/core/pkg/log"
	dbconfig "github.com/e2engine/repository/sqlite/config"
	telemetryclient "github.com/e2engine/telemetry-go"

	"github.com/e2engine/mcp/internal/config"
	"github.com/e2engine/mcp/internal/util/paths"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("E2ENGINE_MCP_DB_NAME", "e2engine-test.sqlite")

	cfg, err := loadConfig(context.Background())
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}

	if cfg == nil {
		t.Fatal("loadConfig() = nil")
	}

	if cfg.DB == nil {
		t.Fatal("loadConfig() DB = nil")
	}

	if cfg.DB.Name != "e2engine-test.sqlite" {
		t.Errorf(
			"loadConfig() DB.Name = %q, want %q",
			cfg.DB.Name,
			"e2engine-test.sqlite",
		)
	}
}

func TestGetDataDir_FromEnvironment(t *testing.T) {
	want := filepath.Join(
		t.TempDir(),
		"e2engine-data",
	)

	t.Setenv("E2ENGINE_DATA_DIR", want)

	got, err := getDataDir()
	if err != nil {
		t.Fatalf("getDataDir() error = %v", err)
	}

	if got != want {
		t.Fatalf(
			"getDataDir() = %q, want %q",
			got,
			want,
		)
	}
}

func TestGetDataDir_TrimsEnvironment(t *testing.T) {
	want := filepath.Join(
		t.TempDir(),
		"e2engine-data",
	)

	t.Setenv(
		"E2ENGINE_DATA_DIR",
		"  "+want+"  ",
	)

	got, err := getDataDir()
	if err != nil {
		t.Fatalf("getDataDir() error = %v", err)
	}

	if got != want {
		t.Fatalf(
			"getDataDir() = %q, want %q",
			got,
			want,
		)
	}
}

func TestGetDataDir_RejectsRelativeEnvironment(t *testing.T) {
	t.Setenv("E2ENGINE_DATA_DIR", "relative/data")
	if _, err := getDataDir(); err == nil {
		t.Fatal("accepted relative data directory")
	}
}

func TestGetDataDir_Default(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "empty",
			value: "",
		},
		{
			name:  "whitespace",
			value: "   ",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(
				"E2ENGINE_DATA_DIR",
				test.value,
			)

			want, err := paths.GetDataDir("e2engine")
			if err != nil {
				t.Fatalf(
					"paths.GetDataDir() error = %v",
					err,
				)
			}

			got, err := getDataDir()
			if err != nil {
				t.Fatalf(
					"getDataDir() error = %v",
					err,
				)
			}

			if got != want {
				t.Fatalf(
					"getDataDir() = %q, want %q",
					got,
					want,
				)
			}
		})
	}
}

func TestBuildLogger_DefaultConfig(t *testing.T) {
	logger, err := buildLogger(nil)
	if err != nil {
		t.Fatalf("buildLogger() error = %v", err)
	}
	if logger == nil {
		t.Fatal("buildLogger() = nil")
	}

	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})
}

func TestBuildRepositories(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)

	cfg := &config.Config{
		DB: &dbconfig.Config{
			Name:         "e2engine.sqlite",
			Driver:       "sqlite",
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
	}

	repositories, closer, err := buildRepositories(
		context.Background(),
		cfg,
	)
	if err != nil {
		t.Fatalf(
			"buildRepositories() error = %v",
			err,
		)
	}

	if closer == nil {
		t.Fatal("BuildRepositories() closer = nil")
	}

	t.Cleanup(func() {
		if err := closer.Close(); err != nil {
			t.Errorf("closer.Close() error = %v", err)
		}
	})

	// Check whichever repository fields are guaranteed by coreapi.Repositories.
	if repositories.Environment == nil {
		t.Error("repositories.Environment = nil")
	}
	if repositories.Test == nil {
		t.Error("repositories.Test = nil")
	}
	if repositories.TestExecution == nil {
		t.Error("repositories.TestExecution = nil")
	}
}

func TestBuildRepositoriesCreatesDataDir(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)
	cfg := &config.Config{DB: &dbconfig.Config{Name: "e2engine.sqlite", Driver: "sqlite"}}

	_, closer, err := buildRepositories(context.Background(), cfg)
	if err != nil {
		t.Fatalf("buildRepositories() error = %v", err)
	}
	t.Cleanup(func() {
		if err := closer.Close(); err != nil {
			t.Errorf("closer.Close() error = %v", err)
		}
	})
	if info, err := os.Stat(dataDir); err != nil || !info.IsDir() {
		t.Fatalf("data directory = %v, %v; want directory", info, err)
	}
}

func TestBuildRepositoriesRejectsInvalidDatabaseName(t *testing.T) {
	t.Setenv("E2ENGINE_DATA_DIR", t.TempDir())
	cfg := &config.Config{DB: &dbconfig.Config{Name: "../outside.sqlite", Driver: "sqlite"}}
	_, closer, err := buildRepositories(context.Background(), cfg)
	if err == nil || closer != nil {
		t.Fatalf("buildRepositories() closer = %v, error = %v; want rejection", closer, err)
	}
}

func TestBuildRepositoriesRejectsDSNInDataDir(t *testing.T) {
	t.Setenv("E2ENGINE_DATA_DIR", filepath.Join(t.TempDir(), "data?mode=memory"))
	cfg := &config.Config{DB: &dbconfig.Config{Name: "e2engine.sqlite", Driver: "sqlite"}}
	_, closer, err := buildRepositories(context.Background(), cfg)
	if err == nil || closer != nil {
		t.Fatalf("buildRepositories() closer = %v, error = %v; want rejection", closer, err)
	}
}

func TestPrepareDataDirPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "data")
	if err := prepareDataDir(path, false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("data directory mode = %o, want 700", got)
	}
}

func TestPrepareDataDirRejectsPublicDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := prepareDataDir(path, false); err == nil {
		t.Fatal("accepted public data directory")
	}
}

func TestPrepareDataDirMigratesDefault(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "e2engine")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := prepareDataDir(path, true); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("data directory mode = %o, want 700", got)
	}
}

func TestPrepareDataDirRejectsSymlink(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "data")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := prepareDataDir(link, false); err == nil {
		t.Fatal("accepted symlink data directory")
	}
}

func TestBuildCoreService(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)

	cfg := &config.Config{
		DB: &dbconfig.Config{
			Name:         "e2engine.sqlite",
			Driver:       "sqlite",
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
		Runtime: &runtimeconfig.Config{},
	}

	repositories, dbCloser, err := buildRepositories(
		context.Background(),
		cfg,
	)
	if err != nil {
		t.Fatalf(
			"buildRepositories() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := dbCloser.Close(); err != nil {
			t.Errorf("dbCloser.Close() error = %v", err)
		}
	})

	logger, err := corelog.NewSilentLogger()
	if err != nil {
		t.Fatalf(
			"corelog.NewSilentLogger() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})

	service, err := buildCoreService(
		cfg,
		logger,
		repositories,
	)
	if err != nil {
		t.Fatalf(
			"buildCoreService() error = %v",
			err,
		)
	}

	if service == nil {
		t.Fatal("buildCoreService() = nil")
	}
}

func TestBuildCapabilitiesService(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)

	cfg := &config.Config{
		DB: &dbconfig.Config{
			Name:         "e2engine.sqlite",
			Driver:       "sqlite",
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
		Runtime: &runtimeconfig.Config{},
	}

	repositories, dbCloser, err := buildRepositories(
		context.Background(),
		cfg,
	)
	if err != nil {
		t.Fatalf(
			"buildRepositories() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := dbCloser.Close(); err != nil {
			t.Errorf("dbCloser.Close() error = %v", err)
		}
	})

	logger, err := corelog.NewSilentLogger()
	if err != nil {
		t.Fatalf(
			"corelog.NewSilentLogger() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})

	coreService, err := buildCoreService(
		cfg,
		logger,
		repositories,
	)
	if err != nil {
		t.Fatalf(
			"buildCoreService() error = %v",
			err,
		)
	}

	capabilities := buildCapabilitiesService(coreService)
	if capabilities == nil {
		t.Fatal("buildCapabilitiesService() = nil")
	}
}

func TestBuildTelemetryService_Disabled(t *testing.T) {
	logger, err := corelog.NewSilentLogger()
	if err != nil {
		t.Fatalf("corelog.NewSilentLogger() error = %v", err)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})

	client := buildTelemetryService(
		context.Background(),
		&telemetryclient.Config{Disabled: true},
		logger,
	)
	if client == nil {
		t.Fatal("buildTelemetryService() = nil")
	}
	if !client.IsDisabled() {
		t.Error("buildTelemetryService() client is enabled, want disabled")
	}
}

func TestBuildTelemetryService_InvalidConfigIsBestEffort(t *testing.T) {
	logger, err := corelog.NewSilentLogger()
	if err != nil {
		t.Fatalf("corelog.NewSilentLogger() error = %v", err)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})

	client := buildTelemetryService(context.Background(), nil, logger)
	if client != nil {
		t.Errorf("buildTelemetryService() = %#v, want nil", client)
	}
}

func TestBuild(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)

	service, err := build(context.Background())
	if err != nil {
		t.Fatalf(
			"build() error = %v",
			err,
		)
	}

	if service == nil {
		t.Fatal("build() = nil")
	}

	t.Cleanup(func() {
		if err := service.Close(); err != nil {
			t.Errorf(
				"service.Close() error = %v",
				err,
			)
		}
	})
}
