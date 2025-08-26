FROM mcr.microsoft.com/devcontainers/go:1-1.24-bookworm

# Install protobuf
RUN sudo apt-get update && sudo apt-get install -y protobuf-compiler

# Install protoc-gen-go
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

# Add Go bin to PATH
ENV PATH="/go/bin:${PATH}"
