# Architettura

libchiyuki sta sopra [MyGO](https://github.com/egoist/mygo) (v0.7.3) e fa sembrare le app Go di casa
in KDE Plasma 6: pulsanti della finestra come quelli di KWin, colori e icone di Plasma, menu globale,
trasparenza con la sfocatura di KWin, e con kiriGO un modo di fare le finestre simile a Kirigami.

MyGO su Linux usa GTK 3: ogni finestra è una `GtkWindow`, e `Window.NativeHandle()` ne dà il
puntatore. MyGO non espone tutto quello che serve a Plasma (proprietà X11, protocolli Wayland di KDE),
quindi libchiyuki ci arriva da sola, senza cgo, con [purego](https://github.com/ebitengine/purego).

## Gli strati

```
            app (Fattura's Actor, StratoTanker, SiC-tty, …)
                │
     ┌──────────┴───────────┐
     │                      │
   kirigo               frame + look            ← due modi di fare la finestra
     │   \                 │
     │    glass            │                    ← trasparenza e sfocatura
     │      \              │
   controls ─┴─ appmenu ───┘                    ← pulsanti, barra del titolo, menu globale
     │             │
   plasma          │                            ← colori di Plasma come colori e tema MyGO
     │             │
    kde ───────────┘                            ← legge i file di KDE, senza interfaccia
                   │
     internal/gtk, internal/wl                  ← GTK, GDK e Wayland via purego
```

Regola di fondo: **più in basso, meno dipendenze**.

- `kde` non importa MyGO: legge file di testo e chiama `qdbus`. Si può usare anche da uno strumento a
  riga di comando.
- `plasma` trasforma quello che legge `kde` in colori di MyGO (`ui.Color`, `ui.Theme`).
- `controls` disegna i pulsanti della finestra e fa da barra del titolo; alla prima finestra la
  "integra": ridisegno quando cambiano le impostazioni, menu dell'app nella finestra e in Plasma.
- `appmenu` pubblica il menu sul bus di sessione (com.canonical.dbusmenu) e dice a KWin dove trovarlo.
- `glass` rende la finestra trasparente e chiede a KWin di sfocare dietro.
- `frame` e `look` sono la finestra e l'aspetto delle prime app Chiyuki (SiC-tty, Beauty BlackBird,
  Moissanite Tuner): una scheda arrotondata con la tavolozza "dusk".
- `kirigo` (kiriGO) è il livello più alto: finestra, barra laterale, fila di pagine, componenti. Usa
  tutto il resto tranne `frame` e `look`.
- `internal/gtk` e `internal/wl` sono la parte "sporca": chiamate dirette a libgtk, libgdk e
  libwayland-client. `internal` vuol dire che le app non possono importarli.

Lo strumento in `cmd/` (Impostazioni Chiyuki) è un'app kiriGO come le altre, dentro lo stesso
modulo; Chiyuki MakeUp, l'editor di `chiyukiappsrc`, ha il suo repository
([Kasull-454/chiyuki-makeup](https://github.com/Kasull-454/chiyuki-makeup)); `examples/` ha le prove (`go run ./examples/kirigo`).

## Il percorso di un'impostazione

Esempio: l'utente cambia schema colori in Impostazioni di sistema. Cosa succede?

1. Plasma riscrive `~/.config/kdeglobals`.
2. **`kde.Current()`** (chiamata a ogni fotogramma da `plasma` e da kiriGO) guarda al massimo ogni
   500 ms l'ora e la dimensione dei file che segue (`watched` in `kde/settings.go`: kwinrc,
   kdeglobals, chiyukiappsrc, darklyrc, breezengrc, i settings.ini di GTK…). Se qualcosa è cambiato,
   rilegge tutto con **`kde.Read()`**.
3. `Read` costruisce un `kde.Settings`: per prima cosa legge le scelte di Plasma (`readPlasma`), poi
   applica le precedenze delle scelte Chiyuki (`applyScheme`, `applyTransparency`). L'ordine è sempre:
   - quello che sceglie l'app nel codice (`kde.SetScheme`, `kde.SetTransparency`);
   - poi il gruppo `[App][id]` di `chiyukiappsrc`;
   - poi `[General]`;
   - poi Plasma.

   `SchemeFrom` e `TransparencyFrom` dicono da dove viene il valore.
4. **`kde.Watch`**, che `controls` avvia per ogni finestra, se ne accorge entro un secondo e chiama
   `Invalidate` sulla finestra: arriva un fotogramma nuovo anche se l'app è in secondo piano.
5. Nel fotogramma, `plasma.Current()` dà la nuova `Palette` e `plasma.CurrentTheme()` il nuovo
   `ui.Theme`. Tutti e due sono tenuti in cache finché le impostazioni non cambiano.
6. kiriGO ridisegna con i colori nuovi; `controls` rilegge la disposizione dei pulsanti e il tema di
   icone.

Il file `chiyukiappsrc` è la parte "nostra": le scelte comuni a tutte le app libchiyuki (stile,
dimensione e icone dei pulsanti, pulsanti nascosti, schema colori, trasparenza, menu globale). Il suo
formato è nel README; il codice che lo legge è `kde/chiyukiappsrc.go`, quello che lo scrive
`kde/writepref.go`.

## Il percorso di un fotogramma in kiriGO

`kirigo.App.View` (in `kirigo/app.go`) è la vista che MyGO chiama a ogni fotogramma. In ordine:

1. Prende la tavolozza (`a.Palette()`) e lo stile (`a.CurrentStyle()`: quello dell'app, se no
   `Style=` di chiyukiappsrc, se no quello simile allo stile Qt di Plasma, poi la trasparenza scelta).
2. `syncBlur` accende o spegne la sfocatura di KWin se la trasparenza è cambiata.
3. Prepara la barra dei pulsanti (`a.bar`, un `controls.Bar`).
4. Calcola le misure: larghezza della colonna, della barra laterale, se la finestra è "larga"
   (almeno due colonne).
5. Chiama `a.Frame`, se l'app l'ha dato: lì l'app aggiorna cassetto e pagine per questo fotogramma.
6. Disegna la riga: barra laterale (se larga), poi le pagine che ci stanno. Quante e quanto larghe lo
   decide `rowLayout` in `kirigo/row.go`. Ogni pagina è una colonna (`a.column`): intestazione con
   pulsanti, titolo e azioni, poi il contenuto della pagina.
7. Sopra tutto: il centro dell'intestazione (`HeaderCenter`), il cassetto sovrapposto a finestra
   stretta, poi `a.Overlay` (i dialoghi dell'app).

Tutto questo si ricostruisce da capo a ogni fotogramma: è il modo di lavorare di MyGO, spiegato in
[MyGO in breve](mygo.md).

## Le app che usano libchiyuki

| App | Cartella | Usa |
|---|---|---|
| Fattura's Actor | `~/Progetti/Fattura's Actor` | kiriGO, `kde` |
| StratoTanker | `~/Progetti/Moissanite/StratoTanker` | kiriGO, `controls` |
| TypLORE | `~/Progetti/TypLORE` | kiriGO |
| SiC-tty | `~/Progetti/Moissanite/SiC-tty/app` | kiriGO, `frame`, `look`, `glass`, `controls`, `kde` |
| Moissanite Tuner | `~/Progetti/Moissanite/Moissanite Tuner/app` | kiriGO, `kde` |
| Beauty BlackBird | `~/Progetti/Moissanite/Beauty-BlackBird/app` | kiriGO, `look`, `controls`, `kde` |

(Elenco preso il 29/12/2026 dagli `import` delle app: cambia quando le app cambiano.)

Ognuna legge libchiyuki dalla versione scritta nel suo `go.mod`, non dalla cartella del repo.
Una modifica qui arriva a un'app solo dopo un rilascio e un `go get`, oppure con un `go.work` (vedi
[Lavorare e pubblicare](lavorare.md)).
