package paths

import (
	nativeerrors "errors"

	"github.com/ygrebnov/errorc"
	fspath "github.com/ygrebnov/fs/path"

	"github.com/e2engine/mcp/pkg/errors"
)

// GetDataDir returns the OS-specific per-user application data directory.
func GetDataDir(appName string) (string, error) {
	dir, err := fspath.DataDir(appName)
	if nativeerrors.Is(err, fspath.ErrCannotResolveHome) {
		return "", errorc.WithCause(errors.ErrCannotResolveUserHomeDir, err)
	}
	return dir, err
}
