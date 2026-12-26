// Łączy okno z programem. Program woła pokaz(stan), a przyciski wołają akcja(nazwa).
// Nazwy akcji: start, instaluj, odinstaluj, folder, graj, admin, zapisz, strona, kawa.
const $ = id => document.getElementById(id);

const NAGLOWKI = {
  "": "Nie widzę gry na tym komputerze",
  brak: "Gra znaleziona, można instalować",
  aktualne: "Spolszczenie jest zainstalowane",
  starsze: "Masz starszą wersję spolszczenia",
  nowsze: "Masz już nowszą wersję spolszczenia",
  obce: "W grze jest już inna modyfikacja",
};

function pokaz(s) {
  $("wersja").textContent = s.wersja;
  $("naglowek").textContent = s.zajete ? "Chwila…" : NAGLOWKI[s.stan];
  $("folder").textContent = s.folder || "Wskaż folder, w którym jest plik ThimbleweedPark.exe.";
  $("folder").title = s.folder;
  $("zmien").textContent = s.folder ? "Zmień folder" : "Wskaż folder";
  let k = s.komunikat;
  if (!k && s.stan === "obce") k = "Obecny plik ThimbleweedPark.ggpack4 odłożę na bok i przywrócę go po usunięciu spolszczenia.";
  if (!k && s.stan === "nowsze") k = "Ten launcher jest starszy niż spolszczenie w grze, więc niczego nie zmieniam. Najnowszy launcher jest na stronie projektu na GitHubie.";
  if (!k && s.stan === "aktualne") k = "W grze wejdź w Options, potem Text and Speech, i jako język tekstu wybierz Polski. Zastępuje on niemiecki, więc na liście może też być jako German.";
  $("komunikat").textContent = k;
  $("komunikat").className = s.blad ? "blad" : "";
  const jest = s.stan === "aktualne" || s.stan === "nowsze";
  $("glowny").dataset.akcja = jest ? "graj" : "instaluj";
  $("glowny").textContent = jest ? "Uruchom grę" : s.stan === "starsze" ? "Zaktualizuj" : "Zainstaluj";
  $("usun").hidden = !(jest || s.stan === "starsze");
  $("admin").hidden = !s.admin;
  document.querySelectorAll("button").forEach(b => b.disabled = s.zajete);
  $("glowny").disabled = s.zajete || !s.stan;
}

document.querySelectorAll("button").forEach(b =>
  b.addEventListener("click", () => window.akcja(b.dataset.akcja)));

// Podgląd wyglądu w zwykłej przeglądarce: index.html?podglad=brak (albo aktualne, starsze, nowsze, obce, nic, blad)
if (!window.akcja) {
  const p = new URLSearchParams(location.search).get("podglad") || "brak";
  window.akcja = a => console.log("akcja:", a);
  pokaz({
    wersja: "1.1.1", stan: p === "nic" ? "" : p === "blad" ? "brak" : p,
    folder: p === "nic" ? "" : "C:\\Program Files (x86)\\Steam\\steamapps\\common\\Thimbleweed Park",
    komunikat: p === "blad" ? "Windows nie pozwala zapisać w folderze gry. Zamknij grę, a jeśli to nie pomoże, uruchom instalator jako administrator."
      : p === "aktualne" ? "Gotowe! W grze wejdź w Options, potem Text and Speech, i jako język tekstu wybierz Polski. Zastępuje on niemiecki, więc na liście może też być jako German." : "",
    blad: p === "blad", admin: p === "blad", zajete: false,
  });
} else window.akcja("start");
