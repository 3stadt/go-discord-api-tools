package cmd

type Export struct {
	GuildID       string           `json:"guild_id"`
	GuildName     string           `json:"guild_name,omitempty"`
	Categories    []CategoryExport `json:"categories"`
	Uncategorized []ChannelExport  `json:"uncategorized_channels,omitempty"`
}

type CategoryExport struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Position int             `json:"position"`
	Channels []ChannelExport `json:"channels"`
}

type ChannelExport struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Position int    `json:"position"`
	Topic    string `json:"topic,omitempty"`
	NSFW     bool   `json:"nsfw,omitempty"`
}
