SHELL := /bin/bash
GOHOSTOS:=$(shell go env GOHOSTOS)
GOPATH:=$(shell go env GOPATH)

ifeq ($(GOHOSTOS), windows)
	#the `find.exe` is different from `find` in bash/shell.
	#to see https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/find.
	#changed to use git-bash.exe to run find cli or other cli friendly, caused of every developer has a Git.
	#Git_Bash= $(subst cmd\,bin\bash.exe,$(dir $(shell where git)))
	Git_Bash=$(subst \,/,$(subst cmd\,bin\bash.exe,$(dir $(shell where git))))
	INTERNAL_PROTO_FILES=$(shell $(Git_Bash) -c "find internal -name *.proto")
	API_PROTO_FILES=$(shell $(Git_Bash) -c "find api -name *.proto")
else
	INTERNAL_PROTO_FILES=$(shell find internal -name *.proto)
	API_PROTO_FILES=$(shell find api -name *.proto)
endif

.PHONY: init
# init env
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.0
	go install github.com/go-kratos/kratos/cmd/kratos/v2@v2.0.0-20251015020953-cdff24709025
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@v2.0.0-20251015020953-cdff24709025
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest

.PHONY: run
# run server
run:
	GOLANG_PROTOBUF_REGISTRATION_CONFLICT=warn go run ./cmd/action --conf=./configs/config.yaml

.PHONY: config
# generate internal proto
config:
	protoc --proto_path=./internal \
	       --proto_path=./third_party \
 	       --go_out=paths=source_relative:./internal \
	       $(INTERNAL_PROTO_FILES)

.PHONY: api
# generate api proto
api:
	protoc --proto_path=./api \
	       --proto_path=./third_party \
 	       --go_out=./api \
 	       --go-http_out=./api \
 	       --go-grpc_out=./api \
 	       --validate_out=lang=go:./api \
	       --openapi_out=fq_schema_naming=true,default_response=false:. \
	       $(API_PROTO_FILES)

.PHONY: clean
# clean **pb.go file
clean:
	rm -f ./api/*/*.pb.go && \
	rm -f ./api/*/*.validate.go


.PHONY: build
# build
build:
	mkdir -p bin/ && go build -ldflags "-s -w" -o ./bin/ ./...

.PHONY: instgo-build
# instgo-build
instgo-build:
	mkdir -p bin/ && instgo go build -ldflags "-s -w -X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: generate
# generate
generate:
	GOWORK=off go generate ./...
	go mod tidy

.PHONY: all
# generate all
all:
	make api;
	make config;
	make generate;

.PHONY: check
# golang code static check
check:
	golangci-lint run -c .golangci.yml

.PHONY: check-hook
# test
check-hook:
	printf '#!/bin/sh\nmake check\n' > .git/hooks/pre-commit && chmod +x .git/hooks/pre-commit

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
