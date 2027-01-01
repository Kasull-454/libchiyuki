package kirigo

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// widgetWords are the words of kiriGO's widgets, in the app's language.
type widgetWords struct{ back, cancel, choose, none, errorTitle string }

func widgetTexts() widgetWords {
	if english() {
		return widgetWords{"Back", "Cancel", "Choose…", "None chosen", "Error"}
	}
	return widgetWords{"Indietro", "Annulla", "Scegli…", "Nessuna scelta", "Errore"}
}

// Notify shows a message that goes by itself, at the window's bottom:
// what an action did. NotifyError shows an error the same way, as one.
// They are safe from any goroutine.
func (a *App) Notify(message string) { a.toast(ui.Toast{Title: message}) }

func (a *App) NotifyError(err error) {
	if err != nil {
		a.toast(ui.Toast{Title: err.Error(), Type: "error"})
	}
}

func (a *App) toast(t ui.Toast) {
	a.toastMu.Lock()
	a.toasts = append(a.toasts, t)
	a.toastMu.Unlock()
	if a.Window != nil {
		w := a.Window
		mygo.RunOnMain(w.Invalidate)
	}
}

// showToasts shows the messages asked since the last frame.
func (a *App) showToasts(c *ui.Context) {
	a.toastMu.Lock()
	ts := a.toasts
	a.toasts = nil
	a.toastMu.Unlock()
	for _, t := range ts {
		c.AddToast(t)
	}
}

// Confirm is a question before an action that cannot be undone, as
// deleting: its title, what it will do, the action's button and "Indietro".
type Confirm struct {
	Title, Text string
	// Action is the button that does it ("Elimina"); Danger colors it as
	// a destructive one.
	Action string
	Danger bool
	// Do runs on the action's button; Escape, a click outside and
	// "Indietro" run nothing.
	Do func()
}

// Ask shows the confirmation over the window, until the user answers.
func (a *App) Ask(q Confirm) {
	a.asking = &q
	if a.Window != nil {
		a.Window.Invalidate()
	}
}

// confirmDialog draws the question asked, if any.
func (a *App) confirmDialog(c *ui.Context, p Palette, st Style, u Units) {
	q := a.asking
	if q == nil {
		return
	}
	open := true
	words := widgetTexts()
	ui.Modal(c.Key("kirigo-confirm"), &open, func() {
		box := ui.Column(c).Width(u.GridUnit*22).Padding(u.LargeSpacing*2).Gap(u.LargeSpacing*1.5).
			Radius(st.WindowRadius).Background(p.Window).Border(1, st.separator(p))
		box.Children(func() {
			ui.Text(c, q.Title).FontSize(15).Bold().TextColor(p.Text)
			if q.Text != "" {
				ui.Text(c, q.Text).TextColor(p.Text.Alpha(0.8))
			}
			ui.Row(c).Gap(u.LargeSpacing).Justify(ui.End).Children(func() {
				if ui.Button(c.Key("kirigo-confirm-back"), words.back).Clicked() {
					a.asking = nil
				}
				b := ui.Button(c.Key("kirigo-confirm-do"), q.Action).AutoFocus()
				if q.Danger {
					b.Background(p.Negative).TextColor(ui.RGB(255, 255, 255))
				}
				if b.Clicked() {
					a.asking = nil
					if q.Do != nil {
						q.Do()
					}
				}
			})
		})
	})
	if !open {
		a.asking = nil
	}
}

// Task is a long operation running in the background, as a sync or an
// import, for TaskCard.
type Task struct {
	Title, Detail string
	// Progress is how much is done, 0 to 1; below 0 it is not known.
	Progress float64
	// OnCancel, where not nil, is the "Annulla" button.
	OnCancel func()
}

// TaskCard shows a task: a spinner, its title and detail, "Annulla", and
// under them how much is done.
func TaskCard(c *ui.Context, pc *PageContext, t Task) ui.Element {
	u := pc.App.units()
	p := pc.Palette
	return Card(c, pc, func() {
		ui.Row(c).Gap(u.LargeSpacing).AlignItems(ui.Center).Children(func() {
			ui.Spinner(c).Size(u.IconMedium, u.IconMedium).Shrink(0)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, t.Title).Bold().TextColor(p.ViewText).SingleLine().Ellipsis("…")
				if t.Detail != "" {
					ui.Text(c, t.Detail).FontSize(12).TextColor(p.Text.Alpha(0.65)).SingleLine().Ellipsis("…")
				}
			})
			if t.OnCancel != nil && ui.Button(c.Key("kirigo-task-cancel-"+t.Title), widgetTexts().cancel).Clicked() {
				t.OnCancel()
			}
		})
		if t.Progress >= 0 {
			ui.Progress(c, min(t.Progress, 1)).FillWidth()
		}
	})
}

// homeShort writes a path under the home folder as ~/…
func homeShort(path string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if path == home {
			return "~"
		}
		if rel, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
			return "~/" + rel
		}
	}
	return path
}

// FolderField chooses a folder with the system's dialog, in place of a
// field to type it: the folder chosen (under the home folder as ~/…) and
// "Scegli…". set is told the folder the user chooses, on the main thread.
// title is the dialog's.
func FolderField(c *ui.Context, pc *PageContext, key, path, title string, set func(path string)) ui.Element {
	u := pc.App.units()
	p := pc.Palette
	words := widgetTexts()
	e := ui.Row(c.Key("kirigo-folder-" + key)).Gap(u.LargeSpacing).AlignItems(ui.Center).Shrink(1).MinWidth(0)
	e.Children(func() {
		shown, col := homeShort(path), p.ViewText
		if path == "" {
			shown, col = words.none, p.Text.Alpha(0.6)
		}
		ui.Text(c, shown).TextColor(col).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0).Tooltip(path)
		if ui.Button(c.Key("kirigo-folder-choose-"+key), words.choose).Clicked() {
			win := pc.App.Window
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent: win, Title: title, DefaultPath: path, Directory: true, CreateDirectories: true,
				})
				mygo.RunOnMain(func() {
					if err != nil {
						pc.App.NotifyError(err)
						return
					}
					if len(paths) > 0 && set != nil {
						set(paths[0])
					}
					if win != nil {
						win.Invalidate()
					}
				})
			}()
		}
	})
	return e
}
