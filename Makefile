GOMOD=$(shell if test -f "go.work" || ! test -d "vendor"; then echo "readonly"; else echo "vendor"; fi)
LDFLAGS=-s -w

vuln:
	govulncheck -show verbose ./...

cli: 
	go build -mod $(GOMOD) -trimpath -ldflags "$(LDFLAGS)" -o bin/randomstr cmd/randomstr/main.go
