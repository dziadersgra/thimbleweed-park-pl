package main

// Logika instalacji: szukanie folderu z plikami gry, wgrywanie i usuwanie łatki.
// Ten plik nic nie wie o wyglądzie okna (wygląd jest w folderze wyglad/).

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	wersja       = "1.2.1"
	plikGry      = "ThimbleweedPark.ggpack1"
	plikLatki    = "ThimbleweedPark.ggpack4"
	plikZnacznik = "spolszczenie-pl.json"
)

//go:embed dane/ThimbleweedPark.ggpack4
var latka []byte

//go:embed CZYTAJ.txt
var instrukcja string

// Sumy SHA-256 wcześniejszych wydań. Po zmianie łatki dopisz tu sumę poprzedniej,
// żeby instalator rozpoznał też pliki wgrane ręcznie.
var starszeWydania = map[string]bool{
	"7c674d2a8a759f7f78b6a100c7ee6b128fb121cc74cce5fb4b90df49ffbbc61a": true, // 1.0
}

var (
	errBrakGry = errors.New("w tym folderze nie ma plików Thimbleweed Park")
	errObcy    = errors.New("w folderze gry jest inny plik ThimbleweedPark.ggpack4, który nie pochodzi z tego spolszczenia, więc go nie usuwam")
	errNowsza  = errors.New("w grze jest nowsza wersja spolszczenia niż w tym launcherze. Pobierz najnowszy launcher albo najpierw usuń spolszczenie")
	errBrak    = errors.New("spolszczenie nie jest zainstalowane")
)

const (
	stanBrak     = "brak"     // nie ma pliku ggpack4
	stanAktualne = "aktualne" // najnowsza znana wersja łatki
	stanStarsze  = "starsze"  // inna wersja tego spolszczenia
	stanNowsze   = "nowsze"   // wersja tego spolszczenia nowsza niż najnowsza znana
	stanObce     = "obce"     // ggpack4 z innej modyfikacji
)

type znacznik struct {
	Wersja string `json:"wersja"`
	Sha256 string `json:"sha256"`
	Kopia  string `json:"kopia,omitempty"`
}

// folderPlikow zwraca folder, w którym leży ggpack1: wskazany albo jego podfolder Resources.
func folderPlikow(dir string) (string, error) {
	if dir == "" {
		return "", errBrakGry
	}
	for _, d := range []string{filepath.Join(dir, "Resources"), dir} {
		if st, err := os.Stat(filepath.Join(d, plikGry)); err == nil && st.Mode().IsRegular() {
			return d, nil
		}
	}
	return "", errBrakGry
}

func suma(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func sumaPliku(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func czytajZnacznik(d string) (z znacznik) {
	if b, err := os.ReadFile(filepath.Join(d, plikZnacznik)); err == nil {
		_ = json.Unmarshal(b, &z)
	}
	return z
}

// nowsza porównuje wersje liczbami, więc 1.10 jest nowsza niż 1.9.
func nowsza(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		m, n := 0, 0
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

// sprawdz mówi, co jest teraz w folderze gry w porównaniu z wydaniem cel.
func sprawdz(dir string, cel wydanie) (string, error) {
	d, err := folderPlikow(dir)
	if err != nil {
		return "", err
	}
	s, err := sumaPliku(filepath.Join(d, plikLatki))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return stanBrak, nil
	case err != nil:
		return "", err
	case s == cel.Sha256:
		return stanAktualne, nil
	case starszeWydania[s], slices.Contains(cel.Starsze, s):
		return stanStarsze, nil
	}
	if z := czytajZnacznik(d); s == z.Sha256 {
		if nowsza(z.Wersja, cel.Wersja) {
			return stanNowsze, nil
		}
		return stanStarsze, nil
	}
	return stanObce, nil
}

// instaluj wgrywa łatkę. Cudzy ggpack4 odkłada na bok, a przy błędzie przywraca poprzedni stan.
func instaluj(dir string, w wydanie) error {
	stan, err := sprawdz(dir, w)
	if err != nil {
		return err
	}
	if stan == stanNowsze {
		return errNowsza
	}
	d, _ := folderPlikow(dir)
	cel := filepath.Join(d, plikLatki)
	z := znacznik{Wersja: w.Wersja, Sha256: w.Sha256, Kopia: czytajZnacznik(d).Kopia}

	// Najpierw cały plik pod nazwą tymczasową, żeby przerwanie nie zostawiło uszkodzonej łatki.
	tmp := filepath.Join(d, "spolszczenie-pl.tmp")
	defer os.Remove(tmp)
	if err := os.WriteFile(tmp, w.dane, 0o644); err != nil {
		return err
	}
	if s, err := sumaPliku(tmp); err != nil || s != z.Sha256 {
		return fmt.Errorf("plik zapisał się z błędem (%v)", err)
	}

	odlozony := ""
	if stan == stanObce {
		z.Kopia = wolnaNazwa(d)
		odlozony = filepath.Join(d, z.Kopia)
		if err := os.Rename(cel, odlozony); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, cel); err != nil {
		if odlozony != "" {
			_ = os.Rename(odlozony, cel)
		}
		return err
	}
	b, _ := json.MarshalIndent(z, "", "  ")
	return os.WriteFile(filepath.Join(d, plikZnacznik), b, 0o644)
}

func wolnaNazwa(d string) string {
	for i := 1; ; i++ {
		n := fmt.Sprintf("kopia%d-%s.bak", i, plikLatki)
		if _, err := os.Lstat(filepath.Join(d, n)); errors.Is(err, os.ErrNotExist) {
			return n
		}
	}
}

// odinstaluj usuwa tylko pliki tego spolszczenia i przywraca odłożony ggpack4.
func odinstaluj(dir string, cel wydanie) error {
	stan, err := sprawdz(dir, cel)
	if err != nil {
		return err
	}
	switch stan {
	case stanBrak:
		return errBrak
	case stanObce:
		return errObcy
	}
	d, _ := folderPlikow(dir)
	z := czytajZnacznik(d)
	plik := filepath.Join(d, plikLatki)
	if err := os.Remove(plik); err != nil {
		return err
	}
	// Nazwa pochodzi z pliku na dysku, więc nie może wyjść poza folder gry.
	if z.Kopia != "" && filepath.Base(z.Kopia) == z.Kopia {
		if err := os.Rename(filepath.Join(d, z.Kopia), plik); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.Remove(filepath.Join(d, plikZnacznik)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

const folderReczny = "Spolszczenie Thimbleweed Park - do wgrania"

// zapiszRecznie zapisuje łatkę z instrukcją w podfolderze wskazanego miejsca i zwraca jego ścieżkę.
func zapiszRecznie(dokad string, w wydanie) (string, error) {
	d := filepath.Join(dokad, folderReczny)
	if err := os.MkdirAll(filepath.Join(d, "Resources"), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(d, "Resources", plikLatki), w.dane, 0o644); err != nil {
		return "", err
	}
	txt := strings.ReplaceAll(strings.ReplaceAll(w.instrukcja, "\r\n", "\n"), "\n", "\r\n")
	return d, os.WriteFile(filepath.Join(d, "CZYTAJ.txt"), []byte(txt), 0o644)
}
