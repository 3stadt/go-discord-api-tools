# Discord Channel Manager 🛠️

A lightweight Go CLI tool to **export** and **update** Discord server channel and category names for organizing, renaming, or theming channels in bulk.

Built with:
- [Cobra](https://github.com/spf13/cobra) — for structured CLI commands  
- [discordgo](https://github.com/bwmarrin/discordgo) — the official Go Discord library  
- [godotenv](https://github.com/joho/godotenv) — for simple environment variable loading  

---

## ✨ Features

- **Export guild structure** → Saves all categories and channels into a formatted `channels.json`
- **Edit offline** → Modify names, reorder, or add emojis directly in JSON
- **Apply changes** → Rename channels on Discord via the API
- **Dry-run mode** → Preview all renames before actually applying
- **Safe by design** → Honors Discord rate limits and requires explicit bot permissions

---

## ⚙️ Configuration

Create a `.env` file in the project root with your Discord credentials:

```env
DISCORD_BOT_TOKEN=your-bot-token
DISCORD_GUILD_ID=your-guild-id
```

> 💡 **Important:**
>
> * Your bot must have the `bot` OAuth2 scope and **Manage Channels** permission.
> * To find your guild ID, enable **Developer Mode** in Discord → right-click your server → **Copy Server ID**.

---

## 🚀 Usage

The CLI provides two main commands: `get` and `put`.

### 1️⃣ Export server channels

```bash
go run . get
```

This fetches all categories and channels from your server and writes them to `channels.json`:

```json
{
  "guild_id": "123456789012345678",
  "guild_name": "My Server",
  "categories": [
    {
      "id": "123456789012345678",
      "name": "General",
      "channels": [
        { "id": "111", "name": "general", "type": "text" },
        { "id": "112", "name": "offtopic", "type": "text" }
      ]
    }
  ],
  "uncategorized_channels": []
}
```

---

### 2️⃣ Apply edited channel names

After editing the JSON file, run:

```bash
go run . put --jsonPath channels.json --dryRun=false
```

Flags:

| Flag             | Default         | Description                        |
| ---------------- | --------------- | ---------------------------------- |
| `-p, --jsonPath` | `channels.json` | Path to your JSON file             |
| `-d, --dryRun`   | `true`          | Preview renames without applying   |
| `-m, --delayMs`  | `600`           | Delay (ms) between rename requests |

Example:

```bash
go run . put -p channels.json -d=false -m=800
```

---

## 🧠 How It Works

1. **GET** — Uses the Discord REST API to list all guild channels.
   It structures them into categories and writes a sorted, readable JSON.
   (`get.go` handles this logic)

2. **PUT** — Reads the modified JSON, compares current vs. desired names,
   and renames channels using `ChannelEditComplex`.
   (`put.go` handles this logic)

Both commands respect rate limits and log progress to the console.

---

## 🔐 Permissions Required

When generating your bot invite URL, ensure:

* Scopes: `bot`, `applications.commands` *(optional for slash commands)*
* Permissions: `Manage Channels`, `View Channels`

---

## 💡 Tips

* To use emoji separators like `│` safely in channel names, use **U+2502 (Box Drawings Light Vertical)**, not the ASCII pipe symbol `|`.
* If Discord rejects a character, check [allowed characters in channel names](https://discord.com/developers/docs/resources/channel#channel-object-channel-structure).
