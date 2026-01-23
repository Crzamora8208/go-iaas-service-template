PROTO_DIR=proto
GEN_DIR=gen
DOCS_DIR=docs

.PHONY: proto tidy run docs

proto:
	buf generate

# Generate HTML documentation for protobuf APIs using protoc-gen-doc
# Requires: protoc and protoc-gen-doc installed in PATH
# Install plugin: go install github.com/pseudomuto/protoc-gen-doc/cmd/protoc-gen-doc@latest
# Output: docs/index.html
docs:
	mkdir -p $(DOCS_DIR)
	protoc -I $(PROTO_DIR) \
		--doc_out=$(DOCS_DIR) \
		--doc_opt=html,index.html \
		$(PROTO_DIR)/messaging/v1/*.proto

tidy:
	go mod tidy

run:
	GO111MODULE=on go run ./cmd/server
