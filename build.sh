#!/bin/sh
set -eu
mkdir -p .build
export GOOS=linux GOARCH=arm64 CGO_ENABLED=0
for app in meter center; do
 go build -trimpath -ldflags="-s -w" -o .build/$app ./cmd/$app
done
