# Lavorare e pubblicare

## Cosa serve

- Go nella versione scritta in `go.mod` (oggi 1.27).
- Per provare davvero: una sessione KDE Plasma 6, con KWin. I test girano anche senza.
- Niente cgo: libchiyuki apre le librerie di sistema a runtime (libgtk-3, libgdk-3, libgobject-2.0,
  libwayland-client), che su Fedora KDE ci sono già.

## I controlli, prima di ogni commit

```sh
go vet ./...
go test ./...
```

Quando si tocca codice con goroutine o cache (`kde`, `kirigo`, `appmenu`), anche il controllo delle
corse:

```sh
go test -race ./kde ./kirigo
```

Quando si tocca codice con file diversi per sistema (`_linux.go`, `_other.go`), conviene controllare
che gli altri sistemi compilino ancora:

```sh
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=darwin GOARCH=arm64 go vet ./...
GOOS=linux GOARCH=386 go vet ./...
```

`frame` usa purego e su Linux funziona solo su amd64 e arm64: su linux/386 compila la versione vuota.

### Le istantanee

Alcuni test sanno salvare l'immagine di quello che disegnano:

```sh
SNAP_OUT=/tmp/snap go test -run Snapshots ./controls ./kirigo
```

In `/tmp/snap` ci sono poi i PNG dei pulsanti, dei temi di icone e di kiriGO: utili per vedere una
modifica di aspetto senza aprire un'app.

## Provare a mano

### Le prove del repo

```sh
go run ./examples/kirigo   # kiriGO: gemme, impostazioni, informazioni, con un menu
go run ./examples/glass    # una finestra di vetro
go run ./cmd/chiyuki-makeup
go run ./cmd/chiyuki-settings
```

### Una prova usa e getta (la "dummy")

Per vedere una modifica senza toccare le app vere conviene una piccola app a parte, fuori dal repo,
che legge libchiyuki dalla cartella locale:

```sh
mkdir -p /tmp/prova && cd /tmp/prova
cat > main.go <<'EOF'
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

func main() {
	var app kirigo.App
	app.Title = "Prova"
	app.Pages.Push(&kirigo.Page{Title: "Pagina", Content: func(c *ui.Context, pc *kirigo.PageContext) {
		ui.Text(c, "Ciao")
	}})
	mygo.App.WhenReady(func() { app.NewWindow(mygo.WindowOptions{Width: 900, Height: 600}) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
EOF
go mod init prova
go work init . /var/home/omar/Progetti/Moissanite/libchiyuki
go mod edit -require=github.com/Kasull-454/libchiyuki@v0.5.5 -require=github.com/egoist/mygo@v0.7.3
cp /var/home/omar/Progetti/Moissanite/libchiyuki/go.sum .
go run .
```

Il `go.work` fa usare la copia locale al posto della versione scritta nel `go.mod`.

### In un'app vera, senza pubblicare

Stessa idea, dentro la cartella dell'app:

```sh
cd ~/"Progetti/Fattura's Actor"
go work init . /var/home/omar/Progetti/Moissanite/libchiyuki
go run ./cmd/fatturas
```

Il `go.work` **non va committato** nell'app (va nel suo `.gitignore` con `go.work.sum`): serve solo
sul tuo PC. Prima di committare l'app, controlla che compili con la versione pubblicata:

```sh
GOWORK=off go build ./... && GOWORK=off go test ./...
```

## Pubblicare una versione

Le app leggono libchiyuki dai tag di GitHub (`v0.5.5`…), non dalla cartella. Una versione è:

1. **Nota di versione** nel README, in cima a "Note di versione": `### vX.Y.Z` con cosa cambia, in
   italiano, con i nomi delle opzioni nuove.
2. **La riga di `go get`** nel README ("Usarla in un'app") portata alla versione nuova.
3. **Commit** (messaggio in italiano: una riga di titolo, poi il perché).
4. **Tag annotato**, e push di tutti e due:

   ```sh
   git tag -a v0.5.6 -m "libchiyuki v0.5.6: cosa cambia"
   git push origin main
   git push origin v0.5.6
   ```

5. **Nelle app**: `go get github.com/Kasull-454/libchiyuki@v0.5.6`, poi build, test e commit dell'app.

Come scegliere il numero (le versioni sono ancora 0.x):

- terza cifra (`0.5.5` → `0.5.6`): correzioni e aggiunte piccole che non rompono niente;
- seconda (`0.5` → `0.6`): un gruppo di funzioni nuove, o un cambio che obbliga le app a modificare
  il codice.

Un tag pubblicato **non si sposta**: Go tiene in cache le versioni (anche su proxy.golang.org). Se un
rilascio è sbagliato, se ne fa uno nuovo.

## Le regole del progetto

- **Le modifiche a libchiyuki si fanno solo nella chat "SiC libchiyuki".** Un hook
  (`~/.claude/hooks/libchiyuki-route.py`) blocca le modifiche dalle altre chat di Claude, che mandano
  la richiesta lì. Leggere, compilare e testare il repo è permesso a tutti. Questa regola vale per
  Claude, non per te: tu puoi modificare quello che vuoi.
- **Niente commit, push o tag senza che tu lo chieda.** Vale per Claude.
- **Nel commit solo i file della modifica**: niente `git add -A` se nel repo ci sono lavori a metà di
  altri. Si aggiungono i file uno per uno (`git add kirigo/row.go kirigo/kirigo_test.go`).
- **Ogni opzione nuova ha un test** e una riga nel README.
- **Un campo `Page`/`App` a zero si comporta come prima**: le app che non lo usano non cambiano.

## Quando qualcosa non va

| Sintomo | Dove guardare |
|---|---|
| L'app non cambia colori o pulsanti quando cambi le impostazioni | Il file è in `watched` (`kde/settings.go`)? Il campo è in `Settings.Equal`? |
| Il menu globale non compare | `CHIYUKI_APPMENU_DEBUG=1 ./app`; il modulo appmenu di kded c'è (`plasma-workspace`)? |
| La finestra non si sfoca | `CHIYUKI_GLASS_DEBUG=1 ./app`; l'effetto Sfocatura di KWin è acceso? La trasparenza scelta non è "opaca"? |
| Panic "element from pass N used in pass M" | Un `Element` usato dentro una closure (`Draw`, goroutine): vedi [MyGO in breve](mygo.md#-un-elemento-vale-un-solo-passaggio). |
| I testi di kiriGO escono in inglese | L'app dichiara l'inglese fra le sue lingue? `MYGO_LOCALE` è impostata? |
| Un test passa da solo ma non con gli altri | Uno stato globale (cache di `kde`, `mygo.App.SetLanguages`) lasciato cambiato: rimettilo com'era con `defer`. |
| `Gtk-WARNING … gtk_window_set_titlebar() called on a realized window` | Avviso noto e innocuo delle finestre senza cornice. |
