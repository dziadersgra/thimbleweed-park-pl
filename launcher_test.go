package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nowaGra(t *testing.T) (dir, res string) {
	dir = filepath.Join(t.TempDir(), "Gra ze spacją i ą")
	res = filepath.Join(dir, gra.Podfolder)
	os.MkdirAll(res, 0o755)
	os.WriteFile(filepath.Join(res, gra.PlikGry), []byte("gra"), 0o644)
	return
}

func maStan(t *testing.T, dir string, cel wydanie, chce string) {
	t.Helper()
	if s, err := sprawdz(dir, cel); err != nil || s != chce {
		t.Fatalf("stan %q (%v), miał być %q", s, err, chce)
	}
}

func pliki(res string) int { e, _ := os.ReadDir(res); return len(e) }

func tresc(t *testing.T, res, chce string) {
	t.Helper()
	if b, _ := os.ReadFile(filepath.Join(res, gra.PlikLatki)); string(b) != chce {
		t.Fatal("w grze jest inna łatka niż powinna")
	}
}

func nowe(wersja, tresc string) wydanie { return wydanie{Wersja: wersja, Sha256: suma([]byte(tresc))} }

// serwer udaje folder pobierz/ na GitHubie. Pusta paczka oznacza awarię pobierania.
func serwer(t *testing.T, w wydanie, wPaczce string) wydanie {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range map[string]string{gra.Podfolder + "/" + gra.PlikLatki: wPaczce, "CZYTAJ.txt": "instrukcja " + w.Wersja} {
		f, _ := z.Create(n)
		f.Write([]byte(s))
	}
	z.Close()
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/"+plikWersji:
			json.NewEncoder(o).Encode(w)
		case r.URL.Path == "/"+gra.Paczka && wPaczce != "":
			o.Write(b.Bytes())
		default:
			http.Error(o, "awaria", 500)
		}
	}))
	stary := adresPobierania
	adresPobierania = s.URL + "/"
	t.Cleanup(func() { s.Close(); adresPobierania = stary })
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	return cel
}

func TestPelnyCykl(t *testing.T) {
	dir, res := nowaGra(t)
	cel := serwer(t, nowe("1.3", "a"), "a")
	maStan(t, dir, cel, stanBrak)
	ostatni := 0
	if err := wgraj(dir, cel, func(p int) { ostatni = p }); err != nil || ostatni != 100 {
		t.Fatal(err, ostatni)
	}
	maStan(t, dir, cel, stanAktualne)
	maStan(t, res, cel, stanAktualne) // wskazany od razu podfolder

	nowszy := serwer(t, nowe("1.10", "b"), "b")
	maStan(t, dir, nowszy, stanStarsze)
	if err := wgraj(dir, nowszy, nil); err != nil {
		t.Fatal(err)
	}
	tresc(t, res, "b")

	// GitHub może przez chwilę podawać poprzedni opis: nie wolno cofnąć gry.
	maStan(t, dir, cel, stanNowsze)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errNowsza) {
		t.Fatal("cofnęło", err)
	}
	tresc(t, res, "b")

	if err := odinstaluj(dir, nowszy); err != nil || pliki(res) != 1 {
		t.Fatal("zostały śmieci", err)
	}
	if !errors.Is(odinstaluj(dir, nowszy), errBrak) {
		t.Fatal("brak błędu")
	}
}

func TestBezInternetu(t *testing.T) {
	dir, res := nowaGra(t)
	if err := wgraj(dir, serwer(t, nowe("1.3", "a"), "a"), nil); err != nil {
		t.Fatal(err)
	}
	adresPobierania = "http://127.0.0.1:1/"
	cel, err := najnowsze()
	if !errors.Is(err, errPobieranie) || cel.znane() {
		t.Fatal(cel, err)
	}
	maStan(t, dir, cel, stanAktualne) // można grać
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	tresc(t, res, "a")
	if err := odinstaluj(dir, cel); err != nil || pliki(res) != 1 {
		t.Fatal(err)
	}
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) || pliki(res) != 1 {
		t.Fatal("coś zapisało", err)
	}
}

func TestNieudanePobieranieNiczegoNieZmienia(t *testing.T) {
	for nazwa, c := range map[string]struct {
		paczka string
		blad   error
	}{"awaria": {"", errPobieranie}, "zła suma": {"inna", errSuma}} {
		t.Run(nazwa, func(t *testing.T) {
			dir, res := nowaGra(t)
			if err := wgraj(dir, serwer(t, nowe("1.3", "a"), "a"), nil); err != nil {
				t.Fatal(err)
			}
			if err := wgraj(dir, serwer(t, nowe("1.4", "b"), c.paczka), nil); !errors.Is(err, c.blad) {
				t.Fatal(err)
			}
			tresc(t, res, "a")
			if pliki(res) != 3 {
				t.Fatal("zostały śmieci")
			}
		})
	}
}

func TestLatkaWgranaRecznie(t *testing.T) {
	dir, res := nowaGra(t)
	cel := nowe("1.4", "b")
	cel.Starsze = []string{suma([]byte("a"))}
	cel = serwer(t, cel, "b")
	os.WriteFile(filepath.Join(res, gra.PlikLatki), []byte("a"), 0o644) // bez znacznika
	maStan(t, dir, cel, stanStarsze)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	if pliki(res) != 3 { // starej łatki nie odkłada jak cudzej
		t.Fatal(pliki(res))
	}
	os.Remove(filepath.Join(res, gra.Znacznik))
	maStan(t, dir, cel, stanAktualne)
}

func TestObcaModyfikacjaWraca(t *testing.T) {
	dir, res := nowaGra(t)
	cel := filepath.Join(res, gra.PlikLatki)
	os.WriteFile(cel, []byte("koreański"), 0o644)
	w := serwer(t, nowe("1.3", "a"), "a")
	maStan(t, dir, w, stanObce)
	if !errors.Is(odinstaluj(dir, w), errObcy) {
		t.Fatal("usunęło cudzy plik")
	}
	for i := 0; i < 2; i++ { // druga instalacja nie gubi kopii
		if err := wgraj(dir, w, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := odinstaluj(dir, w); err != nil {
		t.Fatal(err)
	}
	tresc(t, res, "koreański")
	if pliki(res) != 2 {
		t.Fatal("zostały śmieci")
	}
}

func TestZlyFolder(t *testing.T) {
	d := t.TempDir()
	w := serwer(t, nowe("1.3", "a"), "a")
	if !errors.Is(wgraj(d, w, nil), errBrakGry) || pliki(d) != 0 || !errors.Is(wgraj("", w, nil), errBrakGry) {
		t.Fatal("zainstalowało poza grą")
	}
}

func TestZnacznikNieWychodziPozaFolder(t *testing.T) {
	dir, res := nowaGra(t)
	w := serwer(t, nowe("1.3", "a"), "a")
	if err := wgraj(dir, w, nil); err != nil {
		t.Fatal(err)
	}
	obcy := filepath.Join(dir, "wazny.txt")
	os.WriteFile(obcy, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(res, gra.Znacznik), []byte(`{"kopia":"../wazny.txt"}`), 0o644)
	if err := odinstaluj(dir, w); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(obcy); err != nil {
		t.Fatal("ruszyło plik spoza folderu")
	}
}

func TestZlyOpisWersji(t *testing.T) {
	for _, s := range []string{`{}`, `{"wersja":"9"}`, `{"wersja":"<b>9</b>","sha256":"` + suma(nil) + `"}`, `{"wersja":"9","sha256":"../x"}`, `<html>`} {
		h := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) { o.Write([]byte(s)) }))
		stary := adresPobierania
		adresPobierania = h.URL + "/"
		if w, err := najnowsze(); err == nil || w.znane() {
			t.Error("przyjęło zły opis", s)
		}
		h.Close()
		adresPobierania = stary
	}
}

func TestNowsza(t *testing.T) {
	for _, c := range []struct {
		a, b string
		chce bool
	}{{"1.1", "1.0", true}, {"1.0", "1.1", false}, {"1.1", "1.1", false}, {"1.10", "1.9", true}, {"1.1.1", "1.1", true}, {"", "1.0", false}} {
		if nowsza(c.a, c.b) != c.chce {
			t.Errorf("nowsza(%q, %q) != %v", c.a, c.b, c.chce)
		}
	}
}

func TestZapiszRecznie(t *testing.T) {
	w, err := pobrane(serwer(t, nowe("1.3", "a"), "a"), nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := zapiszRecznie(t.TempDir(), w)
	if err != nil {
		t.Fatal(err)
	}
	tresc(t, filepath.Join(d, gra.Podfolder), "a")
	if b, _ := os.ReadFile(filepath.Join(d, "CZYTAJ.txt")); string(b) != "instrukcja 1.3" {
		t.Fatalf("%q", b)
	}
}

func TestBiblioteki(t *testing.T) {
	got := bibliotekiSteam("\"libraryfolders\"\n{\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\Gry\"\n\t}\n}")
	if len(got) != 1 || got[0] != `D:\Gry` {
		t.Fatal(got)
	}
}

// Nazwa i wersja we właściwościach pliku mają zgadzać się z programem.
func TestWinres(t *testing.T) {
	b, _ := os.ReadFile("winres/winres.json")
	for _, s := range []string{gra.Tytul, `"FileVersion": "` + wersjaLaunchera + `"`} {
		if !strings.Contains(string(b), s) {
			t.Error("brak w winres.json:", s)
		}
	}
}

// Prawdziwy GitHub, tylko odczyt: SIEC=1 go test -run Siec
func TestSiec(t *testing.T) {
	if os.Getenv("SIEC") == "" {
		t.Skip("bez SIEC=1")
	}
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := nowaGra(t)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, cel, stanAktualne)
	t.Log("wersja", cel.Wersja)
}
