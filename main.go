package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"

	"videoparse/internal/desktop"
)

//go:embed desktop.html
var page string

func main() {
	mygo.BindAs("Downloader", &desktop.Downloader{})
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "短视频下载", Width: 1040, Height: 760})
		window.Page().LoadHTML(page, "")
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
