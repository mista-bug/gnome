package helpers

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func NewGnome(destPath string, imgPath string, data []byte) {
	fileName := filepath.Base(imgPath)
	ext := filepath.Ext(fileName)
	nameOnly := fileName[:len(fileName)-len(ext)]
	gnomeFile := filepath.Join(destPath, nameOnly+".gnome")
	fmt.Printf("Saving to: %s\n", gnomeFile)
	if err := os.WriteFile(gnomeFile, data, 0644); err != nil {
		log.Fatalf("newgnome error: %v", err)
	}
}

// func HandleGnome (gnomePath string) {
// 	os.ReadFile(gnomePath)
// }
