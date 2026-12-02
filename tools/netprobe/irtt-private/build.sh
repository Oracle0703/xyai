#!/bin/sh
set -eu
cd "$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o irtt-private-linux-amd64 .
sha256sum irtt-private-linux-amd64
