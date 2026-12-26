package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"

	webview2 "github.com/jchv/go-webview2"
	"github.com/ncruces/zenity"
	"golang.org/x/sys/windows"
)

const (
	tytul         = "Thimbleweed Park po polsku"
	adresStrony   = "https://niszownik.pl/"
	adresKawy     = "https://buycoffee.to/niszownik"
	adresProjektu = "https://github.com/dziadersgra/thimbleweed-park-pl"
	szerokosc     = 860
	wysokosc      = 674
)

//go:embed wyglad
var wyglad embed.FS

// Stan to wszystko, co okno dostaje od programu: wyglad/okno.js ma funkcję pokaz(stan).
type Stan struct {
	Wersja    string `json:"wersja"`
	Folder    string `json:"folder"`
	Lata      string `json:"stan"` // "", brak, aktualne, starsze, nowsze, obce
	Komunikat string `json:"komunikat"`
	Blad      bool   `json:"blad"`
	Admin     bool   `json:"admin"` // zapis wymaga uprawnień administratora
	Zajete    bool   `json:"zajete"`
	Praca     string `json:"praca"`    // co się dzieje, gdy zajete
	Nowa      string `json:"nowa"`     // wersja do pobrania z GitHuba albo ""
	BezSieci  bool   `json:"bezSieci"` // nie udało się sprawdzić aktualizacji
	Launcher  bool   `json:"launcher"` // jest nowszy launcher
}

type program struct {
	mu  sync.Mutex
	s   Stan
	w   webview2.WebView
	cel wydanie // najnowsze znane wydanie
}

func opisz(err error) string {
	switch {
	case errors.Is(err, errSuma):
		return "Pobrany plik nie zgadza się z opisem wersji, więc niczego nie zmieniłem. Tuż po wydaniu aktualizacji tak bywa. Spróbuj za kilka minut."
	case errors.Is(err, errPobieranie):
		return "Nie udało się pobrać aktualizacji i w grze nic się nie zmieniło. Sprawdź internet i spróbuj jeszcze raz."
	case errors.Is(err, windows.ERROR_SHARING_VIOLATION), errors.Is(err, windows.ERROR_USER_MAPPED_FILE):
		return "Plik jest w użyciu. Zamknij grę i spróbuj jeszcze raz."
	case errors.Is(err, os.ErrPermission):
		return "Windows nie pozwala zapisać w folderze gry. Zamknij grę, a jeśli to nie pomoże, uruchom instalator jako administrator."
	case errors.Is(err, windows.ERROR_DISK_FULL):
		return "Brakuje miejsca na dysku. Łatka potrzebuje około 20 MB."
	}
	return "Nie udało się: " + err.Error() + "."
}

func (p *program) odswiez(kom string, err error) {
	p.s.Komunikat, p.s.Blad, p.s.Admin = kom, false, false
	st, e := sprawdz(p.s.Folder, p.cel)
	if e != nil {
		st = ""
	}
	p.s.Lata = st
	if err == nil && p.s.Folder != "" {
		err = e
	}
	if err != nil {
		p.s.Komunikat, p.s.Blad = opisz(err), true
		p.s.Admin = errors.Is(err, os.ErrPermission) && !windows.GetCurrentProcessToken().IsElevated()
	}
}

func (p *program) wyslij() {
	b, _ := json.Marshal(p.s)
	js := "pokaz(" + string(b) + ")"
	p.w.Dispatch(func() { p.w.Eval(js) })
}

func (p *program) robi(co string) {
	p.s.Praca = co
	p.wyslij()
}

func (p *program) postep(procent int) {
	p.robi(fmt.Sprintf("Pobieram wersję %s: %d%%", p.cel.Wersja, procent))
}

// szukajAktualizacji pyta GitHuba o najnowszą wersję. Bez internetu zostaje ta z launchera.
func (p *program) szukajAktualizacji() {
	cel, err := najnowsze()
	p.cel, p.s.BezSieci, p.s.Nowa = cel, err != nil, ""
	if cel.dane == nil {
		p.s.Nowa = cel.Wersja
	}
	p.s.Launcher = nowsza(cel.Launcher, wersja)
}

// akcja jest wołana z okna. Praca idzie w tle, a wynik wraca przez pokaz(stan).
func (p *program) akcja(co string) {
	go func() {
		if !p.mu.TryLock() {
			return
		}
		defer p.mu.Unlock()
		p.s.Zajete, p.s.Praca = true, ""
		if co != "start" {
			p.wyslij()
		}
		switch co {
		case "start":
			if p.s.Folder == "" {
				p.s.Folder = znajdzGre()
			}
			p.robi("Sprawdzam aktualizacje…")
			p.szukajAktualizacji()
			p.odswiez("", nil)
		case "instaluj":
			w, err := wgraj(p.s.Folder, p.cel, p.postep)
			kom := "Gotowe! W grze wejdź w Options, potem Text and Speech, i jako język tekstu wybierz Polski. Zastępuje on niemiecki, więc na liście może też być jako German."
			if err == nil && w.Wersja != p.cel.Wersja {
				kom = "Nie udało się pobrać wersji " + p.cel.Wersja + ", więc wgrałem wersję " + w.Wersja + " z launchera. Działa, a nowszą możesz pobrać później."
			}
			if errors.Is(err, errSuma) { // w międzyczasie mogło wyjść nowe wydanie
				p.szukajAktualizacji()
			}
			p.odswiez(kom, err)
		case "odinstaluj":
			p.odswiez("Spolszczenie usunięte. Gra jest taka jak przedtem.", odinstaluj(p.s.Folder, p.cel))
		case "folder":
			d, err := zenity.SelectFile(zenity.Directory(), zenity.Title("Wskaż folder z grą Thimbleweed Park"), zenity.Attach(uintptr(p.w.Window())))
			if err == nil {
				if _, e := folderPlikow(d); e != nil {
					p.s.Komunikat, p.s.Blad, p.s.Admin = "W tym folderze nie ma Thimbleweed Park. Wskaż folder, w którym jest plik ThimbleweedPark.exe.", true, false
				} else {
					p.s.Folder = d
					p.odswiez("", nil)
				}
			}
		case "graj":
			if err := uruchomGre(p.s.Folder); err != nil {
				p.s.Komunikat, p.s.Blad = opisz(err), true
			}
		case "zapisz":
			d, err := zenity.SelectFile(zenity.Directory(), zenity.Title("Gdzie zapisać pliki do ręcznego wgrania?"), zenity.Attach(uintptr(p.w.Window())))
			if err == nil {
				w, e := pobrane(p.cel, p.postep)
				if e != nil {
					w = wbudowane()
				}
				d, err = zapiszRecznie(d, w)
				if err != nil {
					p.s.Komunikat, p.s.Blad, p.s.Admin = "Nie udało się zapisać plików w tym miejscu. Wybierz inny folder, na przykład Pulpit.", true, false
				} else {
					p.s.Komunikat, p.s.Blad, p.s.Admin = "Pliki wersji "+w.Wersja+" zapisane. Instrukcja jest w CZYTAJ.txt. Folder: "+d, false, false
					_ = otworz("open", d, "", "")
				}
			}
		case "strona":
			p.pokazStrone(adresStrony)
		case "launcher":
			p.pokazStrone(adresProjektu)
		case "kawa":
			p.pokazStrone(adresKawy)
		case "admin":
			exe, _ := os.Executable()
			if err := otworz("runas", exe, syscall.EscapeArg("--folder="+p.s.Folder), ""); err == nil {
				p.w.Terminate()
				return
			}
		}
		p.s.Zajete = false
		p.wyslij()
	}()
}

// pokazStrone otwiera adres w domyślnej przeglądarce. Gdy się nie uda, pokazuje adres do przepisania.
func (p *program) pokazStrone(adres string) {
	err := otworz("open", adres, "", "")
	if err != nil {
		rundll := filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe")
		err = exec.Command(rundll, "url.dll,FileProtocolHandler", adres).Start()
	}
	p.s.Komunikat, p.s.Blad, p.s.Admin = "Otwieram w przeglądarce: "+adres, false, false
	if err != nil {
		p.s.Komunikat, p.s.Blad, p.s.Admin = "Nie udało się otworzyć przeglądarki. Wpisz w niej adres: "+adres, true, false
	}
}

// otworz woła ShellExecute. Windows wymaga do tego wątku z włączonym COM: bez niego
// część przeglądarek się nie otwiera i nie zgłasza błędu.
func otworz(czasownik, plik, arg, dir string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE) == nil {
		defer windows.CoUninitialize()
	}
	u := func(s string) *uint16 {
		if s == "" {
			return nil
		}
		r, _ := windows.UTF16PtrFromString(s)
		return r
	}
	return windows.ShellExecute(0, u(czasownik), u(plik), u(arg), u(dir), windows.SW_SHOWNORMAL)
}

func uruchomGre(dir string) error {
	if strings.Contains(strings.ToLower(filepath.ToSlash(dir)), "/steamapps/common/") {
		return otworz("open", "steam://rungameid/569860", "", "")
	}
	if strings.EqualFold(filepath.Base(dir), "Resources") {
		dir = filepath.Dir(dir)
	}
	return otworz("open", filepath.Join(dir, "ThimbleweedPark.exe"), "", dir)
}

func main() {
	runtime.LockOSThread()
	folder := flag.String("folder", "", "folder z grą (domyślnie szukany automatycznie)")
	inst := flag.Bool("instaluj", false, "zainstaluj bez okna")
	odinst := flag.Bool("odinstaluj", false, "usuń bez okna")
	flag.Parse()

	if *inst || *odinst {
		if *folder == "" {
			*folder = znajdzGre()
		}
		cel, _ := najnowsze()
		var err error
		if *odinst {
			err = odinstaluj(*folder, cel)
		} else {
			cel, err = wgraj(*folder, cel, nil)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, opisz(err))
			os.Exit(1)
		}
		fmt.Println("OK", *folder)
		return
	}

	pliki, _ := fs.Sub(wyglad, "wyglad")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		go http.Serve(l, http.FileServerFS(pliki))
		dpi := int(windowsDPI())
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			AutoFocus: true,
			DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "SpolszczenieTWP"),
			WindowOptions: webview2.WindowOptions{
				Title: tytul, Width: uint(szerokosc * dpi / 96), Height: uint(wysokosc * dpi / 96), IconId: 1, Center: true},
		})
		if w != nil {
			defer w.Destroy()
			w.SetSize(szerokosc*dpi/96, wysokosc*dpi/96, webview2.HintFixed)
			p := &program{w: w, cel: wbudowane(), s: Stan{Wersja: wersja, Folder: *folder}}
			_ = w.Bind("akcja", p.akcja)
			w.Navigate("http://" + l.Addr().String() + "/")
			w.Run()
			return
		}
	}
	bezOkna(*folder)
}

func windowsDPI() uintptr {
	pr := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem")
	if pr.Find() != nil {
		return 96
	}
	r, _, _ := pr.Call()
	if r == 0 {
		return 96
	}
	return r
}

// bezOkna działa na komputerach bez WebView2: te same czynności w zwykłych okienkach Windows.
func bezOkna(folder string) {
	t := zenity.Title(tytul)
	if folder == "" {
		folder = znajdzGre()
	}
	for folder == "" {
		d, err := zenity.SelectFile(zenity.Directory(), zenity.Title("Wskaż folder z grą Thimbleweed Park"))
		if err != nil {
			return
		}
		if _, err := folderPlikow(d); err != nil {
			zenity.Error("W tym folderze nie ma Thimbleweed Park.", t)
			continue
		}
		folder = d
	}
	cel, _ := najnowsze()
	st, err := sprawdz(folder, cel)
	if err != nil {
		zenity.Error(opisz(err), t)
		return
	}
	usun := func() error { return odinstaluj(folder, cel) }
	pyt, f, ok := "Zainstalować nieoficjalne spolszczenie, wersja "+cel.Wersja+"?", func() error { _, err := wgraj(folder, cel, nil); return err }, "Zainstalowane. W grze wejdź w Options, potem Text and Speech, i jako język tekstu wybierz Polski. Zastępuje on niemiecki, więc na liście może też być jako German."
	if st == stanNowsze {
		pyt, f, ok = "W grze jest nowsza wersja spolszczenia niż w tym launcherze. Usunąć ją?", usun, "Spolszczenie usunięte."
	}
	if st == stanAktualne {
		pyt, f, ok = "Spolszczenie jest już zainstalowane. Usunąć je?", usun, "Spolszczenie usunięte."
	}
	if zenity.Question(pyt+"\n\nFolder gry: "+folder, t) != nil {
		return
	}
	if err := f(); err != nil {
		zenity.Error(opisz(err), t)
		return
	}
	zenity.Info(ok, t)
}
