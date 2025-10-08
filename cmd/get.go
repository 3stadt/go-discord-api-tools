package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: get,
}

func init() {
	rootCmd.AddCommand(getCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// getCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// getCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func get(cmd *cobra.Command, args []string) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	token := os.Getenv("DISCORD_BOT_TOKEN") // "Bot x.y.z"
	guildID := os.Getenv("DISCORD_GUILD_ID")
	if token == "" || guildID == "" {
		log.Fatal("Set DISCORD_BOT_TOKEN and DISCORD_GUILD_ID env vars")
	}

	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}
	// For REST-only calls we don't need to open a websocket connection.

	g, err := s.Guild(guildID)
	if err != nil {
		log.Fatal(fmt.Errorf("get guild: %w", err))
	}

	chans, err := s.GuildChannels(guildID)
	if err != nil {
		log.Fatal(fmt.Errorf("get channels: %w", err))
	}

	// Index categories by ID
	cats := map[string]*CategoryExport{}
	for _, c := range chans {
		if c.Type == discordgo.ChannelTypeGuildCategory {
			cats[c.ID] = &CategoryExport{
				ID:       c.ID,
				Name:     c.Name,
				Position: c.Position,
			}
		}
	}

	var uncategorized []ChannelExport

	// Add channels under categories
	for _, c := range chans {
		// Skip the category objects themselves
		if c.Type == discordgo.ChannelTypeGuildCategory {
			continue
		}

		ch := ChannelExport{
			ID:       c.ID,
			Name:     c.Name,
			Type:     channelTypeString(c.Type),
			Position: c.Position,
			Topic:    c.Topic,
			NSFW:     c.NSFW,
		}

		if c.ParentID != "" {
			if cat, ok := cats[c.ParentID]; ok {
				cat.Channels = append(cat.Channels, ch)
				continue
			}
		}
		uncategorized = append(uncategorized, ch)
	}

	// Sort categories and channels by position (then name for stability)
	catList := make([]CategoryExport, 0, len(cats))
	for _, cat := range cats {
		sort.SliceStable(cat.Channels, func(i, j int) bool {
			if cat.Channels[i].Position == cat.Channels[j].Position {
				return cat.Channels[i].Name < cat.Channels[j].Name
			}
			return cat.Channels[i].Position < cat.Channels[j].Position
		})
		catList = append(catList, *cat)
	}
	sort.SliceStable(catList, func(i, j int) bool {
		if catList[i].Position == catList[j].Position {
			return catList[i].Name < catList[j].Name
		}
		return catList[i].Position < catList[j].Position
	})
	sort.SliceStable(uncategorized, func(i, j int) bool {
		if uncategorized[i].Position == uncategorized[j].Position {
			return uncategorized[i].Name < uncategorized[j].Name
		}
		return uncategorized[i].Position < uncategorized[j].Position
	})

	out := Export{
		GuildID:       guildID,
		GuildName:     g.Name,
		Categories:    catList,
		Uncategorized: uncategorized,
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("channels.json", data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Wrote channels.json")
}

func channelTypeString(t discordgo.ChannelType) string {
	switch t {
	case discordgo.ChannelTypeGuildText:
		return "text"
	case discordgo.ChannelTypeGuildVoice:
		return "voice"
	case discordgo.ChannelTypeGuildNews:
		return "announcement"
	case discordgo.ChannelTypeGuildStageVoice:
		return "stage"
	case discordgo.ChannelTypeGuildForum:
		return "forum"
	case discordgo.ChannelTypeGuildMedia:
		return "media"
	case discordgo.ChannelTypeDM:
		return "dm"
	case discordgo.ChannelTypeGroupDM:
		return "group_dm"
	default:
		return fmt.Sprintf("type_%d", int(t))
	}
}
