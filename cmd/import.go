/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// importCmd represents the import command
var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import channel names from a channels.txt into a channels.json file",
	Long:  ``,
	Run:   importTxt,
}

func importTxt(cmd *cobra.Command, args []string) {

	if _, err := os.Stat("channels.json"); os.IsNotExist(err) {
		log.Fatal("channels.json does not exist. Use the 'get' command to import it.")
	}

	if _, err := os.Stat("channels.txt"); os.IsNotExist(err) {
		log.Fatal("channels.txt does not exist. Use the 'channels extract' command to create it.")
	}

	jsonBytes, err := os.ReadFile("channels.json")
	if err != nil {
		log.Fatal(err)
	}

	data := Export{}
	json.Unmarshal(jsonBytes, &data)

	namelistBytes, err := os.ReadFile("channels.txt")
	if err != nil {
		log.Fatal(err)
	}

	namelist := string(namelistBytes)

	newData := updateNamesAndFilter(&data, namelist)

	newJsonBytes, err := json.Marshal(newData)
	if err != nil {
		log.Fatal(err)
	}

	os.WriteFile("channels_new.json", newJsonBytes, 0644)
}

// UpdateNamesAndFilter updates names and returns a minimal Export struct
// containing only categories/channels that changed.
// It also logs each "old > new" change and any IDs that were not found.
func updateNamesAndFilter(data *Export, namelist string) *Export {
	namelist = strings.ReplaceAll(namelist, "\r\n", "\n")
	lines := strings.Split(namelist, "\n")

	var currentCatID string // current category context
	notFoundSet := make(map[string]bool)
	notFoundOrder := make([]string, 0)

	markNotFound := func(id string) {
		if !notFoundSet[id] {
			notFoundSet[id] = true
			notFoundOrder = append(notFoundOrder, id)
		}
	}

	changed := &Export{
		GuildID:   data.GuildID,
		GuildName: data.GuildName,
	}

	// helper to record a changed channel under the right category or uncategorized
	addChangedChannel := func(catID string, ch ChannelExport) {
		if catID == "" {
			changed.Uncategorized = append(changed.Uncategorized, ch)
			return
		}
		// ensure the category exists in changed.Categories
		for i := range changed.Categories {
			if changed.Categories[i].ID == catID {
				changed.Categories[i].Channels = append(changed.Categories[i].Channels, ch)
				return
			}
		}
		// not found, create a minimal category record
		for _, origCat := range data.Categories {
			if origCat.ID == catID {
				changed.Categories = append(changed.Categories, CategoryExport{
					ID:       origCat.ID,
					Name:     origCat.Name,
					Position: origCat.Position,
					Channels: []ChannelExport{ch},
				})
				return
			}
		}
		// if no original category found, skip
	}

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		// Category line
		if strings.Contains(line, "||") {
			parts := strings.SplitN(line, "||", 2)
			if len(parts) != 2 {
				continue
			}
			id := strings.TrimSpace(parts[0])
			name := strings.TrimSpace(parts[1])

			found := false
			for i := range data.Categories {
				if data.Categories[i].ID == id {
					old := data.Categories[i].Name
					if old != name {
						data.Categories[i].Name = name
						log.Printf("Category %s: %s > %s", id, old, name)
						changed.Categories = append(changed.Categories, CategoryExport{
							ID:       data.Categories[i].ID,
							Name:     data.Categories[i].Name,
							Position: data.Categories[i].Position,
						})
					}
					found = true
					break
				}
			}
			if !found {
				markNotFound(id)
			}
			currentCatID = id
			continue
		}

		if line == "Uncategorized" {
			currentCatID = ""
			continue
		}

		// Channel line
		if strings.Contains(line, "::") {
			parts := strings.SplitN(line, "::", 2)
			if len(parts) != 2 {
				continue
			}
			chID := strings.TrimSpace(parts[0])
			chName := strings.TrimSpace(parts[1])

			var foundChan *ChannelExport
			var foundCatID string

			// search under current category
			if currentCatID != "" {
				for ci := range data.Categories {
					if data.Categories[ci].ID == currentCatID {
						for chIdx := range data.Categories[ci].Channels {
							if data.Categories[ci].Channels[chIdx].ID == chID {
								foundChan = &data.Categories[ci].Channels[chIdx]
								foundCatID = data.Categories[ci].ID
								break
							}
						}
						break
					}
				}
			} else {
				for chIdx := range data.Uncategorized {
					if data.Uncategorized[chIdx].ID == chID {
						foundChan = &data.Uncategorized[chIdx]
						break
					}
				}
			}

			// fallback search everywhere
			if foundChan == nil {
				for ci := range data.Categories {
					for chIdx := range data.Categories[ci].Channels {
						if data.Categories[ci].Channels[chIdx].ID == chID {
							foundChan = &data.Categories[ci].Channels[chIdx]
							foundCatID = data.Categories[ci].ID
							break
						}
					}
					if foundChan != nil {
						break
					}
				}
			}
			if foundChan == nil {
				for chIdx := range data.Uncategorized {
					if data.Uncategorized[chIdx].ID == chID {
						foundChan = &data.Uncategorized[chIdx]
						break
					}
				}
			}

			if foundChan == nil {
				markNotFound(chID)
				continue
			}

			if foundChan.Name != chName {
				old := foundChan.Name
				foundChan.Name = chName
				log.Printf("Channel %s: %s > %s", chID, old, chName)
				addChangedChannel(foundCatID, *foundChan)
			}
		}
	}

	if len(notFoundOrder) > 0 {
		log.Printf("IDs in namelist but not found in data: %s", strings.Join(notFoundOrder, ", "))
	}

	return changed
}

func init() {
	channelsCmd.AddCommand(importCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// importCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// importCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
