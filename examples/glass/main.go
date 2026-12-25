// Command glass shows a translucent window that KWin blurs behind.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/glass"
)

func main() {
	var w *glass.Window
	view := func(c *ui.Context) {
		c.Root().Background(ui.Transparent)
		if w == nil {
			return // the first frame, while NewWindow returns
		}
		t := c.Theme()
		ui.Column(c).Fill().Radius(w.Radius()).Background(t.Background.Alpha(0.55)).
			Border(1, t.Text.Alpha(0.12)).Center().Gap(8).DragWindow().Children(func() {
			ui.Text(c, "Vetro").FontSize(28).Bold()
			msg := "KWin non sfoca"
			if w.Blurred() {
				msg = "KWin sfoca dietro la finestra"
			}
			ui.Text(c, msg).TextColor(t.TextMuted)
		})
	}
	mygo.App.WhenReady(func() {
		w = glass.NewWindow(mygo.WindowOptions{Title: "Vetro", Width: 420, Height: 260, Content: ui.View(view)}, glass.Options{})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
