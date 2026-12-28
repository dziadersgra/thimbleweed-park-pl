# Thimbleweed Park po polsku

<p align="center">
  <a href="https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park.exe"><img src="obrazki/pobierz-launcher.png" width="400" alt="Pobierz launcher (.exe)"></a>
  <a href="https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park-reczne.zip"><img src="obrazki/pobierz-zip.png" width="400" alt="Pobierz ZIP do ręcznego wgrania"></a>
</p>

Nieoficjalne, fanowskie spolszczenie Thimbleweed Park na Windows. Przetłumaczone są dialogi, przedmioty, menu, notatki, dzienniki i nagrania z poczty głosowej. Głosy zostają angielskie.

![Launcher](podglad.png)

## Instalacja

**Launcher:** [pobierz launcher](https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park.exe), uruchom go i kliknij „Zainstaluj”. Sam szuka gry ze Steama, GOG i Epic, a folder można też wskazać ręcznie. Spolszczenie pobiera z tej strony, więc potrzebny jest internet. Program nie ma płatnego podpisu cyfrowego, więc Windows może ostrzec przed nieznanym wydawcą. Wtedy wybierz „Więcej informacji”, a potem „Uruchom mimo to”.

**Aktualizacje:** launcher przy każdym uruchomieniu sprawdza, czy jest nowsze spolszczenie, i pobiera je po kliknięciu „Zaktualizuj”. Jeśli masz launcher 1.0, pobierz nowy i skasuj stary: jego przycisk „Zaktualizuj” cofa spolszczenie do wersji 1.0.

**Ręcznie, bez launchera:**

1. [Pobierz ZIP](https://github.com/dziadersgra/thimbleweed-park-pl/raw/main/pobierz/Spolszczenie-Thimbleweed-Park-reczne.zip) i rozpakuj go: prawy przycisk myszy → „Wyodrębnij wszystkie”.
2. Zamknij grę i otwórz jej folder. Na Steamie: prawy przycisk na grze → Zarządzaj → Przeglądaj pliki lokalne.
3. Skopiuj `ThimbleweedPark.ggpack4` z folderu `Resources` w paczce do folderu `Resources` w grze, tam, gdzie leży `ThimbleweedPark.ggpack1`.

Aktualizacja ręczna to pobranie nowego ZIP-a i podmiana tego samego pliku. W ZIP-ie nie ma żadnego programu. Jeśli antywirus zablokuje launcher, nie wyłączaj ochrony, tylko użyj ZIP-a i zgłoś to w zakładce Issues.

Potem w grze wejdź w Options → Text and Speech i jako język tekstu wybierz **Polski**. Spolszczenie zajmuje miejsce języka niemieckiego, więc jeśli menu gry jest jeszcze po angielsku, ta pozycja może nazywać się „German”. To ta sama opcja: po jej wybraniu gra będzie po polsku. Niemieckiego nie da się wybrać, dopóki spolszczenie jest zainstalowane.

## Usuwanie

Kliknij „Usuń spolszczenie” w launcherze albo skasuj `Resources\ThimbleweedPark.ggpack4` w folderze gry. Oryginalne pliki gry nie są zmieniane.

## Co warto wiedzieć

- Spolszczenie było uruchamiane na wersji ze Steama. GOG i Epic nie były sprawdzane.
- Całej gry po polsku nikt jeszcze nie przeszedł, więc mogą się trafić literówki i złe formy. Zgłoś je w zakładce Issues, najlepiej ze zrzutem ekranu.
- Po angielsku zostały obrazkowe ekrany pomocy, szyldy w tle, reklama MMucasFlem, ulotka pizzerii i książki wspierających w bibliotece.
- Tłumaczenie powstało z pomocą AI (Claude).

## Dla ciekawych: kod i nowe wersje

Launcher nie ma w sobie spolszczenia. Czyta `pobierz/wersja.json` i pobiera ZIP z folderu `pobierz/`. Nowa wersja tłumaczenia to `./paczka.sh <wersja> <plik ggpack4>`, launcher zostaje bez zmian.

Wygląd jest w folderze `wyglad/`, a nazwa gry, adresy i pliki w `wyglad/gra.json`. Podgląd okna: uruchom w tym folderze `python3 -m http.server` i otwórz adres z `?podglad=nowa`. Launcher buduje `./buduj.sh`.

## Autor

Spolszczenie udostępnia [Niszownik](https://niszownik.pl/). Jest darmowe. Kawę można postawić na [buycoffee.to/niszownik](https://buycoffee.to/niszownik): to dobrowolne podziękowanie za czas, a nie opłata za pliki ani prawa do gry.

---

Projekt fanowski, niezwiązany z Terrible Toybox. Potrzebna jest własna kopia gry. Thimbleweed Park™ i materiały z gry należą do Terrible Toybox. Czcionki Bungee i JetBrains Mono są na licencji SIL Open Font License.
