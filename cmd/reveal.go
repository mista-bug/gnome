/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"gnome/cmd/helpers"
	"io/fs"
	"log"
	"path/filepath"

	"github.com/spf13/cobra"
)

// revealCmd represents the reveal command
var revealCmd = &cobra.Command{
	Use:   "reveal",
	Short: "Reveals the hidden images inside a directory.",
	Run: func(cmd *cobra.Command, args []string) {
		path, err := cmd.Flags().GetString("path")
		if err != nil {
			log.Fatalln(err)
		}

		cmd.Flags().GetString("password")
		if err != nil {
			log.Fatalln(err)
		}

		runReveal(path, password)
	},
}

func init() {
	rootCmd.AddCommand(revealCmd)
}

func runReveal(path string, password string) {
	fp, err := filepath.Abs(path)
	if err != nil {
		log.Fatalf("Error accessing %s: %v\n", path, err)
	}

	// fmt.Printf("\n Inputed path: %s \n", path)
	// fmt.Printf("\n Found path: %s \n", fp)

	filepath.WalkDir(fp, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Fatalf("\nError accessing %s: %v\n", fp, err)
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ftype := filepath.Ext(d.Name())
		fmt.Println(ftype)
		if ftype == ".gnome" {
			gnomePath := filepath.Join(fp, d.Name())
			helpers.UnpackGnome(gnomePath, password)
		}

		return nil
	})

}
