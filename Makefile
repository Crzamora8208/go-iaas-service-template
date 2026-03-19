.PHONY: proto run docs tidy clean

PROTO_DIR := proto
GEN_DIR := gen

# Build the protobuf definitions
proto:
	buf generate
	go mod tidy

# Run the service locally
run:
	GO111MODULE=on go run cmd/template/main.go

# Generate HTML documentation from the protobuf files
docs:
	mkdir -p docs
	protoc -I $(PROTO_DIR) \
		--doc_out=docs \
		--doc_opt=html,index.html \
		$(PROTO_DIR)/template/v1/*.proto

# Tidy up the go modules
tidy:
	go mod tidy
	go mod vendor

# Clean up generated files
clean:
	rm -rf $(GEN_DIR)/*
	rm -rf docs/*
