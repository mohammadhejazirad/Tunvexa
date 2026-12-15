// Package wizard is the only owner of the go-tui event loop.
package wizard

import (
	"context"
	tui "github.com/grindlemire/go-tui"
	"tunvexa/internal/app"
	"tunvexa/internal/storage"
)

//go:generate go tool tui generate doctor.gsx

func Run(ctx context.Context, r app.Runtime) (bool, error) {
	p := &panel{report: r.Doctor(), page: tui.NewState(0)}
	a, err := tui.NewApp(tui.WithRootComponent(p), tui.WithoutMouse())
	if err != nil {
		return false, err
	}
	stop := context.AfterFunc(ctx, a.Stop)
	defer stop()
	err = a.Run()
	closeErr := a.Close()
	if err != nil {
		return false, err
	}
	if closeErr != nil {
		return false, closeErr
	}
	if p.setup && ctx.Err() == nil {
		lock, e := storage.Acquire(r.Store.Dir, false)
		if e != nil {
			return false, e
		}
		lock.Close()
		return true, nil
	}
	return false, nil
}
