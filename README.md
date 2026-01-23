# Go gRPC Template

This repository provides a template for building gRPC services in Go. It includes a basic directory structure for a gRPC server.

Wherever you see <rename_to_servicename> you replace that with the actual name of your gRPC API.

Business logic goes in the `internal/server/` directory.
Config goes in `internal/config/`
Models go in `internal/models/`
OBS is the standard for Observability, including logging, metrics, and tracing. It's based on zerolog and used throughout 
all the API's codebase in my environment.

The protobuf file goes in the `proto/<rename_to_servicename>/v1` directory

The .dockerignore and .gitignore files are used for Docker and Git configuration, respectively.

Update buf.gen.yaml to your module name and package name.
The same goes for the buf.yaml file.

All the commands you need are in the Makefile for ease of use and streamlining.

1. Create your protobuf definitions
2. run `make proto` to generate the Go code from your protobuf definitions, it'll be saved in the `gen/<serviceName>/v1` directory
3. run `make build` to build the binary
4. run `make run` to run the binary
5. run `make docs` to generate gRPC documentation in HTML format