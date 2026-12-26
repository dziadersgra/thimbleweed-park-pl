package main

// Aktualizacje: launcher czyta z repozytorium pobierz/wersja.json, a łatkę wyciąga z tej samej
// paczki ZIP, którą pobiera się do ręcznego wgrania. Bez internetu zostaje wersja z launchera.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	plikWersji   = "wersja.json"
	plikPaczki   = "Spolszczenie-Thimbleweed-Park-reczne.zip"
	limitPliku   = 200 << 20
	czasWersji   = 6 * time.Second
	czasBezruchu = 30 * time.Second // tyle pobieranie może stać w miejscu
)

// Zmienna, a nie stała, żeby testy mogły podstawić własny serwer.
var adresPobierania = "https://raw.githubusercontent.com/dziadersgra/thimbleweed-park-pl/main/pobierz/"

var (
	errPobieranie = errors.New("nie udało się pobrać aktualizacji")
	errSuma       = errors.New("pobrany plik nie zgadza się z opisem wersji")
	reWersja      = regexp.MustCompile(`^\d+(\.\d+){0,3}$`)
	reSuma        = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// wydanie to jedna wersja spolszczenia: ta z launchera albo ta z GitHuba.
type wydanie struct {
	Wersja   string   `json:"wersja"`
	Sha256   string   `json:"sha256"`   // suma pliku ggpack4
	Starsze  []string `json:"starsze"`  // sumy wcześniejszych łatek
	Launcher string   `json:"launcher"` // najstarszy launcher, którego warto jeszcze używać

	dane       []byte // puste, dopóki łatka nie jest pobrana
	instrukcja string
}

func wbudowane() wydanie {
	return wydanie{Wersja: wersja, Sha256: suma(latka), dane: latka, instrukcja: instrukcja}
}

func pobierz(ctx context.Context, plik string, postep func(int)) ([]byte, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	stoper := time.AfterFunc(czasBezruchu, stop)
	defer stoper.Stop()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, adresPobierania+plik, nil)
	if err != nil {
		return nil, err
	}
	o, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	defer o.Body.Close()
	if o.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s", errPobieranie, o.Status)
	}
	var b bytes.Buffer
	ostatni := -1
	for {
		n, err := io.CopyN(&b, o.Body, 64<<10)
		if n > 0 {
			stoper.Reset(czasBezruchu)
		}
		if b.Len() > limitPliku {
			return nil, fmt.Errorf("%w: za duży plik", errPobieranie)
		}
		if o.ContentLength > 0 && postep != nil {
			if p := int(int64(b.Len()) * 100 / o.ContentLength); p != ostatni {
				ostatni = p
				postep(p)
			}
		}
		if err == io.EOF {
			return b.Bytes(), nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errPobieranie, err)
		}
	}
}

// najnowsze zwraca nowsze z dwóch wydań: tego z launchera i tego z GitHuba.
// Przy błędzie zwraca wydanie z launchera, więc wynik zawsze nadaje się do użycia.
func najnowsze() (wydanie, error) {
	w := wbudowane()
	ctx, stop := context.WithTimeout(context.Background(), czasWersji)
	defer stop()
	b, err := pobierz(ctx, plikWersji, nil)
	if err != nil {
		return w, err
	}
	var z wydanie
	if err := json.Unmarshal(b, &z); err != nil || !reWersja.MatchString(z.Wersja) || !reSuma.MatchString(z.Sha256) {
		return w, fmt.Errorf("%w: zły opis wersji", errPobieranie)
	}
	w.Launcher, w.Starsze = z.Launcher, z.Starsze
	if !nowsza(z.Wersja, w.Wersja) || z.Sha256 == w.Sha256 {
		return w, nil
	}
	return z, nil
}

// pobrane uzupełnia wydanie o łatkę i instrukcję z paczki ZIP i sprawdza sumę łatki.
func pobrane(w wydanie, postep func(int)) (wydanie, error) {
	if w.dane != nil {
		return w, nil
	}
	b, err := pobierz(context.Background(), plikPaczki, postep)
	if err != nil {
		return w, err
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return w, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	dane, err := zPaczki(z, "Resources/"+plikLatki)
	if err != nil {
		return w, err
	}
	if suma(dane) != w.Sha256 {
		return w, errSuma
	}
	txt, err := zPaczki(z, "CZYTAJ.txt")
	if err != nil {
		return w, err
	}
	w.dane, w.instrukcja = dane, string(txt)
	return w, nil
}

func zPaczki(z *zip.Reader, nazwa string) ([]byte, error) {
	f, err := z.Open(nazwa)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limitPliku))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	return b, nil
}

// wgraj instaluje wydanie cel, w razie potrzeby najpierw je pobierając, i zwraca to, co trafiło do gry.
// Gdy pobieranie się nie uda, wgrywa wersję z launchera, ale tylko jeśli nie cofnie to gry.
func wgraj(dir string, cel wydanie, postep func(int)) (wydanie, error) {
	stan, err := sprawdz(dir, cel)
	if err != nil {
		return cel, err
	}
	if stan == stanNowsze {
		return cel, errNowsza
	}
	w, err := pobrane(cel, postep)
	if err != nil {
		zapas := wbudowane()
		s, e := sprawdz(dir, zapas)
		if e != nil || !(s == stanBrak || s == stanStarsze || s == stanObce && stan == stanObce) {
			return cel, err
		}
		w = zapas
	}
	return w, instaluj(dir, w)
}
