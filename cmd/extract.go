/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

// extractCmd represents the extract command
var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract channel names from channels.json into a channels.txt file",
	Long:  ``,
	Run:   extractJson,
}

func extractJson(cmd *cobra.Command, args []string) {
	if _, err := os.Stat("channels.json"); os.IsNotExist(err) {
		log.Fatal("channels.json does not exist. Use the get command to import it.")
	}

	jsonBytes, err := os.ReadFile("channels.json")
	if err != nil {
		log.Fatal(err)
	}

	data := Export{}
	json.Unmarshal(jsonBytes, &data)

	outFile := "channels.txt"
	f, err := os.Create(outFile)
	if err != nil {
		log.Fatalf("failed to create %s: %v", outFile, err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer func() {
		if err := w.Flush(); err != nil {
			log.Printf("flush error: %v", err)
		}
	}()

	// Write categories and their channels
	for _, cat := range data.Categories {
		// Category header line (same "ID || name" format for categories)
		header := fmt.Sprintf("%s || %s\n", cat.ID, cat.Name)
		if _, err := w.WriteString(header); err != nil {
			log.Printf("write category header failed: %v", err)
		}

		// Channels under the category (indented for readability)
		for _, ch := range cat.Channels {
			line := fmt.Sprintf("%s :: %s\n", ch.ID, ch.Name)
			if _, err := w.WriteString(line); err != nil {
				log.Printf("write channel line failed: %v", err)
			}
		}

		// add a blank line between categories for readability
		if _, err := w.WriteString("\n"); err != nil {
			log.Printf("write newline failed: %v", err)
		}
	}

	// Write uncategorized channels (if any)
	if len(data.Uncategorized) > 0 {
		if _, err := w.WriteString("Uncategorized\n"); err != nil {
			log.Printf("write uncategorized header failed: %v", err)
		}
		for _, ch := range data.Uncategorized {
			line := fmt.Sprintf("%s :: %s\n", ch.ID, ch.Name)
			if _, err := w.WriteString(line); err != nil {
				log.Printf("write uncategorized channel failed: %v", err)
			}
		}
	}

	fmt.Printf("channel data written to %s\n", outFile)
}

func init() {
	channelsCmd.AddCommand(extractCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// extractCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// extractCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
