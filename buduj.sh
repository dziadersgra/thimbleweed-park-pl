#!/bin/bash
# Buduje launcher do wydanie/. Potrzebny Go, działa na Linuksie, Macu i w Git Bash.
# Nie używamy -s -w ani pakerów: program ma być czytelny dla antywirusów.
set -e
cd "$(dirname "$0")"
PLIK=${1:-Spolszczenie-Thimbleweed-Park.exe}
rm -rf wydanie; mkdir -p wydanie
go test ./...
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags "-H windowsgui" -o "wydanie/$PLIK" .
(cd wydanie; sha256sum *.exe | tee SHA256.txt)
