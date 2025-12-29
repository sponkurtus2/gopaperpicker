package main

import (
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

func validateConfigurationFile() {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	wallpaperFile := filepath.Join(userConfigDir, "gopaperpicker/config.json")

	_, err = os.Stat(wallpaperFile)
	if os.IsNotExist(err) {
		p := tea.NewProgram(SetWallpaperDir())
		if _, err := p.Run(); err != nil {
			log.Fatal(err)
		}
	} else {
		ReadImageNames()
	}
}

func main() {
	validateConfigurationFile()
}
