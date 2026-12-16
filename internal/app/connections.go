package app

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"slices"
	"time"
)

const connectionTimeout = 30 * time.Second

// Services an admin can test the connection to.
const (
	ServiceReader = "reader"
	ServiceFolder = "folder"
)

// ConnectionResult is the outcome of a connection test.
type ConnectionResult struct {
	DurationMS int64  `json:"durationMs"`
	Error      string `json:"error,omitempty" doc:"technical reason of a failed test; absent on success"`
}

// Connections lists the configured services.
func (a *App) Connections(u *User) ([]string, error) {
	if !u.Admin {
		return nil, ErrForbidden
	}
	return slices.Sorted(maps.Keys(a.ConnectionTests)), nil
}

// TestConnection checks that a configured service answers. It neither sends
// nor imports a receipt.
func (a *App) TestConnection(ctx context.Context, u *User, service string) (*ConnectionResult, error) {
	if !u.Admin {
		return nil, ErrForbidden
	}
	test, ok := a.ConnectionTests[service]
	if !ok {
		return nil, Invalid("connection.off", "this service is not configured")
	}
	ctx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()
	start := time.Now()
	err := test(ctx)
	result := &ConnectionResult{DurationMS: time.Since(start).Milliseconds()}
	if err != nil {
		result.Error = serviceError(err)
	}
	a.Log.Info("connection tested", "service", service, "took_ms", result.DurationMS, "err", result.Error)
	return result, nil
}

// serviceError describes a failed request to a service. It leaves out the address, which can name another user's folder
// or carry credentials.
func serviceError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if u, ok := errors.AsType[*url.Error](err); ok {
		err = u.Err
	}
	return err.Error()
}
