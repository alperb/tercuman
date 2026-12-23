package daemon

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// HTTPServer drains in-flight requests for up to drainTimeout on shutdown.
func HTTPServer(name string, server *http.Server, drainTimeout time.Duration) Daemon {
	if drainTimeout <= 0 {
		drainTimeout = 15 * time.Second
	}
	return FromFunction(name, func(ctx context.Context) error {
		listener, err := net.Listen("tcp", server.Addr)
		if err != nil {
			return err
		}
		server.BaseContext = func(net.Listener) context.Context { return ctx }

		served := make(chan error, 1)
		go func() { served <- server.Serve(listener) }()

		select {
		case err := <-served:
			return err
		case <-ctx.Done():
		}

		shutdownContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
}
