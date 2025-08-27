.PHONY: tools.install
tools.install:
# 安装依赖
# @$(MAKE) git.hooks
	@go mod download
	@go install github.com/google/wire/cmd/wire@$(WIRE_VERSION)
	@go install github.com/arnaud-deprez/gsemver@$(GSEMVER_VERSION)
	@go install github.com/llorllale/go-gitlint/cmd/go-gitlint@1.1.0
	@go install github.com/git-chglog/git-chglog/cmd/git-chglog@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(LINT_VERSION)
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	@go install github.com/srikrsna/protoc-gen-gotag@latest
	@go install github.com/gotomicro/ego/cmd/protoc-gen-go-errors@$(EGO_VERSION)
	@go install github.com/gotomicro/ego/cmd/protoc-gen-go-http@$(EGO_VERSION)
# go install github.com/gotomicro/ego/cmd/protoc-gen-go-test@$(EGO_VERSION)
	@go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	@go install github.com/bufbuild/buf/cmd/protoc-gen-buf-breaking@$(BUF_VERSION)
	@go install github.com/bufbuild/buf/cmd/protoc-gen-buf-lint@$(BUF_VERSION)
	@go install golang.org/x/lint/golint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install mvdan.cc/gofumpt@latest