.PHONY: fmt.main
fmt.main:
	@$(MAKE) fmt.go fmt.gofumpt

.PHONY: fmt.go
fmt.go:
	@go fmt ./...

.PHONY: fmt.gofumpt
fmt.gofumpt:
	@gofumpt -l -w .