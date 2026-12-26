// Package handlers holds the functions that the interface calls. It connects
// the engine, which scans, to the interface, which shows.
package handlers

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/scan"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/catnet-io/app/internal/store"
)

type scanEngine interface {
	ScanStream(ctx context.Context, ips []string, cfg profile.ScanProfile, eventChan chan<- events.Event) error
}

// AppHandlers orchestrates backend operations for the frontend.
type AppHandlers struct {
	ctx    context.Context
	engine scanEngine
	// store is nil when the database could not be opened. Scans still work,
	// but only the last one is kept.
	store store.ScanStore
	// emit sends an event to the interface.
	emit func(name string, data ...any)

	mu       sync.Mutex
	stopScan context.CancelFunc
	// unsaved is the last scan, when it could not be saved.
	unsaved *store.ScanRecord
}

// NewAppHandlers creates a new AppHandlers instance.
func NewAppHandlers() *AppHandlers {
	return &AppHandlers{
		ctx:    context.Background(),
		engine: scan.NewEngine(),
		emit:   func(string, ...any) {},
	}
}

// Startup initializes the handlers and database.
func (a *AppHandlers) Startup(ctx context.Context) {
	a.ctx = ctx
	a.emit = func(name string, data ...any) { runtime.EventsEmit(ctx, name, data...) }

	appDir, err := os.UserConfigDir()
	if err != nil {
		runtime.LogErrorf(ctx, "History is off, there is no configuration folder: %v", err)
		return
	}
	dbStore, err := store.NewSQLiteStore(filepath.Join(appDir, "catnet", "store.db"))
	if err != nil {
		runtime.LogErrorf(ctx, "History is off, the database did not open: %v", err)
		return
	}
	a.store = dbStore
}
