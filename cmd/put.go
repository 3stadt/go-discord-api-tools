package cmd

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

// putCmd represents the put command
var putCmd = &cobra.Command{
	Use:   "put",
	Short: "rename channels on discord according to the channels_new.json file",
	Long:  ``,
	Run:   put,
}

var jsonPath string
var dryRun bool
var delayMs int

func init() {
	rootCmd.AddCommand(putCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// putCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	putCmd.Flags().StringVarP(&jsonPath, "jsonPath", "p", "channels_new.json", "Path to edited channels_new.json")
	putCmd.Flags().BoolVarP(&dryRun, "dryRun", "d", true, "Dry run (log what would change, do not apply)")
	putCmd.Flags().IntVarP(&delayMs, "delayMs", "m", 600, "Delay (ms) between edits to be gentle on rate limits")
}

func put(cmd *cobra.Command, args []string) {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env found (ok if vars are set externally)")
	}
	token := os.Getenv("DISCORD_BOT_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_BOT_TOKEN not set")
	}

	// Load desired state from JSON
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		log.Fatalf("read %s: %v", jsonPath, err)
	}
	var desired Export
	if err := json.Unmarshal(data, &desired); err != nil {
		log.Fatalf("parse %s: %v", jsonPath, err)
	}
	if desired.GuildID == "" {
		log.Fatal("channels_new.json missing guild_id")
	}

	// Build desired names map: channelID -> desiredName
	want := map[string]string{}
	for _, cat := range desired.Categories {
		// categories themselves are channels too; they can be renamed
		if cat.ID != "" && cat.Name != "" {
			want[cat.ID] = cat.Name
		}
		for _, ch := range cat.Channels {
			if ch.ID != "" && ch.Name != "" {
				want[ch.ID] = ch.Name
			}
		}
	}
	for _, ch := range desired.Uncategorized {
		if ch.ID != "" && ch.Name != "" {
			want[ch.ID] = ch.Name
		}
	}

	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}

	// Iterate all desired channels; compare and rename as needed
	changed := 0
	skipped := 0

	for id, newName := range want {
		// Get current channel to compare
		curr, err := s.Channel(id)
		if err != nil {
			log.Printf("! fetch channel %s: %v", id, err)
			continue
		}
		oldName := curr.Name
		if oldName == newName {
			skipped++
			continue
		}

		log.Printf("Rename %s: %q -> %q", id, oldName, newName)
		if dryRun {
			continue
		}

		// Rename using ChannelEditComplex
		_, err = s.ChannelEditComplex(id, &discordgo.ChannelEdit{
			Name: newName,
		})
		if err != nil {
			log.Printf("! rename %s failed: %v", id, err)
			continue
		}
		changed++
		// gentle delay to play nice with rate limits
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}

	log.Printf("Done. Changed=%d, Skipped(no change)=%d, Planned=%d (dry=%v)",
		changed, skipped, len(want), dryRun)
}
