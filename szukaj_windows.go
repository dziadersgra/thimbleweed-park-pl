package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// znajdzGre szuka gry w bibliotekach Steam, GOG i Epic. Zwraca "" gdy nic nie znajdzie.
func znajdzGre() string {
	for _, d := range append(append(kandydaciSteam(), kandydaciGOG()...), kandydaciEpic()...) {
		if _, err := folderPlikow(d); err == nil {
			return filepath.Clean(d)
		}
	}
	return ""
}

func foldery(w string) (out []string) {
	for _, n := range gra.Foldery {
		out = append(out, filepath.Join(w, n))
	}
	return out
}

func zRejestru(k registry.Key, sciezka, nazwa string) string {
	h, err := registry.OpenKey(k, sciezka, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer h.Close()
	s, _, _ := h.GetStringValue(nazwa)
	return s
}

func kandydaciSteam() (out []string) {
	for _, s := range []string{
		zRejestru(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"),
		zRejestru(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam"),
	} {
		if s == "" {
			continue
		}
		bib := []string{s}
		if b, err := os.ReadFile(filepath.Join(s, "steamapps", "libraryfolders.vdf")); err == nil {
			bib = append(bib, bibliotekiSteam(string(b))...)
		}
		for _, l := range bib {
			out = append(out, foldery(filepath.Join(l, "steamapps", "common"))...)
		}
	}
	return out
}

func kandydaciGOG() (out []string) {
	const p = `SOFTWARE\WOW6432Node\GOG.com\Games`
	if h, err := registry.OpenKey(registry.LOCAL_MACHINE, p, registry.ENUMERATE_SUB_KEYS); err == nil {
		defer h.Close()
		ids, _ := h.ReadSubKeyNames(-1)
		for _, id := range ids {
			if s := zRejestru(registry.LOCAL_MACHINE, p+`\`+id, "path"); s != "" {
				out = append(out, s)
			}
		}
	}
	out = append(out, foldery(`C:\GOG Games`)...)
	return append(out, foldery(filepath.Join(os.Getenv("ProgramFiles(x86)"), "GOG Galaxy", "Games"))...)
}

func kandydaciEpic() (out []string) {
	l, _ := filepath.Glob(filepath.Join(os.Getenv("ProgramData"), "Epic", "EpicGamesLauncher", "Data", "Manifests", "*.item"))
	for _, f := range l {
		var m struct{ InstallLocation string }
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &m) == nil && m.InstallLocation != "" {
			out = append(out, m.InstallLocation)
		}
	}
	return out
}
