package helpers

import (
	"log"
	"os"
	"path/filepath"
)

func NewGnome(destPath string, imgPath string, data []byte) {
	fileName := filepath.Base(imgPath)
	gnomeFile := filepath.Join(destPath, fileName+".gnome")
	// fmt.Printf("Saving to: %s\n", gnomeFile)
	if err := os.WriteFile(gnomeFile, data, 0644); err != nil {
		log.Fatalf("newgnome error: %v", err)
	}

	if err := os.Remove(imgPath); err != nil {
		log.Fatalf("newgnome error: %v", err)
	}
}

func UnpackGnome(gnomePath string, password string) {
	gnomeCiphertext, err := os.ReadFile(gnomePath)
	if err != nil {
		log.Fatalln("handlegnome error %s", err)
	}

	// fmt.Printf("Reading: %s\n", gnomePath)
	plaintext := Decrypt(password, gnomeCiphertext)

	ext := filepath.Ext(gnomePath)
	nameOnly := gnomePath[:len(gnomePath)-len(ext)]

	if err := os.WriteFile(nameOnly, plaintext, 0644); err != nil {
		log.Fatalf("unpackgnome error: %s", err)
	}

	if err := os.Remove(gnomePath); err != nil {
		log.Fatalf("unpackgnome error: %s", err)
	}
}

func IsValidExtension(filetype string) bool {
	validExtensions := []string{".jpg", ".jpeg", ".png"}
	for _, ext := range validExtensions {
		if filetype == ext {
			return true
		}
	}
	return false
}
