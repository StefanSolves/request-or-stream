.PHONY: tools generate tidy run client

# One-time: install the protoc Go plugins.
tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate the gRPC code from proto/feed.proto into gen/feedpb/.
# Requires protoc on your PATH (brew install protobuf) plus `make tools`.
generate:
	protoc \
		--go_out=. --go_opt=module=github.com/StefanSolves/request-or-stream \
		--go-grpc_out=. --go-grpc_opt=module=github.com/StefanSolves/request-or-stream \
		proto/feed.proto

tidy:
	go mod tidy

# Run the server (REST + SSE on :8080, gRPC on :9090).
run:
	go run ./cmd/server

# Run the gRPC client (in a second terminal).
client:
	go run ./cmd/grpcclient
