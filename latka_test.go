package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func gra(t *testing.T) (dir, res string) {
	dir = filepath.Join(t.TempDir(), "Gra ze spacją i ą")
	res = filepath.Join(dir, "Resources")
	os.MkdirAll(res, 0o755)
	os.WriteFile(filepath.Join(res, plikGry), []byte("gra"), 0o644)
	return
}
func maStan(t *testing.T, dir, chce string) {
	t.Helper()
	if s, err := sprawdz(dir, wbudowane()); err != nil || s != chce {
		t.Fatalf("stan %q (%v), miał być %q", s, err, chce)
	}
}
func pliki(res string) int { e, _ := os.ReadDir(res); return len(e) }

func TestPelnyCykl(t *testing.T) {
	dir, res := gra(t)
	maStan(t, dir, stanBrak)
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, stanAktualne)
	maStan(t, res, stanAktualne) // wskazany od razu Resources
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	if err := odinstaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, stanBrak)
	if pliki(res) != 1 {
		t.Fatal("zostały śmieci")
	}
	if !errors.Is(odinstaluj(dir, wbudowane()), errBrak) {
		t.Fatal("brak błędu")
	}
}

func TestObcaModyfikacjaWraca(t *testing.T) {
	dir, res := gra(t)
	cel := filepath.Join(res, plikLatki)
	os.WriteFile(cel, []byte("koreański"), 0o644)
	maStan(t, dir, stanObce)
	if !errors.Is(odinstaluj(dir, wbudowane()), errObcy) {
		t.Fatal("usunęło cudzy plik")
	}
	for i := 0; i < 2; i++ { // druga instalacja nie gubi kopii
		if err := instaluj(dir, wbudowane()); err != nil {
			t.Fatal(err)
		}
	}
	if err := odinstaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cel); string(b) != "koreański" {
		t.Fatalf("nie wróciło: %q", b)
	}
	if pliki(res) != 2 {
		t.Fatal("zostały śmieci")
	}
}

func TestAktualizacja(t *testing.T) {
	dir, _ := gra(t)
	org := latka
	defer func() { latka = org }()
	latka = []byte("stara wersja")
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	latka = org
	maStan(t, dir, stanStarsze)
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, stanAktualne)
}

func TestNieCofaNowszejWersji(t *testing.T) {
	dir, res := gra(t)
	cel := filepath.Join(res, plikLatki)
	os.WriteFile(cel, []byte("przyszła łatka"), 0o644)
	os.WriteFile(filepath.Join(res, plikZnacznik), []byte(`{"wersja":"99.0","sha256":"`+suma([]byte("przyszła łatka"))+`"}`), 0o644)
	maStan(t, dir, stanNowsze)
	if !errors.Is(instaluj(dir, wbudowane()), errNowsza) {
		t.Fatal("cofnęło nowszą wersję")
	}
	if b, _ := os.ReadFile(cel); string(b) != "przyszła łatka" {
		t.Fatal("zmieniło łatkę")
	}
	if err := odinstaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, stanBrak)
}

func TestNowsza(t *testing.T) {
	for _, c := range []struct {
		a, b string
		chce bool
	}{{"1.1", "1.0", true}, {"1.0", "1.1", false}, {"1.1", "1.1", false}, {"1.10", "1.9", true}, {"1.1.1", "1.1", true}, {"1.1", "1.1.1", false}, {"", "1.0", false}} {
		if nowsza(c.a, c.b) != c.chce {
			t.Errorf("nowsza(%q, %q) != %v", c.a, c.b, c.chce)
		}
	}
}

func TestZlyFolder(t *testing.T) {
	d := t.TempDir()
	if !errors.Is(instaluj(d, wbudowane()), errBrakGry) || pliki(d) != 0 {
		t.Fatal("zainstalowało poza grą")
	}
	if !errors.Is(instaluj("", wbudowane()), errBrakGry) {
		t.Fatal("pusty folder")
	}
}

func TestZnacznikNieWychodziPozaFolder(t *testing.T) {
	dir, res := gra(t)
	if err := instaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	obcy := filepath.Join(dir, "wazny.txt")
	os.WriteFile(obcy, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(res, plikZnacznik), []byte(`{"kopia":"../wazny.txt"}`), 0o644)
	if err := odinstaluj(dir, wbudowane()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(obcy); err != nil {
		t.Fatal("ruszyło plik spoza Resources")
	}
}

func TestBiblioteki(t *testing.T) {
	got := bibliotekiSteam("\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"C:\\\\Program Files (x86)\\\\Steam\"\n\t}\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\Gry\"\n\t}\n}")
	if len(got) != 2 || got[1] != `D:\Gry` {
		t.Fatal(got)
	}
}

func TestZapiszRecznie(t *testing.T) {
	d, err := zapiszRecznie(t.TempDir(), wbudowane())
	if err != nil {
		t.Fatal(err)
	}
	if s, err := sumaPliku(filepath.Join(d, "Resources", plikLatki)); err != nil || s != suma(latka) {
		t.Fatal("zła łatka", err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "CZYTAJ.txt")); len(b) < 500 {
		t.Fatal("brak instrukcji")
	}
}
