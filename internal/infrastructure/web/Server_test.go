package web

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServeWaitsForRequestsAndWait(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	started, release := make(chan struct{}), make(chan struct{})
	waitCalled := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { close(started); <-release }), func(context.Context) error { close(waitCalled); return nil })
	}()
	response := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = resp.Body.Close()
		}
		response <- err
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		t.Fatalf("Serve returned while a request was still running: %v", err)
	case <-waitCalled:
		t.Fatal("wait was called before the request finished")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-waitCalled:
	case <-time.After(time.Second):
		t.Fatal("wait not called")
	}
	require.NoError(t, <-response)
	assert.NoError(t, <-done)
}

func TestServePassesBoundedDeadlineToWait(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := make(chan time.Duration, 1)
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, listener, http.NotFoundHandler(), func(waitCtx context.Context) error {
			deadline, ok := waitCtx.Deadline()
			assert.True(t, ok)
			called <- time.Until(deadline)
			return nil
		})
	}()
	select {
	case remaining := <-called:
		assert.Greater(t, remaining, time.Duration(0))
		assert.LessOrEqual(t, remaining, 25*time.Second)
	case <-time.After(time.Second):
		t.Fatal("wait was not called")
	}
	assert.NoError(t, <-done)
}

func TestServeWaitErrorAndListenError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	want := errors.New("wait failed")
	assert.ErrorIs(t, Serve(ctx, listener, http.NotFoundHandler(), func(context.Context) error { return want }), want)
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	_ = closed.Close()
	assert.Error(t, Serve(context.Background(), closed, http.NotFoundHandler(), func(context.Context) error { return nil }))
}
