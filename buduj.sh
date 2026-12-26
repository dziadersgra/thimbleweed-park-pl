#!/bin/bash
# Buduje launcher i paczkę ręczną do wydanie/. Potrzebny Go i zip, działa na Linuksie, Macu i w Git Bash.
# Najpierw skopiuj łatkę do dane/ThimbleweedPark.ggpack4.
# Nazwy plików są celowo bez numeru wersji: przyciski w README pobierają je z folderu pobierz/, więc nowe wydanie wystarczy tam podmienić.
# wersja.json czytają launchery u graczy: po podmianie plików w pobierz/ same zaproponują aktualizację.
set -e
MIN_LAUNCHER=1.2 # podbij tylko wtedy, gdy gracze powinni pobrać nowy launcher
cd "$(dirname "$0")"
rm -rf wydanie; mkdir -p wydanie/r/Resources
go test ./...
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
# Bez -s -w: Defender częściej fałszywie alarmuje na programy Go z usuniętymi symbolami.
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags "-H windowsgui" -o "wydanie/Spolszczenie-Thimbleweed-Park.exe" .
cp dane/ThimbleweedPark.ggpack4 wydanie/r/Resources/
sed 's/$/\r/' CZYTAJ.txt > wydanie/r/CZYTAJ.txt
(cd wydanie/r; zip -qr "../Spolszczenie-Thimbleweed-Park-reczne.zip" .); rm -r wydanie/r
W=$(sed -n 's/^\twersja  *= "\(.*\)"$/\1/p' latka.go)
S=$(sed -n 's/^\t\("[0-9a-f]\{64\}"\): true.*/\1/p' latka.go | paste -sd, -)
L=$(sha256sum dane/ThimbleweedPark.ggpack4 | cut -d' ' -f1)
printf '{"wersja":"%s","sha256":"%s","starsze":[%s],"launcher":"%s"}\n' "$W" "$L" "$S" "$MIN_LAUNCHER" > wydanie/wersja.json
(cd wydanie; sha256sum *.exe *.zip | tee SHA256.txt)
