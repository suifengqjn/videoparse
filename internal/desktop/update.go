package desktop

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

func (d *Downloader) AppVersion() string {
	return mygo.App.Version()
}

// HasUpdate checks for a newer release without opening the updater window.
func (d *Downloader) HasUpdate(ctx context.Context) bool {
	if !mygo.Updater.Enabled() {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	update, err := mygo.Updater.Check(ctx)
	return err == nil && update != nil
}

func (d *Downloader) CheckForUpdates() error {
	if !mygo.Updater.Enabled() {
		return fmt.Errorf("当前运行方式无法自动更新，请使用 GitHub Release 的安装包，并确认安装目录可写")
	}
	updater.CheckForUpdates()
	return nil
}
