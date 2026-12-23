package daemon

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestHTTPServerServesAndDrainsInFlightRequests(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	isRequestStarted := make(chan struct{})
	server := &http.Server{Addr: address, Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		close(isRequestStarted)
		time.Sleep(50 * time.Millisecond)
		_, _ = io.WriteString(writer, "done")
	})}

	supervisor := NewSupervisor(silentLogger, 2*time.Second)
	supervisor.Add(HTTPServer("http", server, time.Second))
	ctx, cancel := context.WithCancel(context.Background())
	supervisorStopped := make(chan error, 1)
	go func() { supervisorStopped <- supervisor.Run(ctx) }()

	responseBody := make(chan string, 1)
	go func() {
		for attempt := 0; attempt < 100; attempt++ {
			response, err := http.Get("http://" + address)
			if err == nil {
				content, _ := io.ReadAll(response.Body)
				_ = response.Body.Close()
				responseBody <- string(content)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		responseBody <- "unreachable"
	}()

	<-isRequestStarted
	cancel()

	if body := <-responseBody; body != "done" {
		t.Fatalf("in-flight request got %q, want it drained to completion", body)
	}
	if err := <-supervisorStopped; err != nil {
		t.Fatalf("supervisor: %v", err)
	}
}
