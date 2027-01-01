package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/app"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

func main() {
	folder := app.Folder
	if os.Getenv("MYGO_GENERATE") != "" { // it runs this under another name each time, only to read the bindings
		folder = func() (string, error) {
			dir := filepath.Join("build", "generate") // of this checkout, and empty: another one may have a newer database

			return dir, os.RemoveAll(dir)
		}
	} else if !mygo.App.RequestSingleInstanceLock() {
		return // two at once would write over each other's ticks
	}
	mygo.App.OnSecondInstance(func([]string, string) { mygo.App.Focus() })
	mygo.Updater.JudgeStart() // before what can fail, so that a new version that does not start makes room for the old one
	dir, err := folder()
	if err != nil {
		log.Fatal(err)
	}
	a, err := app.New(dir)
	if err != nil {
		mygo.App.WhenReady(func() {
			mygo.Dialog.Error(mygo.App.Name()+" cannot start", tutor.Sentence(err))
			log.Fatal(err) // as a failure, so that the version before comes back when this one is new
		})
		log.Fatal(mygo.App.Run())
	}
	mygo.Bind(a.Course)
	mygo.Bind(a.Runner)
	mygo.Bind(a.Tutor)
	mygo.Bind(a.Settings)
	mygo.Bind(a.Memories)
	mygo.Bind(a.History)
	mygo.Bind(a.Stats)
	mygo.Bind(a.Again)
	mygo.Bind(a.Themes)
	mygo.Bind(a.Voice)
	mygo.Bind(a.Downloads)
	mygo.Bind(a.Find)
	mygo.Bind(a.Updates)
	mygo.Bind(a.Live)
	mygo.Bind(a.System)
	mygo.App.OnQuit(a.Close)

	mygo.App.WhenReady(func() {
		width, height := 1360, 860
		// The size has the title bar in it. A screen that is smaller gets the window as large as there is room beside its taskbar.
		if room := mygo.Screen.PrimaryDisplay().WorkArea; room.Width > 0 && room.Height > 0 {
			width, height = min(width, room.Width), min(height, room.Height)
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           mygo.App.Name(), // set in mygo.config.ts
			Width:           width,
			Height:          height,
			MinWidth:        720,
			MinHeight:       360,
			BackgroundColor: "light-dark(#f3f0ea, #242220)", // the page's --background in src/style.css
			// Opens where the user left it last time.
			StateKey: "main",
			URL:      "/",
		})
		// The page has no title, and Windows would show its address in place of the app's name.
		win.Page().OnPageTitleUpdated(func(e *mygo.TitleEvent) { e.PreventDefault() })
		// A link in an answer would replace the app, and there is no way back.
		win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
			if !e.UserInitiated {
				return
			}
			e.PreventDefault()
			if strings.HasPrefix(e.URL, "http://") || strings.HasPrefix(e.URL, "https://") {
				go func() { _ = mygo.Shell.OpenExternal(e.URL) }()
			}
		})
		a.Begin()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
