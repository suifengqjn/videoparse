package desktop

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

func (d *Downloader) AppVersion() string {
	return mygo.App.Version()
}

func (d *Downloader) CheckForUpdates() error {
	if !mygo.Updater.Enabled() {
		return fmt.Errorf("当前运行方式无法自动更新，请使用 GitHub Release 的安装包，并确认安装目录可写")
	}
	updater.CheckForUpdates()
	return nil
}
