package main

import (
	"regexp"
	"strings"
)

var reSciezka = regexp.MustCompile(`(?m)^\s*"path"\s+"((?:[^"\\]|\\.)*)"`)

// bibliotekiSteam wyciąga ścieżki bibliotek z pliku libraryfolders.vdf.
func bibliotekiSteam(vdf string) (out []string) {
	for _, m := range reSciezka.FindAllStringSubmatch(vdf, -1) {
		out = append(out, strings.ReplaceAll(m[1], `\\`, `\`))
	}
	return out
}
