package web

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Render は SIGTERM の 30 秒後に強制終了する。全体の停止期限を 25 秒にする。
const shutdownTimeout = 25 * time.Second

// Serve runs the HTTP server until it exits or ctx is canceled, then waits up to 25 seconds
// for active requests and the supplied post-response work to finish.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler, wait func(context.Context) error) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// GET / は 5 秒までの API 呼び出しを 2 回する。
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	deadline, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutdownErr := server.Shutdown(deadline)
	waitErr := wait(deadline)
	return errors.Join(shutdownErr, waitErr)
}
