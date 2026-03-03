package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"math/rand"
	"os"
	"os/exec"
)

func main() {

	godotenv.Load("ENV_PATH")

	wallpaperPath := os.Getenv("WALLPAPER_DIR")

	if wallpaperPath == "" {
		log.Fatal("Set WALLPAPER_DIR in .env First")
	}

	files, err := os.ReadDir(wallpaperPath)

	if err != nil {
		log.Fatal(err)
	}

	var selectedIndex int = rand.Intn(len(files))
	var selectedFilename string = files[selectedIndex].Name()
	var selectedWallpaperPath string = wallpaperPath + "/" + selectedFilename

	fmt.Println("Setting wallpaper:", selectedWallpaperPath)

	cmd := exec.Command("swww", "img", selectedWallpaperPath, "--transition-type", "wipe", "--transition-angle", "135", "--transition-fps", "180", "--transition-duration", "1")
	err = cmd.Run()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Wallpaper set!")
}
