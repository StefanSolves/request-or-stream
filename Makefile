.PHONY: tools generate tidy run client

# One-time: install the protoc Go plugins.
# Versions pinned so `make tools` doesn't pull a newer Go toolchain:
# protoc-gen-go-grpc v1.6+ requires Go 1.25, v1.5.1 works on Go 1.23.
tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.1
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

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
