// Package logger provides the process-wide application logger so every
// component obtains the same configured *slog.Logger instead of each wiring up
// its own handler.
package logger

import (
	"log/slog"
	"os"
	"sync"
)

var (
	once sync.Once
	log  *slog.Logger
)

// Get returns the shared logger, configuring it on first use. It also installs
// the logger as the slog default so stray slog.Default() calls behave too.
func Get() *slog.Logger {
	once.Do(func() {
		log = slog.New(slog.NewTextHandler(os.Stderr, nil))
		slog.SetDefault(log)
	})
	return log
}
