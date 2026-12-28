package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed wyglad/gra.json
var graJSON []byte

// gra to wszystko, co zależy od konkretnej gry. Dla następnej gry zmienia się wyglad/gra.json,
// obrazki w wyglad/ i nazwy w winres/winres.json.
var gra = func() (g struct {
	Tytul        string   `json:"tytul"`
	Adres        string   `json:"adres"`     // folder z wersja.json i paczką ZIP
	Paczka       string   `json:"paczka"`    // ta sama paczka, którą pobiera się do ręcznego wgrania
	Projekt      string   `json:"projekt"`   // strona z ręcznym pobieraniem
	Steam        int      `json:"steam"`     // numer gry na Steamie
	Foldery      []string `json:"foldery"`   // nazwy folderu gry w bibliotekach
	Program      string   `json:"program"`   // plik, który uruchamia grę
	Podfolder    string   `json:"podfolder"` // gdzie w folderze gry leży plik łatki
	PlikGry      string   `json:"plikGry"`   // po tym pliku poznajemy grę
	PlikLatki    string   `json:"plikLatki"` // jeden dodatkowy plik; oryginałów nie ruszamy
	Znacznik     string   `json:"znacznik"`
	DaneProgramu string   `json:"daneProgramu"` // folder w LOCALAPPDATA
	ZnaneSumy    []string `json:"znaneSumy"`    // SHA-256 wydanych łatek, także tych wgranych ręcznie
	PoInstalacji string   `json:"poInstalacji"`
}) {
	if err := json.Unmarshal(graJSON, &g); err != nil {
		panic("zły plik wyglad/gra.json: " + err.Error())
	}
	return g
}()
