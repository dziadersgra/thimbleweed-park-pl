#!/bin/bash
# Nowa wersja spolszczenia: ./paczka.sh <wersja> <plik ggpack4> ["jedno zdanie o nowościach"]
# Podmienia ZIP i wersja.json w pobierz/. Launcher zostaje bez zmian. Oba pliki wyślij w jednym commicie.
set -e
cd "$(dirname "$0")"
python3 - "$@" <<'P'
import hashlib, json, re, sys, zipfile
wersja, latka = sys.argv[1:3]
zmiany = sys.argv[3] if len(sys.argv) > 3 else ""
stara = json.load(open("pobierz/wersja.json"))
nr = lambda w: [int(x) for x in w.split(".")]
assert nr(wersja) > nr(stara["wersja"]), "numer musi być większy niż " + stara["wersja"]
dane = open(latka, "rb").read()
suma = hashlib.sha256(dane).hexdigest()
starsze = [s for s in dict.fromkeys(stara["starsze"] + [stara["sha256"]]) if s != suma]
txt = re.sub(r"spolszczenie, wersja [\d.]+", "spolszczenie, wersja " + wersja, open("CZYTAJ.txt", encoding="utf-8").read())
open("CZYTAJ.txt", "w", encoding="utf-8", newline="\n").write(txt)
with zipfile.ZipFile("pobierz/Spolszczenie-Thimbleweed-Park-reczne.zip", "w", zipfile.ZIP_DEFLATED) as z:
    z.writestr("CZYTAJ.txt", txt.replace("\n", "\r\n"))
    z.writestr("Resources/ThimbleweedPark.ggpack4", dane)
nowa = {"wersja": wersja, "sha256": suma, "starsze": starsze, "launcher": stara["launcher"]}
if zmiany:
    nowa["zmiany"] = zmiany
json.dump(nowa, open("pobierz/wersja.json", "w", encoding="utf-8"), ensure_ascii=False)
P
(cd pobierz; sha256sum *.exe *.zip | tee SHA256.txt)
