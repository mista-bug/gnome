/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"gnome/cmd/helpers"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"
)

// hideCmd represents the hide command
var hideCmd = &cobra.Command{
	Use:   "hide",
	Short: "Encrypts images inside a directory",
	Run: func(cmd *cobra.Command, args []string) {
		// fmt.Println("hide called")
		path, err := cmd.Flags().GetString("path")
		password, err := cmd.Flags().GetString("password")
		if err != nil {
			log.Fatalln(err)
		}

		process(path,password)
	},
}

func init() {
	rootCmd.AddCommand(hideCmd)
}

func inspect(path string) (string, []string) {
	var imageCount int = 0
	var imagePaths []string
	fp, err := filepath.Abs(path)
	if err != nil {
		log.Fatalf("Error accessing %s: %v\n", path, err)
	}

	fmt.Printf("\n Inputed path: %s \n", path)
	fmt.Printf("\n Found path: %s \n", fp)

	err = filepath.WalkDir(fp, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			log.Fatalf("\nError accessing %s: %v\n", fp, err)
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ftype := filepath.Ext(d.Name())
		if isValidExtension(ftype) {
			fmt.Printf("%s - %s \n", d.Name(), ftype)
			imagePath := fmt.Sprintf("%s/%s", fp, d.Name())
			imagePaths = append(imagePaths, imagePath)
			imageCount++
		}

		return nil
	})

	fmt.Printf("\n Images found: %s \n", strconv.Itoa(imageCount))

	if err != nil {
		log.Fatalln(err)
	}

	return fp, imagePaths
}


func process(path string, password string) {
	dirPath, imagePaths := inspect(path)
	for _, imagePath := range imagePaths {

		imageData, err := os.ReadFile(imagePath)
		if err != nil {
			log.Fatalf("\nimage processing error %s", err)
		}
		
		encryptedData := helpers.Encrypt(password,imageData)
		destPath := fmt.Sprintf("%s%s",dirPath,"/output/")
		helpers.NewGnome(destPath,imagePath,encryptedData)
	}
}

func isValidExtension(filetype string) bool {
	var validExtensions []string
	validExtensions = []string{".jpg", ".jpeg", ".png"}
	for _, ext := range validExtensions {
		if filetype == ext {
			return true
		}
	}
	return false
}
