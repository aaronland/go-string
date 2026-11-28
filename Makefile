GOMOD=$(shell test -f "go.work" && echo "readonly" || echo "vendor")
LDFLAGS=-s -w

vuln:
	govulncheck -show verbose ./...

tools: 	
	go build -mod $(GOMOS) -ldflags "$(LDFLAGS)"-o bin/randomstr cmd/randomstr/main.go
