/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// channelsCmd represents the channels command
var channelsCmd = &cobra.Command{
	Use:   "channels",
	Short: "Work with a downloaded channels.json",
	Long: `The base command does nothing by itself. Use the extract and import commands to:
	First extract all channel names from the channels.json into a channels.txt file for easier editing.
	Then use the import command to put the changed names back into the json file for uploading.`,
}

func init() {
	rootCmd.AddCommand(channelsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// channelsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// channelsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
