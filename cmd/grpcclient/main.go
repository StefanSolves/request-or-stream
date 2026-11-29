// Command grpcclient subscribes to the gRPC server stream and prints each
// reading as it arrives, with the one-way latency (now - produced). Run the
// server first, then run this in a second terminal to watch the stream push.
package main

import (
	"context"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/StefanSolves/request-or-stream/gen/feedpb"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := feedpb.NewFeedClient(conn)

	stream, err := client.Subscribe(context.Background(), &feedpb.SubscribeRequest{})
	if err != nil {
		log.Fatalf("subscribe: %v", err)
	}

	log.Println("gRPC stream: waiting for readings (Ctrl+C to stop)...")
	for {
		r, err := stream.Recv()
		if err == io.EOF {
			return
		}
		if err != nil {
			log.Fatalf("recv: %v", err)
		}
		latency := time.Now().UnixMilli() - r.GetProducedUnixMs()
		log.Printf("seq=%-4d value=%8.3f  pushed in %dms", r.GetSeq(), r.GetValue(), latency)
	}
}
