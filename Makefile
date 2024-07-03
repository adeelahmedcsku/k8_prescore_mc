BIN_DIR=/bin
folder:
	  @mkdir -p 'BIN_DIR' 
# If tag not explicitly set in users default to the git sha.
TAG ?= ${shell (git describe --tags --abbrev=14 | sed "s/-g\([0-9a-f]\{14\}\)$/+\1/") 2>/dev/null || git rev-parse --verify --short HEAD}

all: local

init:
	 mkdir -p ${BIN_DIR}

local: init
	go build -o=${BIN_DIR}/custom-prescore-plugin main.go

build-linux: init
#	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o=${BIN_DIR}/custom-prescore-plugin main.go
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags '-X k8s.io/component-base/version.gitVersion=$(VERSION) -w' -o ${BIN_DIR}/custom-prescore-plugin main.go
image: build-linux
	docker build --no-cache . -t custom-prescore-plugin:latest

clean:
#	# rm -rf _output/
	rm -f *.log