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
	mygo.Use(updater.New(updater.Options{Language: "zh-Hans"}))
	mygo.BindAs("Downloader", &desktop.Downloader{})
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "短视频下载", Width: 1040, Height: 760})
		window.Page().LoadHTML(page, "")
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
