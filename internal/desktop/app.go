package desktop

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/shangzongyu/Caculator/locales"
)

const (
	windowWidth     = 360
	windowHeight    = 492
	minWindowWidth  = 240
	minWindowHeight = 320
)

// Run creates the calculator window and runs the native application event loop.
func Run() error {
	mygo.App.WhenReady(func() {
		app := calculatorView{appearance: savedAppearance()}
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: locales.WindowTitle(), Width: windowWidth, Height: windowHeight,
			MinWidth: minWindowWidth, MinHeight: minWindowHeight, UseContentSize: true,
			Content: ui.View(app.view),
		})
		selectAppearance := func(index int) {
			if err := app.selectAppearance(index); err != nil {
				log.Printf("save appearance: %v", err)
			}
			window.Invalidate()
		}
		mygo.App.SetMenu(app.menu(mygo.App.Locale(), selectAppearance))
		mygo.App.OnLocaleChanged(func(locale string) {
			window.SetTitle(locales.In(locale).WindowTitle())
			mygo.App.SetMenu(app.menu(locale, selectAppearance))
			// Queue a redraw after the native menu finishes handling the selection.
			window.Invalidate()
		})
	})
	return mygo.App.Run()
}
