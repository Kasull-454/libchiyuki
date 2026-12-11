# libchiyuki

Pensata per integrare graficamente MyGO e le app Go in KDE Plasma 6.

> [!NOTE]
> **WORK IN PROGRESS.** Per ora contiene solo i pulsanti della finestra (CSD), che seguono le
> impostazioni di KDE Plasma invece di uno schema fisso, e la lettura delle impostazioni di Plasma.

> [!WARNING]
> **AI slop, per uso personale.** Scritta quasi tutta da un modello di intelligenza artificiale, per il
> mio PC (Fedora, KDE Plasma 6). Nessuna garanzia.

## Pacchetti

### `kde`

Go puro, senza MyGO: si può usare anche da tool senza finestra.

- `ReadConfig("kwinrc")` legge un file KConfig con la sua cascata: `/etc/xdg`, poi `~/.config`.
  Gestisce i blocchi `[$i]`, i gruppi annidati e gli escape.
- `Current()` restituisce le impostazioni:
  - disposizione dei pulsanti (`ButtonsOnLeft` e `ButtonsOnRight` in `kwinrc`);
  - colore d'accento (`AccentColor`, oppure la selezione dello schema colori);
  - nome dello schema colori;
  - tema di icone (`[Icons] Theme` in `kdeglobals`; fuori da Plasma quello di GTK).

  Le rilegge solo quando i file cambiano, quindi si può chiamare a ogni frame.
- `Watch(ctx, fn)` chiama `fn` quando le impostazioni cambiano, per ridisegnare le finestre in
  secondo piano.
- `LookupIcon(tema, nomi, dimensione, scala)` trova un'icona SVG nel tema, secondo la specifica
  freedesktop: prima tutti i nomi nel tema stesso, poi nei temi che eredita, infine in `hicolor`.
- `InvokeKWin(azione)` esegue un'azione di KWin sulla finestra attiva via D-Bus: tieni sopra/sotto,
  su tutti i desktop, menu della finestra.

Fuori da Plasma, o se `kwinrc` non ha una disposizione, vale lo schema Chiyuki: tieni sopra, riduci,
ingrandisci, chiudi, a destra.

### `controls`

I pulsanti in MyGO, con l'aspetto della specifica in `Chiyuki Look & Feel/window-controls`.

```go
bar := &controls.Bar{Window: win, Colors: controls.Colors{...}, Scale: 1, HeaderH: 44}
ui.Row(c).Height(44).Padding(0, bar.RightPad(10), 0, bar.LeftPad(16)).DragWindow().Children(func() {
	bar.Left(c)
	// ...contenuto dell'intestazione...
	ui.Spacer(c)
	bar.Right(c)
})
```

`LeftPad` e `RightPad` danno il margine giusto quando su quel lato ci sono pulsanti, altrimenti quello
passato dall'app.

| Lettera KWin | Pulsante | Note |
|---|---|---|
| `M` | Menu della finestra | azione di KWin |
| `I` `A` `X` | Riduci, ingrandisci, chiudi | |
| `F` | Tieni sopra | via KWin su Wayland, via GTK su X11 |
| `B` | Tieni sotto | solo Plasma |
| `S` | Su tutti i desktop | solo Plasma |
| `_` | Spazio | |
| `N` `H` `L` | Menu applicazione, aiuto, arrotola | non disegnati |

Lo stato di "tieni sotto" e "su tutti i desktop" è quello che la libreria ricorda: GTK3 non può
rileggerlo, quindi non segue un cambio fatto dal menu di KWin. Lo stesso vale per "tieni sopra" su
Wayland.

Le icone vengono dal tema di icone, come nei pulsanti GTK e nell'opzione "tema di icone di sistema"
di Klassy: `window-close-symbolic`, `window-minimize-symbolic`, `window-maximize-symbolic`,
`window-restore-symbolic`, `window-keep-above-symbolic`, `window-keep-below-symbolic`,
`window-pin-symbolic` e `application-menu-symbolic`, oppure gli stessi nomi senza `-symbolic`. Cambia
solo il glifo: il pulsante resta quello Chiyuki (taglia, forma, colori), e l'icona prende sempre il
colore del pulsante, qualunque colore abbia nel tema. Se il tema non ha un'icona, quel pulsante
tiene quella Chiyuki. Si leggono solo gli SVG. Con `Bar.Icons = controls.ChiyukiIcons` si usano
sempre le icone della specifica.

I tooltip sono in italiano o in inglese secondo la lingua dell'app; un'app può passare le sue
traduzioni con `Bar.Labels`.

## Usarla in un'app

Finché non è pubblicata, con un `replace` nel `go.mod` dell'app:

```sh
go mod edit -require=github.com/Kasull-454/libchiyuki@v0.0.0 -replace=github.com/Kasull-454/libchiyuki=../../libchiyuki
go mod tidy
```

## Test

```sh
go test ./...
SNAP_OUT=/tmp/snap go test -run Snapshots ./controls   # PNG di alcune disposizioni e temi di icone
```

## Licenza

MIT, come MyGO. Vedi [LICENSE](LICENSE).
