# Thimbleweed Park po polsku

<p align="center">
  <a href="https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park.exe"><img src="obrazki/pobierz-launcher.png" width="400" alt="Pobierz launcher (.exe)"></a>
  <a href="https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park-reczne.zip"><img src="obrazki/pobierz-zip.png" width="400" alt="Pobierz ZIP do ręcznego wgrania"></a>
</p>

Nieoficjalne, fanowskie spolszczenie Thimbleweed Park na Windows. Przetłumaczone są dialogi, przedmioty, menu, notatki, dzienniki i nagrania z poczty głosowej. Głosy zostają angielskie.

![Launcher](podglad.png)

## Instalacja

**Launcher:** [pobierz launcher](https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park.exe), uruchom go i kliknij „Zainstaluj”. Launcher sam szuka gry ze Steama, GOG i Epic, a folder można też wskazać ręcznie. Program nie ma płatnego podpisu cyfrowego, więc Windows może ostrzec przed nieznanym wydawcą. Wtedy wybierz „Więcej informacji”, a potem „Uruchom mimo to”.

**Aktualizacja:** od wersji 1.2 launcher przy starcie sprawdza na GitHubie, czy jest nowsze spolszczenie. Jeśli jest, kliknij „Zaktualizuj”, a launcher pobierze je i wgra do gry. Bez internetu wgrywa wersję, którą ma w sobie. Launchery 1.0, 1.1 i 1.1.1 tego nie potrafią, więc zamiast nich pobierz raz nowy. Launchera 1.0 już nie używaj: jego przycisk „Zaktualizuj” cofa spolszczenie do wersji 1.0.

**Ręcznie:** [pobierz ZIP](https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park-reczne.zip), rozpakuj go i skopiuj `ThimbleweedPark.ggpack4` do folderu `Resources` w grze. Te same pliki zapisze też launcher: „Zapisz pliki do ręcznego wgrania”.

Potem w grze wejdź w Options → Text and Speech i jako język tekstu wybierz **Polski**. Spolszczenie zajmuje miejsce języka niemieckiego, więc jeśli menu gry jest jeszcze po angielsku, ta pozycja może nazywać się „German”. To ta sama opcja: po jej wybraniu gra będzie po polsku. Niemieckiego nie da się wybrać, dopóki spolszczenie jest zainstalowane.

## Usuwanie

Kliknij „Usuń spolszczenie” w launcherze albo skasuj `Resources\ThimbleweedPark.ggpack4`. Oryginalne pliki gry nie są zmieniane.

## Co warto wiedzieć

- Spolszczenie było uruchamiane na wersji ze Steama. GOG i Epic nie były sprawdzane.
- Całej gry po polsku nikt jeszcze nie przeszedł, więc mogą się trafić literówki i złe formy. Zgłoś je w zakładce Issues, najlepiej ze zrzutem ekranu.
- Po angielsku zostały obrazkowe ekrany pomocy, szyldy w tle, reklama MMucasFlem, ulotka pizzerii i książki wspierających w bibliotece.
- Tłumaczenie powstało z pomocą AI (Claude).

## Zmiana wyglądu launchera

Wygląd jest w folderze `wyglad/`: `styl.css` (kolory i układ), `logo.png` i `miasteczko.png` (obrazki), `index.html` (teksty). Podgląd bez budowania: otwórz `wyglad/index.html?podglad=brak` w przeglądarce, zamiast `brak` może być `aktualne`, `starsze`, `nowsze`, `obce`, `nic`, `blad`, `nowa`, `pobieranie` lub `bezsieci`. Ikona to `winres/ikona.png`.

Budowanie: skopiuj łatkę do `dane/` i uruchom `./buduj.sh`. Wydanie to podmiana wszystkich plików w `pobierz/` na te z `wydanie/`, w jednym commicie. Launchery u graczy zobaczą je dzięki `pobierz/wersja.json`.

## Autor

Spolszczenie udostępnia [Niszownik](https://niszownik.pl/). Jest darmowe. Kawę można postawić na [buycoffee.to/niszownik](https://buycoffee.to/niszownik): to dobrowolne podziękowanie za czas, a nie opłata za pliki ani prawa do gry.

---

Projekt fanowski, niezwiązany z Terrible Toybox. Potrzebna jest własna kopia gry. Thimbleweed Park™ i materiały z gry należą do Terrible Toybox. Czcionki Bungee i JetBrains Mono są na licencji SIL Open Font License.
