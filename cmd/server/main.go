// Command server runs one shared feed and exposes it three ways at once:
//   - REST + SSE over net/http on :8080  (open http://localhost:8080)
//   - gRPC server stream on :9090        (run the grpcclient to watch it)
package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/StefanSolves/request-or-stream/gen/feedpb"
	"github.com/StefanSolves/request-or-stream/internal/feed"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// One source of truth, shared by all three transports.
	src := feed.New(500 * time.Millisecond)
	go src.Run(ctx)

	// HTTP: REST poll + SSE push + the web UI.
	httpSrv := &http.Server{
		Addr:    ":8080",
		Handler: httpHandler(src),
	}
	go func() {
		log.Println("REST + SSE on http://localhost:8080")
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	// gRPC: server stream.
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	grpcSrv := grpc.NewServer()
	feedpb.RegisterFeedServer(grpcSrv, &grpcFeed{src: src})
	go func() {
		log.Println("gRPC stream on :9090 (run: go run ./cmd/grpcclient)")
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("grpc: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	grpcSrv.GracefulStop()
}
