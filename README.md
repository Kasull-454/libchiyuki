# libchiyuki

Pensata per integrare graficamente MyGO e le app Go in KDE Plasma 6.

> [!NOTE]
> **WORK IN PROGRESS.** Contiene la lettura delle impostazioni di Plasma, i pulsanti della finestra
> (CSD) che le seguono, il menu dell'app nel menu globale di Plasma e, in prova, uno strato
> simil-Kirigami.

> [!WARNING]
> **AI slop, per uso personale.** Scritta quasi tutta da un modello di intelligenza artificiale, per il
> mio PC (Fedora, KDE Plasma 6). Nessuna garanzia.

Questo README spiega come si usa la libreria in un'app. Per lavorarci dentro (com'è fatta, i concetti
di MyGO che servono, come provare e pubblicare una modifica) c'è la [guida in `docs/`](docs/README.md).

## Pacchetti

### `kde`

Go puro, senza MyGO: si può usare anche da tool senza finestra.

- `ReadConfig("kwinrc")` legge un file KConfig con la sua cascata: `/etc/xdg`, poi `~/.config`.
  Gestisce i blocchi `[$i]`, i gruppi annidati e gli escape.
- `Current()` restituisce le impostazioni:
  - disposizione dei pulsanti (`ButtonsOnLeft` e `ButtonsOnRight` in `kwinrc`);
  - colore d'accento (`AccentColor`, oppure la selezione dello schema colori);
  - nome dello schema colori;
  - tema di icone (`[Icons] Theme` in `kdeglobals`; fuori da Plasma quello di GTK);
  - schema colori completo (`Scheme`: finestra, viste, intestazioni, pulsanti, selezione, colori di
    errore, avviso e successo), sopra Breeze chiaro o scuro per quello che il file non dice.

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
bar := &controls.Bar{Window: win, HeaderH: 44, AppMenu: menu} // colori: quelli di Plasma
bar.Header(c, 16, 10).Children(func() { // alta HeaderH, margini 16 e 10 dove non ci sono pulsanti
	bar.Left(c)
	// ...contenuto dell'intestazione...
	ui.Spacer(c)
	bar.Right(c)
})
```

`LeftPad` e `RightPad` danno il margine giusto quando su quel lato ci sono pulsanti, altrimenti quello
passato dall'app.

Di base, senza che l'app debba collegare altro, un `Bar` dà alla sua finestra quello che hanno le app
di KDE:

- **colori di Plasma**: i campi di `Bar.Colors` lasciati a zero (anche tutti) vengono dallo schema
  colori e dall'accento di Impostazioni di sistema; quelli dati dall'app restano suoi;
- **menu globale**: con `Bar.AppMenu` il menu va nella finestra (`Window.SetMenu`, la cui barra
  `WindowOptions.AutoHideMenuBar` nasconde: restano le scorciatoie), nel menu globale di Plasma
  (`appmenu`, una volta per finestra) e nel pulsante `N`, che apre il menu standard di KDE.
  `Bar.NoGlobalMenu` lo tiene fuori dal menu globale;
- **barra del titolo**: l'intestazione fatta con `Bar.Header` è una barra del titolo come quelle di
  KDE: si trascina per spostare la finestra, il doppio clic la ingrandisce e il clic destro apre il
  menu della finestra di KWin (per questo il pulsante `M` non c'è). Per un'intestazione fatta a mano,
  `Bar.TitleBar(e)` dà lo stesso comportamento a `e`;
- **aggiornamento**: la finestra si ridisegna da sola quando cambiano le impostazioni di KDE
  (disposizione dei pulsanti, colori, icone): non serve più un `kde.Watch` nell'app.

| Lettera KWin | Pulsante | Note |
|---|---|---|
| `M` | Menu della finestra | non disegnato di base: lo apre il clic destro sulla barra del titolo (`Bar.TitleBar`), come in KDE; `Bar.WindowMenuButton` lo rimette |
| `I` `A` `X` | Riduci, ingrandisci, chiudi | |
| `F` | Tieni sopra | via KWin su Wayland, via GTK su X11 |
| `B` | Tieni sotto | solo Plasma |
| `S` | Su tutti i desktop | solo Plasma |
| `_` | Spazio | |
| `N` | Menu dell'applicazione | solo se l'app dà `Bar.AppMenu`: apre il menu standard di KDE, o quello di MyGO fuori da Plasma |
| `H` `L` | Aiuto, arrotola | non disegnati |

Lo stato di "tieni sotto" e "su tutti i desktop" è quello che la libreria ricorda: GTK3 non può
rileggerlo, quindi non segue un cambio fatto dal menu di KWin. Lo stesso vale per "tieni sopra" su
Wayland.

Le icone vengono dal tema di icone, come nei pulsanti GTK e nell'opzione "tema di icone di sistema"
di Klassy: `window-close-symbolic`, `window-minimize-symbolic`, `window-maximize-symbolic`,
`window-restore-symbolic`, `window-keep-above-symbolic`, `window-keep-below-symbolic`,
`window-pin-symbolic` e `application-menu-symbolic`, oppure gli stessi nomi senza `-symbolic`. Cambia
solo il glifo: il pulsante resta quello Chiyuki (taglia, forma, colori). Se il tema non ha
un'icona, quel pulsante tiene quella Chiyuki.

I colori delle icone del tema li decide `Bar.ThemeColors`:

- `controls.FollowDecoration` (predefinito): come la decorazione di KWin. Con
  [MyGOterial](https://github.com/Kasull-454/chiyuki-decoration) segue la sua opzione "Colour all
  theme icons like the button text" (`kdecoration_mygoterialrc`), così i pulsanti dell'app sono
  uguali a quelli delle altre finestre; con altre decorazioni, o fuori da Plasma, le ricolora.
- `controls.RecolorIcons`: sempre nel colore del testo del pulsante, tenendo solo la forma, con
  chiudi rosso.
- `controls.OwnColors`: sempre nei colori del tema. Si leggono solo gli SVG. Con `Bar.Icons = controls.ChiyukiIcons` si usano
sempre le icone della specifica.

I tooltip sono in italiano o in inglese secondo la lingua dell'app; un'app può passare le sue
traduzioni con `Bar.Labels`.

#### Preferenze comuni: `chiyukiappsrc`

`~/.config/chiyukiappsrc` (con la cascata di `/etc/xdg`, come gli altri file KConfig) dà le stesse scelte
a tutte le app libchiyuki, o a una sola. Il nome è in `kde.PrefsFile`. Prima era `chiyukirc`, che però
usava anche lo stile Qt Chiyuki: ora lo stile ha `chiyukistylerc` e le app `chiyukiappsrc`, così nessuno
dei due riscrive l'altro (KConfig, salvando, perde i commenti). Un vecchio `chiyukirc` non si legge più.

```ini
[General]
# lo stile delle app kiriGO: breeze, darkly o aurora; se manca, quello di Plasma, se no breeze
Style=breeze
# s, m, l, xl
Scale=l
# theme, chiyuki
Icons=chiyuki
# decoration, recolor, own
ThemeColors=recolor
# disposizione solo nelle app libchiyuki; il lato non scritto è quello di KWin
ButtonsOnRight=IAX
# lettere di KWin, tolte da qualunque disposizione
HiddenButtons=FS
GlobalMenu=false

# l'identificativo dell'app: Bar.AppID, se no il nome (mygo.App.Name)
[App][kirigo]
# vuoto: per quest'app non si nasconde niente
HiddenButtons=
```

Nei file KConfig i commenti vanno su una riga a parte: dopo un valore farebbero parte del valore.

Una chiave nel gruppo dell'app vale al posto della stessa chiave in `[General]`; i valori che non
conosce la libreria li ignora. L'ordine è: quello che l'app imposta nel `Bar` (di solito viene da
un'impostazione dell'app stessa), poi `chiyukiappsrc`, poi KDE. Fanno eccezione i pulsanti nascosti, che
mancano sempre, anche se l'app dà la sua `Bar.Layout`. Il file si rilegge quando cambia, come
`kwinrc`. `GlobalMenu` vale dalla prossima apertura della finestra. Un programma che scrive il file
può chiamare `kde.Refresh()` per vederlo subito.

### `plasma`

I colori di Plasma per un'app MyGO: `plasma.Current()` è la palette dello schema colori (finestra,
viste, intestazioni, pulsanti, accento, errori…), `plasma.CurrentTheme()` lo stesso come `ui.Theme`
per i widget di MyGO (`c.SetTheme(plasma.CurrentTheme())` all'inizio della vista), `plasma.Accent()`
solo l'accento, e `plasma.WithAccent(t)` una copia del tema dell'app con l'accento di Plasma, per chi
tiene i propri colori ma segue l'accento. Seguono le impostazioni mentre l'app gira.

### `frame`

Le finestre delle app Chiyuki (SiC-tty, BlackBird Beauty, Moissanite Tuner): una scheda arrotondata
disegnata dalla vista, con i pulsanti della finestra nell'intestazione su Linux e Windows e i semafori
di macOS sopra una barra del titolo nascosta.

```go
var style = frame.Style{Class: "sictty", Radius: 14, BarMid: 30}
w := frame.New(mygo.WindowOptions{Title: "SiC-tty", Width: 1100, Height: 720, Content: ui.View(view)}, style)
frame.TrackSquare(w, &square) // square: ingrandita o a schermo intero, angoli dritti
// nella vista: if frame.Rounds() && !square { scheda.Radius(14).Clip() }
```

Su Linux la finestra è senza cornice e trasparente: la vista disegna la forma arrotondata, e GTK la
decora comunque con una barra del titolo vuota, per l'ombra, i bordi che ridimensionano e perché il
compositor sappia che si decora da sé. `Class` dà alle finestre dell'app il loro stile CSS di GTK,
così i dialoghi di sistema restano com'erano. `frame.Options` dà solo le opzioni, per chi crea la
finestra da sé; `frame.OwnControls` dice se l'app disegna i pulsanti.

### `glass`

Una finestra traslucida su KDE Plasma: trasparente, arrotondata dalla vista, e sfocata dietro da KWin
come i pannelli di Plasma (protocollo `org_kde_kwin_blur` su Wayland, `_KDE_NET_WM_BLUR_BEHIND_REGION`
su X11). La forza della sfocatura è quella dell'effetto di KWin, uguale per tutte le finestre.

```go
w := glass.NewWindow(frame.Options(o, style), glass.Options{Radius: 14})
w.SetBlurBehind(true) // o false: trasparente, senza sfocatura
// nella vista: w.Radius() (0 se ingrandita), w.Blurred() (KWin sfoca davvero?)
```

Dove KWin non sfoca (effetto spento, altro compositor) la finestra resta trasparente: `Blurred` lo
dice, e la vista disegna gli sfondi abbastanza opachi da leggerci sopra.

### `look`

L'aspetto delle app Chiyuki: la palette "dusk" di SiC-tty con il suo sfondo sfumato, con l'accento di
Plasma dove c'è (alla luminosità di Chiyuki, così il testo sopra resta leggibile) o il rosa Chiyuki,
il tema MyGO di una palette (`look.Theme`) e le superfici di kero (MIT,
https://github.com/egoist/kero): `Raised`, `Paned`, `Chosen`, `Floating`, `Face`, `FieldFace`,
`FocusEdge`, i pulsanti `Button`, `DefaultButton`, `DangerButton`, `IconButton`, e l'interruttore
`Toggle`.

```go
l := look.For(c)              // la palette e lo sfondo dell'aspetto chiaro o scuro
c.SetTheme(look.Theme(c, l.Pal))
look.Raised(ui.Column(c).Background(l.Pal.Card), l.Pal)
```

Le superfici prendono qualsiasi palette che incorpori `look.Palette` (`look.Colors`): un'app con
palette sue, come i temi di SiC-tty, la incorpora nel proprio tipo. `look.IconFor` sceglie le icone
dei pulsanti a icona, per un'app che le prende dal tema di icone.

### `appmenu`

Il menu dell'app (un `mygo.Menu`) dove Plasma mostra i menu delle app: nel widget "Menu globale" di un
pannello e nel pulsante "menu dell'applicazione" delle barre del titolo. È quello che fa Qt:

- il menu è pubblicato sul bus di sessione come oggetto `com.canonical.dbusmenu` (con godbus, Go puro);
- la finestra dice a KWin dov'è: su Wayland con il protocollo `org_kde_kwin_appmenu` (via
  libwayland-client e purego, senza cgo), su X11 con le proprietà `_KDE_NET_WM_APPMENU_SERVICE_NAME`
  e `_KDE_NET_WM_APPMENU_OBJECT_PATH`.

```go
menu := mygo.NewMenu(items)
w := mygo.NewWindow(mygo.WindowOptions{Frameless: true, AutoHideMenuBar: true, ...})
w.SetMenu(menu)              // la barra di GTK, nascosta: le scorciatoie funzionano
m, err := appmenu.Export(w, menu)
// dopo aver cambiato le voci: m.Update()
```

Con `controls` non serve: basta `Bar.AppMenu`, e la libreria chiama `appmenu.ForWindow`, che esporta
il menu una volta per finestra.

`m.ShowAt(x, y)` apre lo stesso menu come lo apre il pulsante "menu dell'applicazione" di KWin: è il
menu standard di KDE (Qt, stile di Plasma), mostrato dal modulo appmenu di kded
(`org.kde.kappmenu.showMenu`), con l'angolo in alto a sinistra in (x, y) nella finestra. Su Wayland
un'app non sa dov'è sullo schermo: lo chiede a KWin con un piccolo script (`org.kde.kwin.Scripting`)
che risponde via D-Bus. Il pulsante `N` di `controls` lo usa da sé per il menu di `Bar.AppMenu`,
esportato con `appmenu.ForWindow`; dove non funziona (fuori da Plasma) apre il menu di MyGO.

Si vedono le voci con `Click` o un sottomenu, e dei ruoli senza `Click` quelli che il pacchetto sa
fare da sé: esci, chiudi, riduci a icona, schermo intero (i ruoli di modifica agiscono sulle pagine
web, che una finestra nativa non ha). Le voci spuntabili e quelle a scelta si comportano come nei menu
di GTK. `CHIYUKI_APPMENU_DEBUG=1` scrive dove è stato pubblicato il menu.

### kiriGO: `kirigo` (prova)

Uno strato simil-Kirigami sopra `ui` di MyGO, con i nomi di Kirigami dove vogliono dire la stessa cosa:

- `App`: la `ApplicationWindow`, in una finestra senza cornice. Ha un cassetto globale (`Drawer`), che da
  larga è una barra laterale e da stretta si apre sopra il contenuto dal pulsante menu, e una fila di
  pagine (`Pages`, il `PageRow`): da larga mostra affiancate tutte le pagine che ci stanno, in colonne
  di 20 unità, da stretta solo l'ultima, con il pulsante indietro.
- `Page`: titolo, azioni nell'intestazione (icone dal tema) e contenuto che scorre; `Bare` dà al
  contenuto tutta la colonna, senza scorrimento né margini (un terminale, una mappa).
- `Action`, oltre a testo, icona, `Checked` e `Do`: `SVG` (un logo nei suoi colori al posto
  dell'icona), `Subtitle` (una seconda riga nel cassetto), `Menu` (il menu della voce col clic destro,
  o il menu del pulsante dell'intestazione se l'azione non ha `Do`), `Heading` (il titolo di una
  sezione del cassetto, con un pulsante se ha icona e `Do`) e `Key` (per le voci che si spostano).
- `Sidebar`: con `Collapsible` la barra laterale si riduce alle icone (`Toggle`), con il pulsante in
  fondo o, con `NoToggle`, da un pulsante dell'app; `KeepButtons` tiene da ridotta i pulsanti della
  finestra del lato sinistro (il menu della finestra di KWin) accanto all'`Header` dell'app. Da
  ridotta le voci restano alte come da aperta e i titoli delle sezioni restano, centrati.
  In cima ci possono stare un logo (`Logo`, nel colore dell'accento, o `LogoIcons`, icone del tema
  nei loro colori; `LogoSize`) con `Title` e `Subtitle` accanto. Il pulsante che riduce e allarga
  sta dove dice `ToggleAt`: in fondo (`ToggleFooter`, il predefinito), nell'intestazione
  (`ToggleHeader`), sul logo (`ToggleLogo`) o da nessuna parte (`ToggleNone`, l'app chiama
  `Toggle`). `OnToggle(collapsed)` viene chiamato dopo ogni cambio, anche da `Toggle`, per salvare
  la scelta; `CollapseLabel` ed `ExpandLabel` sono i suggerimenti del pulsante (vuoti: in italiano),
  `ToggleIcon` la sua icona dove il tema non ha `sidebar-collapse` e `sidebar-expand`.
- `Page.Width` (in unità, come `ColumnWidth`): la larghezza dell'ultima pagina quando ha colonne prima,
  e la colonna subito prima prende il resto (almeno `ColumnWidth`), come un elenco col suo dettaglio;
  se non c'è posto l'ultima si stringe fino a `MinWidth` (20), poi resta da sola. Con `Resizable` ha
  una maniglia sul bordo sinistro: trascinandola cambia `Width`, il doppio clic la riporta a quella di
  partenza e `OnResize(width)` la riceve a fine trascinamento, perché l'app la salvi.
- `Page.Closable`: la chiusura standard delle viste laterali, un pulsante `window-close` in fondo alle
  azioni della pagina, «Chiudi vista laterale» («Close side view» dove l'app, scritta anche in
  inglese, lo mostra; `CloseLabel` per un altro testo). Toglie la pagina e quelle dopo e chiama
  `OnClose`, perché l'app pulisca il suo stato. Non c'è sulla prima pagina né a finestra stretta, dove
  basta la freccia indietro.
- `App.Settings` (`*Settings`): le impostazioni, uguali in tutte le app kiriGO. In fondo alla barra
  laterale c'è la voce «Impostazioni & info» (`Label` e `Icon` la cambiano; da ridotta l'icona sola),
  che apre una finestra a parte, kiriGO anche lei, nello stile e nei colori dell'app: le sezioni
  (`Sections`, ognuna `SettingsSection` con `Title`, `Icon`, `Content`) nella sua barra laterale e,
  in fondo, «Informazioni», la pagina dell'app (`About`: icona, nome, motto, versione, licenza,
  sito, riconoscimenti, a cui si aggiungono MyGO e libchiyuki). La finestra è una sola: aprirla di
  nuovo la porta davanti. Ricorda la sezione aperta e la sua misura, e si chiude con la finestra
  principale. Per il menu dell'app: `OpenSettings("")` («Impostazioni…», Ctrl+,) e
  `OpenSettings(kirigo.AboutKey)` («Informazioni su Nome»); poi `CloseSettings`, `SettingsOpen`,
  `OnClose`. `Sidebar.Bottom` sono altre voci in fondo alla barra laterale, sopra quella delle
  impostazioni. Con `NoSidebarEntry` la voce non c'è, e le impostazioni si aprono solo dal menu
  dell'app: per una barra laterale che serve solo a navigare.
- **Aspetto**, la sezione standard delle impostazioni, dopo la prima dell'app («Generale»), come in
  SiC-tty. **Stile**: «Sistema» rimette tutto come il sistema (stile, colori, pulsanti,
  trasparenza); Breeze, Darkly o Aurora sono gli stili di kiriGO, che partono con i colori di Breeze
  chiari o scuri come il sistema (`ColorScheme=breeze-auto`, `kde.SchemeBreezeAuto`; chiari fuori da
  Plasma). Poi lingua (se l'app è scritta in più lingue), **pulsanti della finestra** (Sistema o
  Personalizzato, con S, M, L, XL), trasparenza e **colori** (Sistema o Personalizzato): i pallini
  dello schema in uso e, personalizzati, la galleria degli schemi pronti, di quelli KDE installati e
  di quello importato con «Importa uno schema…» (un file `.colors`). Le scelte vanno nel gruppo
  dell'app di `chiyukiappsrc` (`Style`, `Language`, `Scale`, `Transparency`, `ColorScheme`);
  «Sistema» toglie la chiave. Dove Chiyuki MakeUp ha scelto per tutte le app (`[General]`), la prima
  scelta si chiama «Chiyuki MakeUp» e la nota dice cosa ha scelto. `Settings.Appearance` aggiunge le righe
  dell'app sotto quelle standard (i colori di un terminale), `NoAppearance` la toglie;
  `AppearanceKey` la apre da `OpenSettings`.
- `App.StandardMenu(MenuItems{File, Edit, View, Help})`: il menu di ogni app kiriGO, con le voci
  dell'app per prime: File con «Impostazioni…» (Ctrl+,) ed «Esci» (Ctrl+Q), Visualizza con «Riduci o
  estendi la barra laterale» (Ctrl+B) e «Schermo intero» (F11), Aiuto con «Informazioni su Nome».
- Componenti per le impostazioni e le pagine: `Form.Setting(etichetta, descrizione, controllo)`, la
  riga con la descrizione sotto; `Segmented`, la scelta fra poche voci; `FolderField`, una cartella
  scelta con il selettore del sistema invece di un campo da scrivere; `TaskCard`, un'operazione
  lunga con la rotella, l'avanzamento e «Annulla»; `App.Ask(Confirm{…})`, la domanda prima di
  un'azione che non si annulla, con «Indietro» e il pulsante dell'azione; `App.Notify` e
  `App.NotifyError`, gli avvisi a comparsa.
- La barra laterale riducibile si ricorda da sola se era ridotta (`[App][id] SidebarCollapsed` in
  `chiyukiappsrc`); `Sidebar.NoRemember` lascia la cosa all'app.
- Regola per le app: niente colori, caratteri, spaziature o raggi scritti a mano, e niente MyGO
  diretto dove kiriGO ha già il pezzo: `Palette`, `Units`, `Style` e i componenti qui sopra.
- `App.Tabs` (`*TabBar`): la barra delle schede sotto l'intestazione della vista principale, la prima
  pagina della fila, larga quanto lei; le pagine accanto non ce l'hanno. Intestazione e schede sono
  una barra sola (stesso colore e opacità, la riga di separazione sotto le schede), la scheda scelta
  ha il colore della pagina e sembra attaccata a lei. Ogni `Tab` ha `Title`, `Icon`, `Key` e `Pinned`
  (niente ✕, resta davanti); `TabBar` ha `Active`, `OnNew` (il pulsante «+»), `OnClose`, `OnSelect`,
  `OnMove` (riordino trascinando una scheda), `MaxWidth` e `MinWidth` (220 e 72 DIP: sotto, la riga
  scorre e la scheda scelta resta in vista), e i metodi `Select`, `Next`, `Prev`, `Close` (sceglie la
  vicina; l'ultima scheda non si chiude) e `Move`. kiriGO disegna solo la barra: cosa mostra ogni
  scheda lo tiene l'app, per indice. Le scorciatoie (Ctrl+T, Ctrl+W, Ctrl+Tab, Ctrl+Maiusc+Tab) le
  mette l'app nel suo menu, chiamando i metodi. Il clic centrale non chiude la scheda: MyGO non lo
  dà. `Units.TabBarHeight` è l'altezza (36).
- `Page.Background`: lo sfondo della pagina, che la sua intestazione condivide (un terminale e la sua
  barra, una superficie sola); `App.Opacity` è l'opacità delle pagine nello stile.
- `App.Frame` gira all'inizio di ogni fotogramma, per aggiornare cassetto e pagine; `App.Overlay`
  disegna sopra tutta la finestra, come i dialoghi dell'app.
- Colori dallo schema di Plasma (`Palette`, e un `ui.Theme` per i widget di MyGO), icone dal tema,
  forme da uno stile (`Style`): `Breeze`, quello di Plasma 6, con angoli di 5 px, contorni
  sottili e l'accento traslucido con il suo bordo per la riga scelta e sotto il puntatore; oppure
  `Darkly`, con le opzioni di `darklyrc` (`kde.Settings.Darkly`): gli angoli di `CornerRadius`, la
  riga scelta piena dell'accento, colorazioni senza contorno, schede con l'ombra e l'opacità della
  barra laterale, delle pagine e delle intestazioni (`DolphinSidebarOpacity`, `DolphinViewOpacity`,
  `ToolBarOpacity`). Sotto il 100% la finestra diventa traslucida e KWin la sfoca dietro
  (`glass`); dove KWin non sfoca, l'opacità non scende sotto il 90%. La traslucenza vale dalla
  prossima apertura della finestra: una finestra aperta opaca resta opaca; oppure `Aurora`, l'aspetto
  Aurora di Breeze NG con le opzioni di `breezengrc` (`kde.Settings.BreezeNG`): vetro senza contorni
  né linee di separazione, velature bianche come faccia di pulsanti e schede, angoli di 9 px,
  l'accento di Breeze NG (più saturo, a luminosità fissa) come lastra chiara della riga scelta (o
  pieno con il testo bianco, `AuroraFullSelection`), e due luci negli angoli in alto, l'accento e la
  tinta accanto (`AuroraAccentRight` le scambia, `AuroraLights`, `AuroraAccentStrength`,
  `AuroraSecondStrength` ne danno la forza). Corpo e barra laterale sono traslucidi come in Breeze NG:
  60% e 50% sullo schema scuro, 40% su quello chiaro (`AuroraBodyOpacity`, `AuroraSidebarOpacity`;
  Aurora Airy, `AuroraAiry`, toglie 22 punti al corpo sullo schema scuro). Le luci sono gradienti
  lineari dagli angoli (MyGO non ha quelli radiali) e si vedono solo dove la finestra è traslucida;
  niente grana né alone di focus a più anelli. Soft e Glass di Breeze NG non ci sono: con quelle
  varianti si usa Breeze. Lo stile
  è `App.Style` se l'app lo dà, se no `Style=` di `chiyukiappsrc`, se no quello simile a quello che
  Plasma usa per le applicazioni (`widgetStyle` di `kdeglobals`): Darkly per Darkly, Aurora per Breeze
  NG nella variante Aurora; se no Breeze;
  pulsanti della finestra di `controls` nelle intestazioni ai due lati.
- `App.Menu`: il menu dell'app, nel menu globale di Plasma (`appmenu`), nel pulsante del menu
  dell'applicazione dell'intestazione (`N` nella disposizione di KWin, che apre il menu standard di
  KDE) e, dove la disposizione non ha
  quel pulsante, in un pulsante menu nell'intestazione dell'ultima pagina. Le scorciatoie funzionano
  anche con il menu nascosto. Con `App.MenuAtStart`, a finestra larga, il pulsante del menu sta
  all'inizio dell'intestazione della prima pagina, in alto a sinistra accanto alla barra laterale,
  anche se la disposizione di KWin ha la `N` (che `Bar.NoAppMenuButton` toglie dai pulsanti della
  finestra); con `Sidebar.ToggleAt: ToggleHeader` in alto a sinistra della barra laterale resta il
  pulsante che la riduce. Dalla v0.5.10 è il comportamento predefinito (`MenuAtEnd` torna al vecchio); con `App.MenuAlwaysAtStart` il pulsante del menu è **sempre** il primo
  dell'intestazione della vista principale (la prima pagina mostrata): a finestra larga o stretta,
  con la barra laterale aperta, ridotta o chiusa, prima della freccia indietro; mai fra i pulsanti
  della finestra (`N`) né nella barra laterale. A finestra stretta il pulsante del cassetto viene
  dopo, con l'icona `sidebar-expand` e il testo «Mostra la barra laterale», per non avere due
  pulsanti con le stesse tre righe.
- Componenti: `Card`, `Heading`, `InlineMessage`, `PlaceholderMessage`, `FormLayout` (etichette a
  destra accanto ai campi da larga, sopra da stretta), `Units`.

```sh
go run ./examples/kirigo    # demo: gemme, impostazioni, informazioni, con un menu File/Visualizza/Aiuto
```

## Chiyuki MakeUp (`cmd/chiyuki-makeup`, era kiriGO-cfg)

L'editor delle preferenze comuni delle app libchiyuki (`chiyukiappsrc`): mostra nel cassetto «Tutte le
app» (`[General]`), un'app per ogni gruppo e «Aggiungi app…», che trova da solo le app Chiyuki del
menu (i programmi Go costruiti con libchiyuki, dalle informazioni di build che Go scrive
nell'eseguibile), cerca fra le altre app del menu per nome, o prende un identificativo scritto a
mano; l'identificativo è il nome del `.desktop`, che nelle app Chiyuki è il loro `AppID`. Ogni pagina ha le scelte divise per
sezione (Aspetto, Icone, Pulsanti della finestra, Menu): la prima voce di ognuna è quello che si
eredita e da dove («Eredita: Darkly (da Tutte le app)», «Come in KDE»). Per i pulsanti si scelgono
«Personalizzati» e si scrivono le lettere di KWin, controllate. «Anteprima» mostra una scheda nello
stile scelto e una barra del titolo con i pulsanti; «Il file» mostra le scelte come stanno nel file.

**Le scelte si salvano subito** (Stile, Trasparenza, Grandezza dei pulsanti, Icone, Colori delle
icone, Menu globale; nessuna chiave per «Eredita»), con `kde.WritePref`: le app aperte le seguono al
loro frame dopo, e nella loro sezione Aspetto la prima scelta diventa «Chiyuki MakeUp», con la nota
«Gestito da Chiyuki MakeUp, per tutte le app Chiyuki: …». Sotto la Trasparenza la voce dice quella in
uso in Chiyuki MakeUp e da dove viene, e «vale dal prossimo avvio» dove una finestra nata opaca deve
tornare traslucida. Le lettere dei pulsanti della finestra, per ora, restano in memoria: lì un valore
vuoto («nessuno») non è una chiave tolta. Gli stili disponibili vengono da
`kirigo.Styles`; Chiyuki compare come «in arrivo» finché kiriGO non lo ha. Il suo AppID, e quindi il
suo gruppo in `chiyukiappsrc`, è `chiyuki-makeup`.

```sh
go run ./cmd/chiyuki-makeup
cmd/chiyuki-makeup/install.sh             # programma, menu e icona in ~/.local
cmd/chiyuki-makeup/install.sh --uninstall
```

L'icona (i cursori di Impostazioni di sistema, stilizzati, con un luccichio) viene da Chiyuki Look &
Feel, `icons/chiyuki-makeup`; `install.sh` la mette nel tema hicolor come PNG, perché Qt SVG non
disegna la maschera e il filtro dell'SVG.

## Impostazioni Chiyuki (`cmd/chiyuki-settings`, in costruzione)

L'app che riunisce le impostazioni dell'aspetto Chiyuki, come fanno darkly-settings e klassy-settings
per i loro. È fatta con kiriGO, nel suo stile (`[App][chiyuki-settings]` di `chiyukiappsrc`, se no
quello di Plasma). La barra laterale ha due sezioni, Chiyuki e Plasma, e si riduce alle icone dal
pulsante in fondo o con Ctrl+B (Visualizza → Riduci la barra laterale), tenendo i pulsanti della
finestra. Sotto ogni voce c'è lo stato: lo stile kiriGO in uso, oppure se il modulo è in uso, non in
uso o non installato. Ci sono una pagina per ognuno di questi:

- **App Chiyuki**: `chiyukiappsrc`, prima `[General]` e poi il gruppo di ogni app. Per ora la pagina mostra
  solo i valori; la modifica arriverà dopo;
- **Stile delle applicazioni** e **Decorazione delle finestre**: sono moduli Qt (KCM), che una finestra
  MyGO non può contenere, quindi il pulsante della pagina li apre in una finestra a parte con
  `kcmshell6`. La pagina dice se il modulo manca e se Plasma usa un altro stile o un'altra
  decorazione. I nomi dei moduli (`kstyle_config/chiyukistyleconfig`,
  `org.kde.kdecoration3.kcm/mygoterialdecoration_kcm`) stanno tutti in `modules.go`.

Il nome si traduce: i testi stanno in `locales/en.json` e `locales/it.json` (cataloghi di MyGO) e nel
file `chiyuki-settings.desktop`.

L'icona è la gemma SiC di Chiyuki Look & Feel (`icons/chiyuki-settings`). Sopra c'è l'ingranaggio di
KDE, che qui è un disco del freno spesso, forato e con denti fitti e corti. Sopra il disco c'è la
C di Chiyuki, che fa da pinza: è alla MuseoModerno ma bassa e lunga, con un arco di 80° che ha lo
stesso centro del disco e due bracci dritti che vanno verso il centro, con le punte arrotondate
su un cerchio che ha anch'esso il centro del disco. In `icons/` ci sono una copia dell'SVG e il PNG a 256 px, che
l'app usa come icona della finestra. Per il file `.desktop` (`Icon=chiyuki-settings`) va installata
nel tema `hicolor`.

```sh
go run ./cmd/chiyuki-settings
```

Per averla nel menu delle applicazioni (tra le Impostazioni), `install.sh` compila il programma in
`~/.local/bin`, mette il launcher in `~/.local/share/applications` e l'icona nel tema `hicolor`,
come PNG da 16 a 512 px, poi aggiorna la cache del menu di KDE (`kbuildsycoca6`). Con `PREFIX` si
installa altrove; `--uninstall` toglie tutto.

```sh
cmd/chiyuki-settings/install.sh
```

## Schemi colore dell'app

Di base le app libchiyuki hanno lo schema colori di Plasma (`kdeglobals`). Un'app può sceglierne un
altro, e anche l'utente, per tutte le app Chiyuki o per una sola. In ordine, vince:

1. lo schema scelto dall'app, con `kde.SetScheme(&s)` (dalle sue impostazioni);
2. quello scelto dall'utente per l'app in `~/.config/chiyukiappsrc`, `[App][id]` `ColorScheme=`
   (`id` è `kirigo.App.AppID`, o `Bar.AppID`; `kde.SetAppID` lo dice prima della prima finestra);
3. quello scelto dall'utente per tutte le app Chiyuki, `[General]` `ColorScheme=`: è ciò che scrive
   un'app di impostazioni comune, come Chiyuki MakeUp (`cmd/chiyuki-makeup`);
4. quello di Plasma (Breeze fuori da Plasma).

```ini
[General]
ColorScheme=nord

[App][fatturas-actor]
ColorScheme=plasma
```

`ColorScheme` è l'ID di uno schema pronto (`nord`), il nome di uno schema KDE installato in
`color-schemes` (`BreezeDark`), il percorso di un file `.colors`, oppure `plasma` per lo schema di
Plasma anche dove `[General]` ne sceglie un altro.

```go
s, _ := kde.SchemeByID("rose-pine")
kde.SetScheme(&s) // da qualsiasi goroutine; poi Window.Invalidate()
kde.SetScheme(nil) // di nuovo la scelta dell'utente, o Plasma
```

Con uno schema scelto, `kde.Current()` ha quello schema in `Scheme`, la sua selezione come accento
(`HasAccent`) e il suo nome in `ColorScheme`; `SchemeFrom` dice da dove viene (`kde.FromApp`,
`kde.FromPrefs`, `kde.FromPlasma`). Lo seguono `plasma`, gli stili di kiriGO (Breeze, Darkly,
Aurora) e kiriGO, senza altro. Vale anche su Windows, sopra la copia dell'aspetto che l'app incorpora.

Gli schemi pronti (`kde.Schemes()`, `kde.SchemeByID`), con ID stabili: `breeze`, `breeze-dark` (i
valori di KDE), `nord`, `nord-light`, `gruvbox-dark`, `gruvbox-light`, `rose-pine`, `rose-pine-moon`,
`rose-pine-dawn`, `catppuccin-mocha`, `catppuccin-latte`, `dracula`, `tokyonight`, `solarized-dark`,
`solarized-light`, `one-half-dark`, `one-half-light`. Sono gli stessi temi che SiC-tty offre per il
terminale: i colori vengono dalle palette di iTerm2-Color-Schemes (MIT) come Ghostty le ha, copiate
in `kde/schemes_table.go`, e la vista è lo sfondo del terminale, la finestra un poco più scura (o
più chiara nei temi chiari) nella stessa tinta, l'accento il più vivo fra blu e magenta, errori,
successi, avvisi e link i suoi rosso, verde, giallo e blu. Ogni testo è controllato perché si legga
(contrasto WCAG di almeno 4,5, e 3 per il testo secondario e i colori di stato). I nomi
(`NamedScheme.Name`) sono quelli originali: un'app che li mostra in italiano li traduce dall'ID.

`kde.InstalledSchemes()` elenca gli schemi KDE installati, per una pagina di impostazioni;
`kde.ParseScheme(data)` legge un file `.colors` (i gruppi `Colors:*` di `kdeglobals`), per uno
schema che un'app incorpora; `kde.Contrast(a, b)` è il contrasto WCAG di due colori.

## Trasparenza delle finestre

Le finestre kiriGO sono traslucide dove lo stile lo è (Aurora, Darkly e Breeze NG con le loro
opacità), con la sfocatura di KWin dietro. La trasparenza si sceglie a parte dallo stile, che tiene
le sue forme: "di sistema" (come prima) o "opaca". In ordine, vince:

1. quella scelta dall'app, con `kde.SetTransparency(kde.TransparencyOpaque)` (dalle sue
   impostazioni); `kde.TransparencyUnset` torna alla scelta dell'utente;
2. quella scelta dall'utente per l'app in `chiyukiappsrc`, `[App][id]` `Transparency=`;
3. quella per tutte le app Chiyuki, `[General]` `Transparency=`;
4. quella del sistema, cioè dello stile.

```ini
[General]
Transparency=opaque
```

I valori sono `system` e `opaque`. Opaca: tutte le superfici sono piene (opacità 1), le luci dello
stile sono spente e la finestra non chiede la sfocatura a KWin, dal frame dopo. Una finestra che
nasce con la scelta già opaca nasce opaca. Su Windows, dove Aurora non ha sfocatura e le superfici
restavano almeno al 90%, Opaca le fa piene.

Tornando a "di sistema", una finestra nata opaca resta opaca fino al prossimo avvio: la sua
superficie non ha trasparenza da ridare (GTK la sceglie quando crea la finestra).
`kirigo.App.NeedsRestartForTransparency()` lo dice, perché l'app scriva "vale dal prossimo avvio".
`kde.Current().Transparency` è quella in uso, `TransparencyFrom` da dove viene (`kde.FromApp`,
`kde.FromPrefs`, `kde.FromSystem`). Chiyuki MakeUp scrive la scelta dell'utente in `chiyukiappsrc`
con `kde.WritePref(gruppo, chiave, valore)`, che cambia solo quella riga (o la toglie con valore
vuoto), tiene le altre chiavi, l'ordine dei gruppi e i commenti, scrive il file in modo atomico e
chiama `kde.Refresh`. Il tipo `kde.Transparency` lascia posto a una terza scelta più
avanti, un'opacità a piacere.

## Usarla in un'app

```sh
go get github.com/Kasull-454/libchiyuki@v0.5.10
```

`go mod vendor` la scarica come ogni altro modulo, quindi gli archivi delle dipendenze per COPR la
includono e chi compila dai sorgenti non ha bisogno di altro.

Per lavorare su libchiyuki e su un'app insieme, senza pubblicare a ogni modifica, un `go.work` non
versionato nella cartella dell'app usa la copia locale al posto della versione nel `go.mod`:

```sh
go work init . ../../libchiyuki   # da app/; aggiungi go.work e go.work.sum al .gitignore
```

Per pubblicare una nuova versione: commit, `git tag vX.Y.Z`, `git push --tags`, poi
`go get github.com/Kasull-454/libchiyuki@vX.Y.Z` nelle app.

**Dipendenze a runtime.** libchiyuki apre con purego, senza cgo, `libgtk-3`, `libgdk-3` e
`libgobject-2.0` (che MyGO usa già) e `libwayland-client` (per il menu globale su Wayland, che GTK 3
richiede comunque). RPM non vede le librerie aperte così: se uno spec vuole dichiararle, vanno scritte a
mano. Il menu globale ha bisogno del modulo appmenu di kded (`plasma-workspace`); senza, il pulsante
del menu apre quello di MyGO.

## Note di versione

### v0.5.10

- kiriGO fa da solo quello che ogni app rifaceva a mano:
  - la sezione **Aspetto** delle impostazioni: stile (Sistema o uno di kiriGO, con i colori di Breeze
    come il sistema), lingua, pulsanti della finestra, trasparenza e colori con i pallini, la
    galleria degli schemi e «Importa uno schema…»; quello che sceglie Chiyuki MakeUp per tutte le app
    appare come «Chiyuki MakeUp» (`AppearanceKey`, `Settings.Appearance`, `NoAppearance`);
  - il menu standard (`App.StandardMenu`, `MenuItems`);
  - il menu dell'app sempre primo nell'intestazione della vista principale, ora di serie
    (`MenuAtEnd` per il vecchio posto);
  - la barra laterale ridotta che si ricorda (`Sidebar.NoRemember` per non farlo).
- `kde.SchemeBreezeAuto` (`ColorScheme=breeze-auto`): Breeze chiaro o scuro come il sistema.
- Chiyuki MakeUp salva subito tutte le scelte con le opzioni, non più solo la Trasparenza.
- Chiyuki MakeUp: «Aggiungi app…» trova da solo le app Chiyuki del menu e cerca fra le altre.
- Componenti nuovi: `Form.Setting`, `Segmented`, `FolderField`, `TaskCard` e `Task`, `App.Ask` e
  `Confirm`, `App.Notify` e `App.NotifyError`.
- **Da controllare nelle app** che passano alla v0.5.10:
  - a finestra stretta il pulsante del cassetto ha l'icona `sidebar-expand` se l'app ha un menu;
  - le impostazioni hanno una sezione Aspetto in più;
  - chi salvava da sé la barra ridotta con `OnToggle` può toglierlo, o mettere `NoRemember`.

### v0.5.9

- kiriGO: `App.MenuAlwaysAtStart`, il menu dell'app sempre primo nell'intestazione della vista
  principale, anche a finestra stretta; `Settings.NoSidebarEntry`, le impostazioni senza la voce
  nella barra laterale. Chiesti da KurokamiFin.

### v0.5.8

- Le intestazioni trascinano di nuovo la finestra (e il doppio clic la massimizza): dalla v0.3.0 il
  clic destro per il menu della finestra di KWin le faceva prendere i clic, e MyGO non sposta la
  finestra da un elemento che li prende. Ora il clic destro passa da `ContextMenu`, che non li
  prende. In kiriGO si trascina anche dallo spazio libero della barra delle schede e dal centro
  dell'intestazione (`HeaderCenter`).

### v0.5.7

- kiriGO: `App.Settings`, le impostazioni standard: «Impostazioni & info» in fondo alla barra
  laterale, una finestra a parte con le sezioni e «Informazioni» in fondo (`Settings`,
  `SettingsSection`, `About`, `Credit`, `OpenSettings`, `AboutKey`, `CloseSettings`,
  `SettingsOpen`); `Sidebar.Bottom`, voci in fondo alla barra laterale. In `examples/kirigo` le
  impostazioni e le informazioni sono passate lì.

### v0.5.6

- kiriGO: `App.Tabs`, la barra delle schede sotto l'intestazione della vista principale (`Tab`,
  `TabBar`, `Units.TabBarHeight`), una barra sola con l'intestazione in ogni stile; in
  `examples/kirigo` le gemme hanno le schede.

### v0.5.5

- kiriGO: chiudere una pagina `Resizable` non manda più in panic l'app (la maniglia leggeva il suo
  elemento mentre la pagina usciva).

### v0.5.4

- kiriGO: `Page.Width` e `MinWidth`, la larghezza dell'ultima pagina con la colonna prima che prende il
  resto; `Page.Resizable` e `OnResize`, la maniglia per ridimensionarla.
- kiriGO: `Page.Closable`, `OnClose` e `CloseLabel`, il pulsante «Chiudi vista laterale».
- kiriGO: `App.MenuAtStart`, il menu dell'app in alto a sinistra delle pagine; in `controls`
  `Bar.NoAppMenuButton`, la barra senza la `N`.

### v0.5.3

- `kde.WritePref(gruppo, chiave, valore)`: cambia una riga di `chiyukiappsrc` (o la toglie con valore
  vuoto), tiene il resto del file, scrive in modo atomico e chiama `kde.Refresh`.
- Chiyuki MakeUp (`cmd/chiyuki-makeup`, era `cmd/kirigo-cfg`): la Trasparenza si salva subito, con
  `install.sh`, launcher e icona. kiriGO: `Sidebar.LogoImage`, il logo da un'immagine; `Page.Leading`,
  azioni prima del titolo, e `Action.Checked` per i pulsanti accesi dell'intestazione.
- `glass` e `frame` più snelli, sopra `internal/gtk` e `internal/wl`; `frame` solo su Linux amd64 e
  arm64.

### v0.5.2

- Trasparenza delle finestre kiriGO, a parte dallo stile: `kde.SetTransparency` per quella scelta
  dall'app, `Transparency=` in `chiyukiappsrc` per quella scelta dall'utente (per tutte le app o per
  una), `kde.Settings.Transparency` e `TransparencyFrom`, `kde.Prefs.Transparency`,
  `kde.ParseTransparency`; in kiriGO `Style.Opaque` e `App.NeedsRestartForTransparency`.

### v0.5.1

- Schemi colore dell'app: `kde.SetScheme` per lo schema scelto da un'app, `ColorScheme` in
  `chiyukiappsrc` per quello scelto dall'utente (per tutte le app o per una), gli schemi pronti
  (`kde.Schemes`, `kde.SchemeByID`), `kde.InstalledSchemes`, `kde.ParseScheme`, `kde.Contrast`.
- `kde.Settings.SchemeFrom`, `kde.Scheme.Name`, `kde.Prefs.ColorScheme`, `kde.SetAppID`; `controls`
  dice a `kde` l'ID dell'app alla prima finestra.

### v0.5.0

- kiriGO: logo, titolo e sottotitolo della barra laterale (`Sidebar.Logo`, `LogoIcons`, `Title`,
  `Subtitle`), posto del pulsante che la riduce (`ToggleAt`), `OnToggle` per salvare la scelta.

### v0.4.0

- kiriGO: barra laterale riducibile alle icone, centro dell'intestazione (`HeaderCenter`), pagine
  senza margini (`Page.Bare`), cassetto con sottotitoli e titoli di sezione, `Frame` e `Overlay`.

### v0.3.0

- controls: niente pulsante del menu della finestra (`M`), che si apre con il clic destro sulla barra
  del titolo; `Bar.Header`. kiriGO: stile Aurora, da Breeze NG.

### v0.2.0 – v0.2.2

- `frame` e `look`, le finestre e l'aspetto comuni alle app Chiyuki; kiriGO (era `kiri`) e
  Impostazioni Chiyuki; le preferenze comuni in `chiyukiappsrc` (prima `chiyukirc`); stili Breeze e
  Darkly; `glass`, le finestre sfocate da KWin; kiriGO-cfg (oggi Chiyuki MakeUp).

### v0.1.0

- Prima versione: `kde`, `controls` con le icone dal tema, `appmenu` (menu globale), `plasma`.

## Test

```sh
go test ./...
SNAP_OUT=/tmp/snap go test -run Snapshots ./controls ./kirigo   # PNG di pulsanti, temi di icone e kiriGO
```

## Licenza

MIT, come MyGO. Vedi [LICENSE](LICENSE).
