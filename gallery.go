package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func readWallpaperDir() string {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	wallpaperFile := filepath.Join(userConfigDir, "gopaperpicker/config.json")

	content, err := os.ReadFile(wallpaperFile)
	if err != nil {
		log.Fatal("Could not open config file.")
	}

	var data map[string]any
	err = json.Unmarshal(content, &data)
	if err != nil {
		log.Fatal("Error during Unmarshal(): ", err)
	}

	return data["wallpaper_dir"].(string)
}

func ReadImageNames() {
	imagesLocation := readWallpaperDir()
	var imageNames []string
	fmt.Println(imagesLocation)
	files, err := os.ReadDir(imagesLocation)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if !file.IsDir() {
			imageNames = append(imageNames, file.Name())
			fmt.Println(file.Name())
		}
	}

}
