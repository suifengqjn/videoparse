package desktop

import (
	"fmt"

	"github.com/egoist/mygo"
	"videoparse/parse"
)

// OpenGreenVideo opens the public form and copies the source link for pasting.
func (d *Downloader) OpenGreenVideo(input string) error {
	link := parse.ExtractShareURL(input)
	if link == "" {
		return fmt.Errorf("没有找到可复制的视频链接")
	}
	mygo.Clipboard.WriteText(link)
	return mygo.Shell.OpenExternal("https://greenvideo.cc/")
}
