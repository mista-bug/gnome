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

func UnpackGnome (gnomePath string, password string) {
	gnomeCiphertext, err := os.ReadFile(gnomePath)
	if err != nil {
		log.Fatalln("handlegnome error")
	}

	fmt.Printf("Reading: %s\n", gnomePath)
	plaintext := Decrypt(password, gnomeCiphertext)

}

func IsValidExtension(filetype string) bool {
	var validExtensions []string
	validExtensions = []string{".jpg", ".jpeg", ".png"}
	for _, ext := range validExtensions {
		if filetype == ext {
			return true
		}
	}
	return false
}
