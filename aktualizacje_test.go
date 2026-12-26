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
	"testing"
)

// serwer udaje folder pobierz/ na GitHubie. Zwraca licznik pobrań paczki.
func serwer(t *testing.T, w wydanie, wPaczce string) *int {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range map[string]string{"Resources/" + plikLatki: wPaczce, "CZYTAJ.txt": "instrukcja " + w.Wersja} {
		f, _ := z.Create(n)
		f.Write([]byte(s))
	}
	z.Close()
	ile := new(int)
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + plikWersji:
			json.NewEncoder(o).Encode(w)
		case "/" + plikPaczki:
			*ile++
			if wPaczce == "" {
				http.Error(o, "awaria", 500)
				return
			}
			o.Write(b.Bytes())
		default:
			http.NotFound(o, r)
		}
	}))
	stary := adresPobierania
	adresPobierania = s.URL + "/"
	t.Cleanup(func() { s.Close(); adresPobierania = stary })
	return ile
}

func nowe(wersja, tresc string) wydanie {
	return wydanie{Wersja: wersja, Sha256: suma([]byte(tresc))}
}

func stanWobec(t *testing.T, dir string, cel wydanie, chce string) {
	t.Helper()
	if s, err := sprawdz(dir, cel); err != nil || s != chce {
		t.Fatalf("stan %q (%v), miał być %q", s, err, chce)
	}
}

func tresc(t *testing.T, res, chce string) {
	t.Helper()
	if b, _ := os.ReadFile(filepath.Join(res, plikLatki)); string(b) != chce {
		t.Fatal("w grze jest inna łatka niż powinna")
	}
}

func TestAktualizacjaZSieci(t *testing.T) {
	dir, res := gra(t)
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	serwer(t, nowe("99.0", "nowa"), "nowa")
	cel, err := najnowsze()
	if err != nil || cel.Wersja != "99.0" {
		t.Fatal(cel.Wersja, err)
	}
	stanWobec(t, dir, cel, stanStarsze)
	ostatni := 0
	w, err := wgraj(dir, cel, func(p int) { ostatni = p })
	if err != nil || w.Wersja != "99.0" || ostatni != 100 {
		t.Fatal(w.Wersja, err, ostatni)
	}
	tresc(t, res, "nowa")
	stanWobec(t, dir, cel, stanAktualne)

	// Ten sam launcher bez internetu nie może cofnąć gry.
	stanWobec(t, dir, wbudowane(), stanNowsze)
	if _, err := wgraj(dir, wbudowane(), nil); !errors.Is(err, errNowsza) {
		t.Fatal("cofnęło", err)
	}
	tresc(t, res, "nowa")
	if err := odinstaluj(dir, wbudowane()); err != nil || pliki(res) != 1 {
		t.Fatal(err)
	}
}

func TestNieudanePobieranie(t *testing.T) {
	for nazwa, c := range map[string]struct {
		paczka string
		blad   error
	}{"awaria": {"", errPobieranie}, "zla suma": {"poprzednia", errSuma}} {
		t.Run(nazwa, func(t *testing.T) {
			dir, res := gra(t)
			serwer(t, nowe("99.0", "nowa"), c.paczka)
			cel, _ := najnowsze()
			// Pusta gra dostaje wersję z launchera.
			w, err := wgraj(dir, cel, nil)
			if err != nil || w.Wersja != wersja {
				t.Fatal(w.Wersja, err)
			}
			tresc(t, res, string(latka))
			// Kolejna próba nic nie psuje i zgłasza błąd.
			if _, err := wgraj(dir, cel, nil); !errors.Is(err, c.blad) {
				t.Fatal(err)
			}
			tresc(t, res, string(latka))
		})
	}
}

func TestNieudanePobieranieNieCofa(t *testing.T) {
	dir, res := gra(t)
	cel := nowe("99.0", "nowa")
	cel.Starsze = []string{suma([]byte("98"))}
	serwer(t, cel, "")
	cel, _ = najnowsze()
	os.WriteFile(filepath.Join(res, plikLatki), []byte("98"), 0o644) // wgrana ręcznie, bez znacznika
	stanWobec(t, dir, cel, stanStarsze)
	if _, err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	tresc(t, res, "98")
}

func TestBezZbednegoPobierania(t *testing.T) {
	for nazwa, z := range map[string]wydanie{
		"ta sama wersja": nowe(wersja, "x"), "starsza": nowe("0.9", "x"),
		"nowszy numer, ta sama łatka": {Wersja: "99.0", Sha256: suma(latka)},
	} {
		t.Run(nazwa, func(t *testing.T) {
			dir, res := gra(t)
			ile := serwer(t, z, "x")
			cel, err := najnowsze()
			if err != nil || cel.dane == nil {
				t.Fatal("chce pobierać", err)
			}
			if _, err := wgraj(dir, cel, nil); err != nil || *ile != 0 {
				t.Fatal(err, *ile)
			}
			tresc(t, res, string(latka))
		})
	}
}

func TestBezInternetu(t *testing.T) {
	stary := adresPobierania
	defer func() { adresPobierania = stary }()
	adresPobierania = "http://127.0.0.1:1/"
	dir, res := gra(t)
	cel, err := najnowsze()
	if err == nil || cel.Wersja != wersja {
		t.Fatal("powinien być błąd i wersja z launchera")
	}
	if _, err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	tresc(t, res, string(latka))
}

func TestZlyOpisWersji(t *testing.T) {
	for _, z := range []wydanie{{}, {Wersja: "99.0"}, {Wersja: "<b>9</b>", Sha256: suma(nil)}, {Wersja: "99.0", Sha256: "../x"}} {
		serwer(t, z, "x")
		if w, err := najnowsze(); err == nil || w.Wersja != wersja {
			t.Fatal("przyjęło zły opis", z)
		}
	}
}

func TestZapiszPobrane(t *testing.T) {
	serwer(t, nowe("99.0", "nowa"), "nowa")
	cel, _ := najnowsze()
	w, err := pobrane(cel, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := zapiszRecznie(t.TempDir(), w)
	if err != nil {
		t.Fatal(err)
	}
	tresc(t, filepath.Join(d, "Resources"), "nowa")
	if b, _ := os.ReadFile(filepath.Join(d, "CZYTAJ.txt")); string(b) != "instrukcja 99.0" {
		t.Fatalf("%q", b)
	}
}
