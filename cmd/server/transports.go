package main

import (
	"net/http"

	"github.com/StefanSolves/request-or-stream/gen/feedpb"
	"github.com/StefanSolves/request-or-stream/internal/feed"
	"github.com/StefanSolves/request-or-stream/internal/httpapi"
)

// httpHandler wires the REST + SSE endpoints and the static web UI (served
// from the ./web directory relative to where you run the server).
func httpHandler(src *feed.Feed) http.Handler {
	return httpapi.Handler(src, "web")
}

// grpcFeed is the STREAM side over gRPC: one server-streaming RPC that pushes
// every new reading. Same source as REST and SSE.
type grpcFeed struct {
	feedpb.UnimplementedFeedServer
	src *feed.Feed
}

func (g *grpcFeed) Subscribe(_ *feedpb.SubscribeRequest, stream feedpb.Feed_SubscribeServer) error {
	ch, cancel := g.src.Subscribe()
	defer cancel()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case r, open := <-ch:
			if !open {
				return nil
			}
			if err := stream.Send(&feedpb.Reading{
				Seq:            r.Seq,
				Value:          r.Value,
				ProducedUnixMs: r.ProducedUnixMs,
			}); err != nil {
				return err
			}
		}
	}
}
