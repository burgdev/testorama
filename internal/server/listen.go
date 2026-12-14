package server

import (
	"context"
	"errors"
	"net"
)

// ListenTCP binds a TCP listener on addr under ctx. A nil context fails
// closed immediately without panicking, substituting context.Background(),
// or reaching bind(2). An already-done context refuses the bind immediately
// with ctx.Err() and a nil listener for every address shape (numeric,
// empty-host redirect, or named) without reaching bind(2) or relying on
// (*net.ListenConfig).Listen's resolver path (fix-guards-complete-legible,
// server-ops "A cancelled serve refuses every TCP listener bind").
func ListenTCP(ctx context.Context, addr string) (net.Listener, error) {
	if ctx == nil {
		return nil, errors.New("server: nil context")
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	var listenCfg net.ListenConfig
	return listenCfg.Listen(ctx, "tcp", addr)
}
