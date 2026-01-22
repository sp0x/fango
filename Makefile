build:
	go build -o fango 

# If running with sudo set GOBIN to /usr/local/bin
# Otherwise set it to $GOBIN

DIST_DIR := $(if $(shell [ "$(shell id -u)" -eq 0 ] && echo yes),/usr/local/bin,$(GOBIN))

install:
	GOBIN=${DIST_DIR} go install
