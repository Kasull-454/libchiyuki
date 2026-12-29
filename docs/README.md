# Guida per lavorare su libchiyuki

Questa cartella è per chi mette mano alla libreria, non per chi la usa in un'app: quella parte sta nel
[README principale](../README.md), con l'elenco dei pacchetti, delle opzioni e delle note di versione.
Qui c'è invece com'è fatta dentro, perché è fatta così, e come si prova e si pubblica una modifica.

## Da dove partire

1. **[Architettura](architettura.md)**: gli strati della libreria, chi dipende da chi, e il percorso
   di un'impostazione di Plasma fino allo schermo.
2. **[MyGO in breve](mygo.md)**: le poche idee di MyGO senza le quali il codice non si capisce
   (viste ricostruite a ogni fotogramma, elementi che valgono un solo passaggio, chiavi, test senza
   finestra) e le trappole in cui siamo già caduti.
3. **[I pacchetti, file per file](pacchetti.md)**: cosa c'è in ogni file e dove si tocca per cambiare
   una cosa.
4. **[Lavorare e pubblicare](lavorare.md)**: compilare, provare, provare in un'app vera, fare un
   rilascio; le regole del progetto.
5. **[Ricette](ricette.md)**: le modifiche che capitano più spesso, passo per passo.

## Convenzioni dei testi

- Il codice e i suoi commenti sono in inglese, come MyGO; README, questa guida, i messaggi di commit e
  i testi delle interfacce sono in italiano.
- I commenti del codice dicono *cosa* fa una cosa e *perché*, in frasi intere. Il commento di un campo
  esportato è la sua documentazione: `go doc ./kirigo Page` lo mostra.
- Le parole di Kirigami (ApplicationWindow, GlobalDrawer, PageRow, Units) restano in inglese quando in
  kiriGO vogliono dire la stessa cosa.

## Comandi utili per orientarsi

```sh
go doc ./kirigo              # i nomi esportati di un pacchetto
go doc ./kirigo Page         # un tipo con i commenti dei campi
go doc -all ./kde | less     # tutto il pacchetto
grep -rn "func (a \*App)" kirigo/   # i metodi di un tipo
```

`go doc github.com/egoist/mygo/ui Element` fa lo stesso per MyGO; i sorgenti di MyGO sono in
`$(go env GOMODCACHE)/github.com/egoist/mygo@v0.7.3`.
