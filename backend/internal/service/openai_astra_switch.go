package service

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	astraDisableFileEnv     = "SUB2API_ASTRA_EFFORT_DISABLE_FILE"
	defaultAstraDisableFile = "/etc/sub2api-astra-effort.disabled"
)

// Local emergency bypass. Only the operator controls the path. No database,
// admin API, polling worker or cache is required to turn the rule off.
// The atomic state suppresses repeated log messages; it never caches decisions.
var astraSwitchLogState atomic.Int32

func astraEffortEnabled() bool {
	path := strings.TrimSpace(os.Getenv(astraDisableFileEnv))
	if path == "" {
		if runtime.GOOS == "windows" {
			return true
		}
		path = defaultAstraDisableFile
	}
	const (
		active int32 = iota + 1
		disabled
		unavailable
	)
	state := int32(unavailable)
	if filepath.IsAbs(path) {
		_, err := os.Lstat(path) //nolint:gosec // G703: fixed path or operator-only absolute startup setting. No request input, content read or symlink follow.
		switch {
		case errors.Is(err, fs.ErrNotExist):
			state = active
		case err == nil:
			state = disabled
		}
	}
	if previous := astraSwitchLogState.Load(); previous != state && astraSwitchLogState.CompareAndSwap(previous, state) {
		logger.LegacyPrintf("service.openai_gateway", "[Astra] local effort rule enabled=%t marker_check_failed=%t", state == active, state == unavailable)
	}
	return state == active
}

type astraHTTPSwitchKey struct{}

// Decide once before group rewriting, including direct calls without a handler.
// The same request keeps its decision across account switches and compact retries.
func withAstraHTTPSwitch(ctx context.Context, model string) context.Context {
	if ctx.Value(astraHTTPSwitchKey{}) != nil || !isAstraEffortModel(model) {
		return ctx
	}
	return context.WithValue(ctx, astraHTTPSwitchKey{}, astraEffortEnabled())
}
