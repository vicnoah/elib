# 检查go代码
.PHONY: go.lint
go.lint:
	@$(MAKE) go.check

# go genreate
.PHONY: go.gen
go.gen:
	@go generate ./...

# go run
.PHONY: go.run
go.run:
	@go run -race ./cmd/main --config=./configs/main/config.toml

# go build
.PHONY: go.build
go.build:
	@go build -o $(PROJECT) ./cmd/main
# go build -o $(PROJECT) \
# -ldflags -extldflags -static \
# -X github.com/gotomicro/ego/core/eapp.appName=$(APPNAME) \
# -X github.com/gotomicro/ego/core/eapp.buildVersion=$(BUILD_VERSION) \
# -X github.com/gotomicro/ego/core/eapp.buildAppVersion=$(BUILD_VERSION) \
# -X github.com/gotomicro/ego/core/eapp.buildStatus=Modified \
# -X github.com/gotomicro/ego/core/eapp.buildTag=$(BUILD_TAG) \
# -X github.com/gotomicro/ego/core/eapp.buildUser=$(BUILD_USER) \
# -X github.com/gotomicro/ego/core/eapp.buildHost=$(BUILD_HOST) \
# -X github.com/gotomicro/ego/core/eapp.buildTime=$(BUILD_TIME) \
# cmd/main/main.go

# go build
.PHONY: go.build.alpine
go.build.alpine:
	@CGO_ENABLED=0 go build -tags netgo -o $(PROJECT) ./cmd/main
# go build -o $(PROJECT) \
# -ldflags -extldflags -static \
# -X github.com/gotomicro/ego/core/eapp.appName=$(APPNAME) \
# -X github.com/gotomicro/ego/core/eapp.buildVersion=$(BUILD_VERSION) \
# -X github.com/gotomicro/ego/core/eapp.buildAppVersion=$(BUILD_VERSION) \
# -X github.com/gotomicro/ego/core/eapp.buildStatus=Modified \
# -X github.com/gotomicro/ego/core/eapp.buildTag=$(BUILD_TAG) \
# -X github.com/gotomicro/ego/core/eapp.buildUser=$(BUILD_USER) \
# -X github.com/gotomicro/ego/core/eapp.buildHost=$(BUILD_HOST) \
# -X github.com/gotomicro/ego/core/eapp.buildTime=$(BUILD_TIME) \
# cmd/main/main.go

# go test
.PHONY: go.test
go.test:
	@go test -race ./...

# go mod tidy
.PHONY: go.mod-tidy
go.mod-tidy:
	@go mod tidy

# go check 代码检查
.PHONY: go.check
go.check:
	@golangci-lint run ./...