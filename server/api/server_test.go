package api

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServe_FinishesInFlightRequestOnShutdown(t *testing.T) {
	received := make(chan struct{})
	release := make(chan struct{})
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(received)
			<-release
			if r.Context().Err() != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	shuttingDown := make(chan struct{})
	srv.RegisterOnShutdown(func() { close(shuttingDown) })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to open a socket: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		serve(ctx, srv, ln)
		close(stopped)
	}()

	status := make(chan int, 1)
	go func() {
		defer close(status)
		res, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			t.Errorf("the in-flight request failed: %v", err)
			return
		}
		_ = res.Body.Close()
		status <- res.StatusCode
	}()

	<-received
	cancel()
	<-shuttingDown
	select {
	case <-stopped:
		t.Error("serve must wait for the in-flight request, but returned before it finished")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	if got := <-status; got != http.StatusOK {
		t.Errorf("got status %d for the in-flight request, want %d", got, http.StatusOK)
	}
	<-stopped
}
