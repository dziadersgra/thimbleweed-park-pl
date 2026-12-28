//go:build windows

// Package winloader zastępuje github.com/jchv/go-winloader, z którego korzysta go-webview2.
// Oryginał uruchamia WebView2Loader.dll z pamięci, co przypomina działanie złośliwych programów.
// Ten zapisuje podpisaną przez Microsoft bibliotekę na dysku i ładuje ją zwykłą funkcją Windows.
package winloader

import (
	"bytes"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Folder to nazwa folderu w LOCALAPPDATA, do którego trafia WebView2Loader.dll.
var Folder = "Spolszczenia"

type Proc interface {
	Call(a ...uint64) (r1, r2 uint64, lastErr error)
}

type Module interface {
	Proc(name string) Proc
}

type modul struct{ dll *windows.DLL }
type funkcja struct{ p *windows.Proc }

func (m modul) Proc(name string) Proc {
	p, err := m.dll.FindProc(name)
	if err != nil {
		return nil
	}
	return funkcja{p}
}

func (f funkcja) Call(a ...uint64) (uint64, uint64, error) {
	b := make([]uintptr, len(a))
	for i, x := range a {
		b[i] = uintptr(x)
	}
	r1, r2, err := f.p.Call(b...)
	return uint64(r1), uint64(r2), err
}

// LoadFromMemory zachowuje nazwę oryginału, ale ładuje bibliotekę z pliku.
func LoadFromMemory(data []byte) (Module, error) {
	d := filepath.Join(os.Getenv("LOCALAPPDATA"), Folder)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return nil, err
	}
	plik := filepath.Join(d, "WebView2Loader.dll")
	if b, err := os.ReadFile(plik); err != nil || !bytes.Equal(b, data) {
		if err := os.WriteFile(plik, data, 0o644); err != nil {
			return nil, err
		}
	}
	dll, err := windows.LoadDLL(plik)
	if err != nil {
		return nil, err
	}
	return modul{dll}, nil
}
