package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"videoparse/internal/desktop"
)

//go:embed desktop.html
var page string

func main() {
	mygo.Use(updater.New(updater.Options{Language: "zh-Hans", DisableAutomaticChecks: true}))
	mygo.BindAs("Downloader", &desktop.Downloader{})
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "AI采集", Width: 1200, Height: 840})
		window.Page().LoadHTML(page, "")
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
