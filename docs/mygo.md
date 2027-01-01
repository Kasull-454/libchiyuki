# MyGO in breve

Quello che serve sapere di MyGO (v0.7.3, pacchetto `github.com/egoist/mygo/ui`) per leggere e
modificare libchiyuki. Non è la documentazione di MyGO: è il minimo, più le trappole già incontrate.

## La vista si ricostruisce a ogni fotogramma

In MyGO l'interfaccia è *immediata*: la vista è una funzione `func(c *ui.Context)` che MyGO richiama
ogni volta che deve disegnare. La funzione descrive da capo cosa c'è, e MyGO confronta il risultato
con quello di prima.

```go
w := mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func(c *ui.Context) {
	ui.Column(c).Padding(16).Gap(8).Children(func() {
		ui.Text(c, "Ciao")
		if ui.Button(c, "Premi").Clicked() {
			contatore++ // si vede al prossimo fotogramma
		}
	})
})})
```

Conseguenze pratiche:

- **Lo stato sta fuori dalla vista**, in variabili o campi Go (in kiriGO: i campi di `App`, `Page`,
  `Sidebar`). La vista lo legge e lo cambia; non c'è un "modello" separato.
- **Gli eventi si leggono come valori**: `Clicked()`, `Hovered()`, `Pressed()`, `Dragged()`,
  `DoubleClicked()`, `RightClicked()` dicono cosa è successo all'elemento *in questo fotogramma*.
- **Quello che si chiama a ogni fotogramma deve costare poco.** Per questo `kde.Current()` e
  `plasma.Current()` hanno una cache, e `rowLayout` è solo aritmetica.
- **Ridisegnare da fuori** (un'altra goroutine, un timer, un file cambiato): `w.Invalidate()`, sul
  thread principale con `mygo.RunOnMain`. È quello che fa `controls` con `kde.Watch`.

## Elementi, catene e figli

`ui.Row(c)`, `ui.Column(c)`, `ui.Box(c)`, `ui.Text(c, …)`, `ui.Button(c, …)` creano un `ui.Element`.
I metodi si concatenano: `.Padding(…)`, `.Gap(…)`, `.Width(…)`, `.Grow(1)`, `.Background(…)`,
`.Radius(…)`. `.Children(func() { … })` mette dentro altri elementi.

Il layout è a flexbox, come nel web:

- `Grow(1)`: prende lo spazio che avanza;
- `Shrink(0)`: non si stringe;
- `MinWidth(0)`: si stringe sotto il suo contenuto, ed è quello che fa funzionare i testi con
  `Ellipsis`;
- `AlignItems(ui.Stretch)`: i figli prendono tutta l'altezza o larghezza.

`Absolute()` toglie un elemento dal layout e lo posiziona con `Top`, `Left`, `Bottom`, `Right`
rispetto al genitore. Due cose da sapere:

- Gli elementi assoluti si **dipingono sopra** i fratelli normali, e non c'è `ZIndex`. Un tentativo
  di mettere uno strato *sotto* il contenuto in questo modo non ha funzionato.
- Possono uscire dal genitore: la maniglia di ridimensionamento di kiriGO è `Left(-3)`, metà dentro
  la colonna e metà sopra il separatore.

`Draw(func(p *ui.Painter, r ui.Rect))` disegna a mano dentro l'elemento (`p.Fill`, linee, gradienti).

## Le chiavi

MyGO riconosce un elemento da un fotogramma all'altro **dal posto in cui viene creato**. Se l'ordine
cambia (una pagina che sparisce, una voce che si sposta), lo stato (hover, focus, animazioni) finisce
sull'elemento sbagliato. `c.Key(qualcosa)` dà un nome stabile:

```go
ui.Column(c.Key("kirigo-page-" + pg.key()))   // ogni pagina col suo nome
ui.Box(c.Key(i))                              // in un ciclo
```

In kiriGO i nomi cominciano con `kirigo-`, per non scontrarsi con le chiavi dell'app.

## ⚠ Un elemento vale un solo passaggio

Questa è la trappola più seria. Un `ui.Element` appartiene al passaggio (*pass*) in cui è stato
creato. Usarlo in un passaggio dopo fa andare in **panic** MyGO:

```
ui: element from pass 5 used in pass 7; keep a ui.Handle instead
```

Il caso tipico è una closure che sopravvive al fotogramma, come quella di `Draw`. MyGO può
ridipingere un elemento senza ricostruirlo, per esempio durante l'animazione di uscita di una pagina
chiusa. A quel punto la closure gira in un passaggio più nuovo:

```go
// SBAGLIATO: e.Hovered() dentro Draw
e.Draw(func(p *ui.Painter, r ui.Rect) {
	if e.Hovered() { … }
})

// GIUSTO: lo stato si legge prima, la closure usa solo valori
lit := e.Hovered()
e.Draw(func(p *ui.Painter, r ui.Rect) {
	if lit { … }
})
```

Era il bug di `Page.Resizable` corretto nella v0.5.5. Lo stesso vale per goroutine e callback che
tengono un `Element`: devono tenere valori, oppure un `ui.Handle`.

## ⚠ Un elemento che prende i clic non trascina la finestra

`DragWindow()` rende un elemento una barra del titolo: premere e trascinare sposta la finestra, il
doppio clic la massimizza. MyGO però lo fa solo se l'elemento **non prende anche i clic**. Basta
chiamare su di lui `Clicked()`, `RightClicked()`, `DoubleClicked()` o `Dragged()`, o renderlo
`Focusable` o `Selectable`,
e la finestra non si sposta più.

È successo con il clic destro che apre il menu della finestra di KWin: dalla v0.3.0 `TitleBar`
chiamava `RightClicked()` e le intestazioni non trascinavano più. La correzione (v0.5.8) usa
`ContextMenu(func(*ui.Menu) { … })`: la funzione gira al clic destro, e un menu senza voci MyGO non
lo mostra.

I figli interattivi (pulsanti, campi) vanno bene: prendono i clic loro, e il resto della barra
trascina.

## Le transizioni

`Transition(ui.ElementTransition{Enter: …, Exit: …})` anima l'entrata e l'uscita di un elemento. Le
pagine di kiriGO entrano ed escono scorrendo di 48 px. Mentre esce, l'elemento **resta disegnato**
per qualche fotogramma anche se la vista non lo crea più: è il motivo della trappola qui sopra. Nei
test bisogna far passare il tempo (`tt.Advance`) prima di controllare dove stanno le cose dopo
un'apertura o una chiusura.

## Finestre e thread

- `mygo.App.WhenReady(func(){ … })` poi `mygo.App.Run()`: l'avvio di un'app.
- `mygo.NewWindow(mygo.WindowOptions{…})`: `Frameless`, `Transparent`, `AutoHideMenuBar`, `MinWidth`…
- `w.NativeHandle()` su Linux è il puntatore alla `GtkWindow`: da lì passano `internal/gtk`, `glass`
  e `appmenu`.
- Le chiamate a GTK vanno fatte sul thread principale: `mygo.RunOnMain(fn)`.
- `w.SetMenu(menu)` dà alla finestra la barra dei menu di GTK. Con `AutoHideMenuBar` è nascosta, ma le
  scorciatoie funzionano: libchiyuki la usa così e mostra il menu altrove (globale o pulsante N).

## La lingua

`mygo.App.Locale()` (o `i18n.Locale()`, da qualunque goroutine) è la lingua che l'app mostra, scelta
fra quelle in cui l'app dice di essere scritta (`mygo.App.SetLanguages`, o i suoi cataloghi). Un'app
che non dice niente per MyGO è **inglese**, anche se tutti i suoi testi sono italiani. Per questo
kiriGO mostra i testi in inglese solo se l'app dichiara anche altre lingue e mostra l'inglese
(`english()` in `kirigo/app.go`). Senza quella dichiarazione, resta in italiano.
`MYGO_LOCALE=en` forza una lingua per una sola esecuzione.

## I test senza finestra: `ui.Tester`

`ui.NewTester(vista, larghezza, altezza)` esegue una vista in memoria, senza GTK. È così che sono
fatti quasi tutti i test di `controls` e `kirigo`.

```go
tt := ui.NewTester(a.View, 1100, 600)
tt.Frame()                              // un fotogramma
tt.Texts()                              // i testi visibili
r, ok := tt.Find("Indietro")            // dove sta un testo o un'etichetta (Label)
tt.Click("Chiudi vista laterale")       // un clic al centro di quell'elemento
tt.Move(x, y); tt.Press(x, y); tt.Release(x, y)   // il puntatore, per trascinare
tt.Advance(time.Second)                 // fa passare il tempo (animazioni, doppi clic)
tt.Cursor()                             // il cursore mostrato (CursorResizeEW…)
tt.Image()                              // l'immagine, per le istantanee PNG
```

Cose imparate scrivendo i test:

- Due pressioni ravvicinate nello stesso punto contano come **doppio clic**, e la seconda non
  trascina: fra due trascinamenti serve `tt.Advance(time.Second)`.
- Dopo che una pagina entra o esce, `tt.Find` può dare posizioni *fuori dalla finestra*, perché la
  pagina sta ancora scorrendo. Anche qui serve un `tt.Advance`.
- `t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")` toglie Plasma dal test: colori di Breeze, disposizione
  dei pulsanti Chiyuki. Così il risultato non dipende dal desktop di chi lancia i test.
- Il `Tester` non fa girare `mygo.App`: niente bus di sessione, niente KWin. Le parti che parlano con
  Plasma hanno un "gancio" che i test sostituiscono (per esempio `windowMenu` in `controls`).

## Dove guardare in MyGO

I sorgenti sono nella cache dei moduli. Ci sono esempi già pronti di cose che kiriGO fa:

- `ui/split.go`: il divisore trascinabile, con maniglia, cursore e linea nell'accento. È il modello
  della maniglia di `Page.Resizable`.
- `ui/table.go`: le colonne ridimensionabili, con il doppio clic.
- `ui/headless.go`: tutto il `Tester`.
- `locale.go`: come MyGO sceglie la lingua.
