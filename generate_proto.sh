#!/bin/bash
# Generate gRPC Go code from proto files

set -e

PROTO_DIR="proto"
OUT_DIR="."

echo "Generating proto files..."

# Install protoc plugins if not already installed
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate Go code from proto files
protoc \
  --go_out="$OUT_DIR" \
  --go-grpc_out="$OUT_DIR" \
  --go_opt=paths=source_relative \
  --go-grpc_opt=paths=source_relative \
  "$PROTO_DIR/kernel/kernel.proto" \
  "$PROTO_DIR/health/health.proto"

echo "Proto files generated successfully"
echo "Generated files:"
find "$OUT_DIR" -name "*.pb.go" -type f
