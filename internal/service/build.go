package service

import (
	"context"
	nativeerrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	coreapi "github.com/e2engine/core/api"
	"github.com/e2engine/core/pkg/keys"
	corelog "github.com/e2engine/core/pkg/log"
	repository "github.com/e2engine/repository/sqlite"
	dbconfig "github.com/e2engine/repository/sqlite/config"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/ygrebnov/errorc"
	sharedfs "github.com/ygrebnov/fs"
	"github.com/ygrebnov/log"
	modellib "github.com/ygrebnov/model"

	"github.com/e2engine/mcp/internal/config"
	serverpkg "github.com/e2engine/mcp/internal/server"
	"github.com/e2engine/mcp/internal/util/paths"
	"github.com/e2engine/mcp/pkg/errors"
)

func build(ctx context.Context) (s *Service, buildErr error) {
	serviceCloser := newCloser()

	defer func() {
		if buildErr != nil {
			buildErr = nativeerrors.Join(buildErr, serviceCloser.Close())
		}
	}()

	cfg, err := loadConfig(ctx)
	if err != nil {
		buildErr = err
		return
	}

	logger, err := buildLogger(cfg.Logger)
	if err != nil {
		buildErr = err
		return
	}
	serviceCloser.Add(logger)

	repositories, dbCloser, err := buildRepositories(ctx, cfg)
	if err != nil {
		buildErr = err
		return
	}
	serviceCloser.Add(dbCloser)

	cService, err := buildCoreService(
		cfg,
		logger,
		repositories,
	)
	if err != nil {
		buildErr = err
		return
	}

	capabilities := buildCapabilitiesService(cService)

	telemetry := buildTelemetryService(ctx, cfg.Telemetry, logger)
	server := buildServer(logger, capabilities, telemetry)

	return newService(
		cfg,
		logger,
		serviceCloser,
		server,
	), nil
}

func loadConfig(ctx context.Context) (*config.Config, error) {
	// TODO: capture log message and add to log after it is initialized.
	configLogger, _ := corelog.NewSilentLogger()
	defer configLogger.Close()

	cfg, err := config.Load(ctx, configLogger)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func buildLogger(cfg *log.Config) (corelog.Logger, error) {
	if cfg == nil {
		var err error
		cfg, err = config.GetDefaultLoggerConfig()
		if err != nil {
			return nil, err
		}
	}

	logger, err := corelog.NewLogger(cfg)
	if err != nil {
		if logger != nil {
			err = nativeerrors.Join(err, logger.Close())
		}

		return nil, errorc.WithCause(errors.ErrCannotInitializeLogger, err)
	}

	return logger, nil
}

func buildRepositories(ctx context.Context, cfg *config.Config) (coreapi.Repositories, closer, error) {
	if cfg == nil || cfg.DB == nil {
		return coreapi.Repositories{}, nil, fmt.Errorf("database configuration is required")
	}
	if errValidate := modellib.ValidateWithDefaults(
		ctx, cfg.DB, modellib.WithRules(dbconfig.GetValidationRules()...),
	); errValidate != nil {
		return coreapi.Repositories{}, nil, errValidate
	}
	dataPath, err := getDataDir()
	if err != nil {
		return coreapi.Repositories{}, nil, err
	}

	dbPath := filepath.Join(dataPath, cfg.DB.Name)
	if strings.ContainsRune(dbPath, '?') || strings.HasPrefix(dbPath, "file:") {
		return coreapi.Repositories{}, nil, fmt.Errorf("unsafe database path %q", dbPath)
	}
	defaultDataDir := strings.TrimSpace(os.Getenv("E2ENGINE_DATA_DIR")) == ""
	if errPrepare := prepareDataDir(dataPath, defaultDataDir); errPrepare != nil {
		return coreapi.Repositories{}, nil, errPrepare
	}

	dbConn, err := repository.Open(ctx, dbPath, cfg.DB)
	if err != nil {
		return coreapi.Repositories{}, nil, err
	}

	repositories := repository.NewRepositories(dbConn)

	return repositories, dbConn, nil
}

func getDataDir() (string, error) {
	if path := strings.TrimSpace(os.Getenv("E2ENGINE_DATA_DIR")); path != "" {
		if !filepath.IsAbs(path) {
			return "", fmt.Errorf("E2ENGINE_DATA_DIR must be an absolute path")
		}
		return path, nil
	}

	return paths.GetDataDir("e2engine") // E2Engine default data dir
}

func prepareDataDir(path string, migrateDefault bool) error {
	_, beforeErr := os.Lstat(path)
	if beforeErr != nil && !os.IsNotExist(beforeErr) {
		return beforeErr
	}
	created := os.IsNotExist(beforeErr)
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("unsafe data directory %q", path)
	}
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := sharedfs.ValidatePrivateDirectory(dir); err != nil {
		if nativeerrors.Is(err, sharedfs.ErrInsecurePermissions) && (created || migrateDefault) {
			return sharedfs.SetPrivateDirectory(dir)
		}
		return err
	}
	return nil
}

func buildCoreService(
	cfg *config.Config,
	logger corelog.Logger,
	repositories coreapi.Repositories,
) (*coreapi.Service, error) {
	opts := []coreapi.Option{
		coreapi.WithLogger(logger),
		coreapi.WithRuntimeConfig(cfg.Runtime),
	}

	return coreapi.NewService(
		repositories,
		opts...,
	)
}

func buildCapabilitiesService(coreService *coreapi.Service) serverpkg.Capabilities {
	return capabilitiesapi.NewCapabilities(coreService)
}

func buildTelemetryService(
	ctx context.Context,
	cfg *telemetryclient.Config,
	logger corelog.Logger,
) serverpkg.TelemetryClient {
	client, err := telemetryclient.NewClient(cfg)
	if err != nil {
		logger.Debug(
			"failed to construct telemetry client",
			log.Err(keys.Cause, err),
		)

		return nil
	}

	if errInit := client.Initialize(ctx); errInit != nil {
		logger.Debug(
			"failed to initialize telemetry client",
			log.Err(keys.Cause, errInit),
		)

		return nil
	}

	return client
}

func buildServer(
	logger corelog.Logger,
	capabilities serverpkg.Capabilities,
	telemetry serverpkg.TelemetryClient,
) *serverpkg.Server {
	s := serverpkg.New(logger, capabilities, telemetry)
	s.Configure()

	return s
}
