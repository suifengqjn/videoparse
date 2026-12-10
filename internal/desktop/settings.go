package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

type Settings struct {
	Theme     string `json:"theme"`
	Directory string `json:"directory"`
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "videoparse", "settings.json"), nil
}

func (d *Downloader) GetSettings() Settings {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.settings.Theme == "" {
		home, _ := os.UserHomeDir()
		d.settings = Settings{Theme: "light", Directory: filepath.Join(home, "Desktop")}
		if path, err := settingsPath(); err == nil {
			if data, err := os.ReadFile(path); err == nil {
				var saved Settings
				if json.Unmarshal(data, &saved) == nil && filepath.IsAbs(saved.Directory) &&
					(saved.Theme == "light" || saved.Theme == "dark") {
					d.settings = saved
				}
			}
		}
	}
	return d.settings
}

func (d *Downloader) ChooseDirectory(ctx context.Context, current string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx), Title: "选择下载目录",
		DefaultPath: current, Directory: true, CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (d *Downloader) SaveSettings(settings Settings) error {
	if settings.Theme != "light" && settings.Theme != "dark" {
		return fmt.Errorf("请选择浅色或暗色主题")
	}
	info, err := os.Stat(settings.Directory)
	if !filepath.IsAbs(settings.Directory) || err != nil || !info.IsDir() {
		return fmt.Errorf("请选择有效的下载目录")
	}
	path, err := settingsPath()
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(settings)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return err
	}
	d.settings = settings
	return nil
}
