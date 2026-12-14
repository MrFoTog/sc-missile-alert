APP := sc-missile-alert
NATIVE := dist/$(APP)-native$(shell go env GOEXE)
WINDOWS := dist/$(APP)-windows-amd64.exe
LINUX := dist/$(APP)-linux-amd64
RELEASE_FLAGS := -trimpath -ldflags="-s -w"

.PHONY: build windows linux release test vet check demo clean

build: | dist
	go build -o $(NATIVE) .

release: windows linux

windows: | dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(RELEASE_FLAGS) -o $(WINDOWS) .

linux: | dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(RELEASE_FLAGS) -o $(LINUX) .

dist:
	mkdir -p dist

check: test vet

test:
	go test -race ./...

vet:
	go vet ./...

demo:
	go run . -demo

clean:
	$(RM) $(NATIVE) $(WINDOWS) $(LINUX)
