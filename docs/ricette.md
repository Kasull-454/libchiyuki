# Ricette

Le modifiche che capitano più spesso, passo per passo. Ogni ricetta finisce con gli stessi controlli
(`go vet ./...`, `go test ./...`) e con una riga nel README e nella nota di versione: vedi
[Lavorare e pubblicare](lavorare.md).

---

## Un'opzione nuova di una pagina kiriGO

Esempio reale: `Page.Closable`, il pulsante «Chiudi vista laterale».

1. **Il campo**, in `kirigo/app.go`, dentro `type Page struct`, con un commento che dice cosa fa e
   cosa vuol dire il valore zero:

   ```go
   // Closable puts a button at the end of the page's actions that closes
   // it, with the pages after it; then OnClose runs.
   Closable bool
   OnClose  func()
   ```

   Il valore zero (`false`, `0`, `nil`, `""`) deve lasciare tutto com'era: le app che non lo usano non
   devono vedere differenze.

2. **L'uso**, nel punto in cui la pagina si disegna: `func (a *App) column`. Lì ci sono `pg` (la
   pagina), `i` (il suo indice nella fila), `wide` (finestra larga), `right` (è l'ultima). Per un
   pulsante nell'intestazione si scrive dentro la `func()` passata ad `a.header(…)`:

   ```go
   if pg.Closable && wide && i > 0 {
   	if a.iconButton(c.Key("kirigo-close-"+pg.key()), p, st, u, "window-close", pg.closeLabel()).Clicked() {
   		a.Pages.PopTo(i - 1)
   		if pg.OnClose != nil {
   			pg.OnClose()
   		}
   	}
   }
   ```

   `a.iconButton` è il pulsante silenzioso con l'icona del tema (e il testo se il tema non ha
   l'icona); `c.Key(…)` gli dà un nome stabile.

3. **Il test**, in `kirigo/kirigo_test.go`. Si parte da `testApp()`, che ha due pagine ("Elenco" e
   "Dettaglio") e un cassetto:

   ```go
   func TestClosableSideView(t *testing.T) {
   	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME") // niente Plasma nel test
   	a := testApp()
   	closed := 0
   	det := a.Pages.Top()
   	det.Closable, det.OnClose = true, func() { closed++ }
   	tt := ui.NewTester(a.View, 1100, 600)
   	tt.Frame()
   	if err := tt.Click("Chiudi vista laterale"); err != nil {
   		t.Fatal(err)
   	}
   	tt.Frame()
   	if a.Pages.Depth() != 1 || closed != 1 {
   		t.Errorf("depth %d, OnClose %d", a.Pages.Depth(), closed)
   	}
   }
   ```

   Il test deve controllare anche i casi in cui l'opzione **non** deve fare niente (prima pagina,
   finestra stretta, campo spento).

4. **README**: una riga nella parte di kiriGO, e la voce nella nota di versione.

---

## Una chiave nuova in chiyukiappsrc

Esempio: `Transparency=`. Tutto in `kde/`.

1. **`chiyukiappsrc.go`**:
   - un campo in `Prefs`, con il commento sui valori possibili e sul vuoto ("nessuna scelta");
   - un puntatore in `prefsLayer` (`nil` = "questo gruppo non la dice");
   - la lettura in `readLayer`, con `word(…)` per le parole senza maiuscole o con il valore così
     com'è;
   - la sovrapposizione in `over` (l'app sopra `[General]`);
   - la copia nel campo di `Prefs` in `Settings.Prefs`.
2. **Se cambia `Settings`** (come la trasparenza, che ha anche `TransparencyFrom`): il campo in
   `Settings`, il calcolo in `Read` (o in una funzione `applyX` chiamata da lì), il campo in `Equal`.
3. **Il test** in `kde/appscheme_test.go` o in un file nuovo: un `chiyukiappsrc` di prova in una
   cartella temporanea, con `t.Setenv("XDG_CONFIG_HOME", dir)` e `kde.Refresh()`.
4. **Chiyuki MakeUp** (`cmd/chiyuki-makeup/model.go`) deve conoscerla, se l'utente deve poterla
   scegliere da lì.
5. **README**: l'esempio del file in "Preferenze comuni" e la nota di versione.

---

## Uno schema colori pronto in più

Gli schemi pronti nascono dai temi del terminale. In `kde/schemes_table.go` ogni tema è una riga
`{id, nome, [22]uint32{…}}`: i 16 colori ANSI, poi sfondo, testo, cursore, testo del cursore,
selezione e testo della selezione.

1. Copia i colori del tema (da MyGO, `plugins/terminal/ghostty_themes.go`, o da
   iTerm2-Color-Schemes) in una riga nuova di `termThemes`, con un ID stabile (minuscolo, con i
   trattini: `"nord"`, è quello che si scrive in `ColorScheme=`) e il nome da mostrare (`"Nord"`).
2. `Schemes()` in `kde/schemes.go` lo trasforma da solo in uno schema KDE con `termScheme`.
3. Il test `TestReadySchemesRead` in `appscheme_test.go` controlla i contrasti di tutti gli schemi:
   se il tema nuovo ha testi poco leggibili, fallisce. In quel caso si corregge `termScheme` o si sceglie un altro tema.

---

## Un pulsante della finestra in più

In `controls/controls.go`:

1. la lettera di KWin in `kde/layout.go` (`Button`), se non c'è;
2. `Supported` dice che `controls` sa disegnarlo;
3. `button()`: cosa fa al clic, l'icona, l'etichetta, se è "acceso";
4. l'icona: il nome freedesktop in `themeNames` (`controls/icons.go`) e un disegno Chiyuki di riserva;
5. le etichette in `Labels`, `Italian` e `English`;
6. il test in `controls_test.go`.

---

## Una cosa nuova chiesta a KWin

Due strade, a seconda di cosa serve:

- **Un'azione sulla finestra attiva** (tieni sopra, menu della finestra…): `kde.InvokeKWin` con il
  nome della scorciatoia globale di KWin (le costanti `Action…` in `kde/kwin.go`). Gira da qualunque
  goroutine.
- **Uno stato legato alla superficie** (sfocatura, menu dell'app): un protocollo Wayland, con
  `internal/wl`. Si guarda come lo fanno `glass/wayland_linux.go` e `appmenu/attach_linux.go`:
  1. `wl.Declare(nome, versione)` per ogni interfaccia, `SetRequests` con le firme delle richieste
     come nell'XML del protocollo;
  2. `wl.Connect(display)` sul display di GTK (`gtk.WaylandSurface`), poi `client.Bind(nome,
     interfaccia, versione)` sul global che KWin annuncia;
  3. `wl.Marshal(proxy, opcode, …)` per le richieste, `client.Flush()` alla fine.

  Su X11 di solito c'è una proprietà equivalente (`gtk.SetStringProperty`,
  `gtk.SetCardinalProperty`).

---

## Provare una modifica in un'app prima di pubblicarla

1. Nella cartella dell'app: `go work init . /var/home/omar/Progetti/Moissanite/libchiyuki`.
2. Lanci l'app: usa la libchiyuki locale.
3. Quando va bene: rilascio di libchiyuki, `go get …@vX.Y.Z` nell'app, togli `go.work`, controlla con
   `GOWORK=off go build ./...`, commit dell'app.

Dettagli e una "dummy" pronta in [Lavorare e pubblicare](lavorare.md#provare-a-mano).
