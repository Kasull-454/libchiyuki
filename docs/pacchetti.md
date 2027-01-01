# I pacchetti, file per file

Per ogni pacchetto: a cosa serve, cosa c'è in ogni file, e dove si mette mano per le modifiche più
probabili. Le opzioni per chi usa la libreria sono nel [README](../README.md); qui c'è come sono fatte.

---

## `kde`: leggere KDE

Non importa MyGO: solo file di testo, `os` e qualche comando (`qdbus`). Tutto quello che il resto della
libreria sa di Plasma passa da qui.

| File | Cosa fa |
|---|---|
| `kconfig.go` | Legge i file KConfig (kwinrc, kdeglobals…) con la loro cascata: `XDG_CONFIG_DIRS` sotto, `XDG_CONFIG_HOME` sopra, chiavi bloccate con `[$i]`. `ReadConfig(nome)` e `Config.Get(gruppo, chiave)`. |
| `settings.go` | `Settings`, la fotografia di tutto quello che le app seguono. `Read()` la costruisce; `Current()` la tiene in cache e rilegge solo se cambia un file di `watched`; `Refresh()` forza la rilettura; `Watch()` chiama una funzione quando cambia. |
| `layout.go` | I pulsanti della finestra: `Button` (le lettere di KWin: M, N, S, H, I, A, X, F, B, L, `_`), `Layout`, `ParseButtons`, `readLayout` da kwinrc. `ChiyukiLayout` vale fuori da Plasma. |
| `chiyukiappsrc.go` | Le scelte comuni alle app (`Prefs`): legge `[General]` e `[App][id]` come "strati" (`prefsLayer`) e li sovrappone (`over`). `Settings.Prefs(id)` dà le scelte di un'app. |
| `writepref.go` | `WritePref(gruppo, chiave, valore)`: cambia una riga di chiyukiappsrc senza toccare il resto, con una scrittura atomica (file temporaneo e rinomina), poi `Refresh`. |
| `scheme.go` | `Scheme`, i colori di uno schema (finestra, vista, intestazione, selezione, testi, positivo/neutro/negativo…), letti dai gruppi `[Colors:*]`. `BreezeLight`, `BreezeDark`. |
| `appscheme.go` | Lo schema scelto dall'app o dall'utente: `SetScheme`, `SetAppID`, `applyScheme` (la precedenza), `LookupScheme` (ID pronto, nome di uno schema KDE installato, o percorso di un `.colors`), `InstalledSchemes`, `ParseScheme`. |
| `schemes.go` | Gli schemi pronti (`Schemes()`, `SchemeByID`): Breeze e Breeze Dark, più quelli costruiti dai temi del terminale. `termScheme` trasforma 16 colori ANSI in uno schema KDE. |
| `schemes_table.go` | I colori dei temi del terminale, copiati da MyGO (che li prende da Ghostty / iTerm2-Color-Schemes, MIT). Non c'è un generatore: per aggiungerne uno si copia la riga a mano. |
| `colormath.go` | Matematica dei colori in OKLab: schiarire e scurire senza uscire dalla gamma (`shade`), mescolare (`mix`), contrasto WCAG (`Contrast`), testo leggibile su un colore (`readable`, `onColor`). |
| `transparency.go` | `Transparency` (di sistema / opaca), `ParseTransparency`, `SetTransparency`, `applyTransparency` (stessa precedenza dello schema). |
| `icons.go` | Cerca le icone nei temi secondo la specifica freedesktop: tema delle impostazioni, temi che eredita, poi hicolor. `LookupIcon(tema, nomi, dimensione, scala)`. |
| `kwin.go` | Le azioni di KWin sulla finestra attiva (menu della finestra, tieni sopra…) via `qdbus`: `InvokeKWin`. `NeedsKWin` dice se sotto Wayland servono per forza. |
| `darkly.go`, `breezeng.go` | Le opzioni degli stili Qt Darkly (darklyrc) e Breeze NG (breezengrc) che kiriGO imita. |
| `testdata/` | File di prova per i test (uno schema `.colors`). |

**Dove si tocca:**

- *Una chiave nuova in chiyukiappsrc* → `chiyukiappsrc.go`: campo in `Prefs`, in `prefsLayer`, lettura
  in `readLayer`, sovrapposizione in `over`. Poi chi la usa. La ricetta completa è in
  [Ricette](ricette.md#una-chiave-nuova-in-chiyukiappsrc).
- *Un file nuovo da seguire* → aggiungerlo a `watched` in `settings.go`, se no le modifiche non si
  vedono finché l'app non riparte.
- *Un campo nuovo in `Settings`* → aggiungerlo anche a `Equal`, se no `Watch` non se ne accorge.

---

## `plasma`: i colori come colori MyGO

Un file solo, `plasma.go`. `Palette` è lo schema di `kde` in `ui.Color` (Window, View, Header, Text,
MutedText, Accent, Positive, Neutral, Negative, Link…); `Palette.Theme()` costruisce un `ui.Theme`
per i widget di MyGO (pulsanti, campi, selettori). `Current()` e `CurrentTheme()` hanno una cache che
si rifà solo quando cambia `kde.Current()`. `Accent()` dice se Plasma ha un accento suo; `WithAccent`
lo mette in un tema qualunque.

kiriGO chiama `Palette` il tipo `plasma.Palette` (`type Palette = plasma.Palette` in
`kirigo/theme.go`): sono lo stesso tipo.

---

## `controls`: pulsanti della finestra e barra del titolo

| File | Cosa fa |
|---|---|
| `controls.go` | `Bar`: disegna i pulsanti (`Left`, `Right`), dice quanto spazio lasciare (`LeftPad`, `RightPad`), fa da barra del titolo (`TitleBar`: trascina, doppio clic massimizza, clic destro apre il menu della finestra di KWin), `Header` per una riga d'intestazione già pronta. `layout()` sceglie i pulsanti: quelli di KWin o di chiyukiappsrc, meno quelli nascosti o non supportati. `integrate()` gira alla prima finestra: `kde.SetAppID`, `kde.Watch` → `Invalidate`, `SetMenu`, menu globale. `Labels` con i testi in italiano e inglese. |
| `icons.go` | Le icone: quelle del tema (`ThemeIcon`, con cache) o quelle disegnate da Chiyuki. `themeNames` lega ogni icona ai nomi freedesktop da cercare (`window-close`, `window-maximize`…). |

**Dove si tocca:**

- *Un pulsante nuovo* → `Supported`, `button()` (cosa fa e che icona ha), le etichette in `Labels`.
- *Un comportamento nuovo della barra* → `TitleBar`.
- *Una cosa da fare una volta per finestra* → `integrate`.
- Il menu della finestra di KWin passa da `windowMenu`, una variabile così che i test possano
  sostituirla.

---

## `appmenu`: il menu globale

Fa quello che Qt fa per le app di Plasma.

| File | Cosa fa |
|---|---|
| `appmenu.go` | `Export(finestra, menu)` pubblica un `mygo.Menu` sul bus di sessione; `ForWindow` è la versione "una volta per finestra" che `controls` e kiriGO chiamano a ogni fotogramma. I ruoli senza `Click` (esci, chiudi, minimizza, schermo intero) li esegue il pacchetto (`perform`); le scorciatoie si traducono nel formato di dbusmenu (`shortcut`). |
| `dbusmenu.go` | Il server `com.canonical.dbusmenu` (godbus): `GetLayout`, `GetGroupProperties`, `Event`… Gli ID delle voci, le caselle e i gruppi radio. Le chiamate alle voci passano sul thread principale (`onMain`). |
| `attach_linux.go` | Dice a KWin dov'è il menu: su Wayland con il protocollo `org_kde_kwin_appmenu` (via `internal/wl`), su X11 con le proprietà `_KDE_NET_WM_APPMENU_*`. `CHIYUKI_APPMENU_DEBUG=1` stampa cosa succede. |
| `show_linux.go` | `ShowAt(x, y)`: apre il menu come lo apre il pulsante N di KWin, con il modulo appmenu di kded. Su Wayland la finestra non sa dov'è sullo schermo: lo chiede a KWin con uno script caricato via D-Bus (`script`, `kwinOrigin`), che risponde chiamando `Origin`. |
| `attach_other.go` | Le versioni vuote per gli altri sistemi. |

---

## `glass`: trasparenza e sfocatura

| File | Cosa fa |
|---|---|
| `glass.go` | `NewWindow`: una finestra trasparente, con la regione arrotondata da sfocare (`roundedRegion`, fatta di rettangoli). `Radius()` è 0 a finestra massimizzata o affiancata; `Blurred()` dice se KWin sfoca davvero; `SetBlurBehind` accende e spegne. |
| `glass_linux.go` | Lega la finestra GTK: classe CSS per l'ombra arrotondata, aggiornamento della regione a ogni cambio di dimensione; su X11 la proprietà `_KDE_NET_WM_BLUR_BEHIND_REGION`. `CHIYUKI_GLASS_DEBUG=1` stampa cosa succede. |
| `wayland_linux.go` | I protocolli Wayland: prima `ext_background_effect_manager_v1` (KWin 6.8 annuncia solo questo), poi `org_kde_kwin_blur` se c'è. |
| `glass_other.go` | Le versioni vuote per gli altri sistemi. |

La regione su Wayland va spostata dell'origine del contenuto (`gtk.ContentOrigin`), perché GTK mette
l'ombra fuori dal contenuto.

---

## `frame` e `look`: le finestre delle prime app

- `frame/frame.go`: `Style` (classe CSS, raggio, posizione del centro dell'intestazione), `Options`
  (finestra senza cornice su Linux, semafori di macOS), `TrackSquare` (angoli dritti a finestra
  massimizzata).
- `frame/frame_linux.go`: la finestra GTK arrotondata (`gtk.Style`, `gtk.Decorate`). Funziona solo su
  Linux amd64 e arm64, perché usa purego; altrove c'è `frame_other.go`.
- `look/look.go`: la tavolozza "dusk" di SiC-tty (`Palette`, `Build`, `For`), i lavaggi di colore
  (`LightWash`, `DarkWash`), il tema MyGO di una tavolozza (`Theme`).
- `look/elevation.go`: le superfici e i pulsanti (`Raised`, `Paned`, `Floating`, `Button`, `Toggle`,
  `IconButton`…), sul modello di kero (MIT).

Un'app con tavolozze sue incorpora `look.Palette` nel suo tipo: le funzioni accettano qualunque
`look.Colors`.

---

## `kirigo`: kiriGO

| File | Cosa fa |
|---|---|
| `app.go` | Il cuore. `Action`, `Page`, `PageContext`, `PageStack` (Push, Pop, PopTo, PushAfter, ReplaceAll), `App` con i suoi campi. `NewWindow` (vetro se lo stile è traslucido), `View` (il fotogramma), `header`, `column` (una pagina con intestazione e contenuto), `actions`, `appMenuButton`, `iconButton`, `drawer`, l'`overlayDrawer` a finestra stretta. Testi "Chiudi vista laterale" e lingua (`closeLabel`, `english`). |
| `row.go` | `rowLayout`: quante pagine stanno affiancate e quanto è larga l'ultima (`Page.Width`, `MinWidth`). `resizeHandle`: la maniglia di `Page.Resizable`. |
| `appearance.go` | La sezione Aspetto delle impostazioni (`appearancePage`): lingua, pulsanti, trasparenza, colori con la galleria (`schemeGallery`, `schemeTile`). `pref` e `setPref` leggono e scrivono il gruppo dell'app di chiyukiappsrc. |
| `menu.go` | `StandardMenu` e `MenuItems`: il menu di ogni app, con le voci standard dopo quelle dell'app. |
| `widgets.go` | `Notify`/`NotifyError` (avvisi, con una coda che `View` svuota), `Ask`/`Confirm` (la domanda, in un `ui.Modal`), `TaskCard`/`Task`, `FolderField`. |
| `settings.go` | `Settings`, `SettingsSection`, `About`, `Credit`: la finestra Impostazioni standard. `OpenSettings` crea la sua `App` kiriGO (`settingsApp`) e la finestra (`newSettingsWindow`, che i test sostituiscono); `syncSettings` a ogni fotogramma accende la sezione scelta e mette «Informazioni» in `Sidebar.Bottom`; `aboutPage` è la pagina Informazioni. |
| `tabs.go` | `Tab` e `TabBar` (Select, Next, Prev, Close, Move) e `tabBar`, che li disegna sotto l'intestazione della prima pagina. La barra è fatta a pezzi nel colore dell'intestazione (`lined`) attorno alla scheda scelta, che resta senza colore e mostra quello della pagina. La larghezza delle schede si calcola dalla riga del fotogramma prima, perché una riga che scorre non restringe quello che contiene. |
| `sidebar.go` | `Sidebar`: logo, titolo, pulsante per ridurla (`ToggleAt`: in fondo, in cima, sul logo, nessuno), larghezza da ridotta, `headerCenter`. |
| `style.go` | `Style`: raggi, opacità, colori dei bordi, luci, come si dipingono hover e selezione. `Breeze`, `Darkly(…)`, `Styles` (la mappa nome → stile), `StyleFor` (quello di chiyukiappsrc o di Plasma), `Style.Theme` (il tema MyGO nello stile). |
| `style_aurora.go` | Lo stile Aurora (da Breeze NG): vetro, velature, luci negli angoli. |
| `transparency.go` | La trasparenza scelta sopra lo stile: `Opaque`, `CurrentStyle` (in `app.go`) la applica, `syncBlur`, `NeedsRestartForTransparency`. |
| `theme.go` | `Units` (GridUnit 18, spaziature, altezza dell'intestazione, icone), `Icon(nome, dimensione)`. |
| `components.go` | `Card`, `Heading`, `InlineMessage`, `PlaceholderMessage`, `FormLayout` con `Form.Row` e `Form.Section`. |
| `kirigo_test.go` | I test, quasi tutti con `ui.Tester`; `SNAP_OUT=cartella` salva le istantanee PNG. |

**Dove si tocca:**

- *Un'opzione di una pagina* → campo in `Page` (con il commento!), uso in `column` o in `View`.
- *Le larghezze delle colonne* → `rowLayout`.
- *Un pulsante nell'intestazione* → `column`, nella `func()` passata a `a.header`. L'ordine è: freccia
  indietro o menu, menu dell'app (con `MenuAtStart`), `Leading`, titolo, `Actions`, chiudi, menu
  dell'app (in fondo).
- *Uno stile nuovo* → una funzione che dà uno `Style`, e il suo nome in `Styles`.
- I testi predefiniti di kiriGO sono in italiano, scritti nel codice ("Indietro", "Menu", "Riduci la
  barra laterale"). Non c'è ancora un catalogo di traduzioni.

---

## `internal/gtk` e `internal/wl`: sotto il cofano

- `internal/gtk/gtk.go`: carica libgtk-3, libgdk-3 e libgobject (`Load`), aspetta che la finestra sia
  realizzata (`WhenRealized`), dice se è Wayland o X11 (`BackendOf`), dà la superficie Wayland
  (`WaylandSurface`), scrive proprietà X11 (`SetStringProperty`), l'origine del contenuto
  (`ContentOrigin`).
- `internal/gtk/window.go`: CSS per arrotondare la finestra (`Style`, `Decorate`), il segnale di cambio
  dimensione (`OnSizeAllocate`), `ContentRect`, `Square`, `QueueDraw`, `SetCardinalProperty`.
- `internal/wl/wl.go`: parla i protocolli Wayland con libwayland-client senza cgo. Le interfacce sono
  scritte in memoria come le scriverebbe wayland-scanner in C (`Declare`, `SetRequests`, `SetEvents`),
  le richieste passano da `wl_proxy_marshal_array_flags` (`Marshal`). Ogni display ha la sua coda di
  eventi, così GTK non vede gli oggetti nostri.

Qui un errore non dà un messaggio di Go: dà un crash di C. Si tocca solo sapendo cosa dice il
protocollo, con la sua definizione XML davanti (per esempio su [wayland.app](https://wayland.app)).

---

## `cmd/`: gli strumenti

- **`cmd/chiyuki-makeup`** (Chiyuki MakeUp): l'editor di chiyukiappsrc. `model.go` ha le chiavi e i
  valori possibili, `pages.go` le pagine, `main.go` la finestra. La Trasparenza si salva subito con
  `kde.WritePref`; le altre scelte, per ora, restano in memoria. `install.sh` installa in `~/.local`.
- **`cmd/chiyuki-settings`** (Impostazioni Chiyuki): raccoglie in un posto solo le scelte Chiyuki e
  apre i moduli di KDE (stile Qt, decorazione di KWin) con `kcmshell6` (`modules.go`). Ha i cataloghi
  di traduzione in `locales/`.

Tutti e due hanno un `.desktop`, le icone e `install.sh`.
