# General Purpose S-Posting Bot

Add useful and not so useful commands to group chats. Reusing business logic so same bot can run on Telegram and Discord.

## Available commands

Commands must be explicitly enabled via an environment variable. E.g., `ENABLED_FEATURES=ping;dl`.

### /doctor

Run diagnostics to validate configuration, external services, and dependencies. Useful for troubleshooting:
```
./gpsp-bot doctor
```

Example output:
```
=== Enabled Features ===
[✓] ENABLED_FEATURES: Valid (ping, dl, euribor)

=== External Services ===
[✓] Telegram Token (TELEGRAM_TOKEN): Valid (Bot: @gpsp_bot, Token: ****ghij) # Handles Telegram bot interactions
[✓] Discord Token (DISCORD_TOKEN): Valid (Bot: gpsp_bot, Token: ****7890)   # Handles Discord bot interactions
[✓] Mistral Token (MISTRAL_TOKEN): Valid (Token: ****7890)                  # Required for tuplilla (LLM) feature
```

### /dl \<link>

Downloads video in the link and sends it as a video while deleting the original message if everything succeeds.

Add a trim request before or after the link. Common English and Finnish phrases and numeric ranges work locally without an API token.

| Example | Clip |
| --- | --- |
| `/dl <link> 2-5` | From second 2 to second 5 |
| `/dl <link> 1:30-1:45.5` | From 1 minute 30 seconds to 1 minute 45.5 seconds |
| `/dl <link> 2-` | From second 2 to the end |
| `/dl <link> from 30s for 5s` | Five seconds starting at second 30 |
| `/dl <link> ekat 2,5 sekuntia` | First 2.5 seconds |
| `/dl vikat 15s <link>` | Last 15 seconds |
| `/dl <link> first ten seconds` | First 10 seconds |
| `/dl <link> -5s` or `/dl <link> last 5 seconds` | Last 5 seconds |
| `/dl <link> last 1m30s` | Last 90 seconds |

A single duration such as `5` or `5s` keeps the first five seconds. If `MISTRAL_TOKEN` is set, the bot can send more complex trim instructions to Mistral for interpretation with a 15-second timeout. If parsing or trimming fails, the bot replies with a usage hint and skips the upload.

Use `PROXY_URLS` environment variable to provide list of available SOCKS5-proxies to circumvent IP-range restrictions. Videos are stored at `YTDLP_TMP_DIR` which is cleared periodically.

This command requires [yt-dlp](https://github.com/yt-dlp/yt-dlp) to be available at `PATH`. For downloads to keep working, you should run `yt-dlp -U` so it is running the latest available release.

If `ALWAYS_RE_ENCODE` is set to true, videos are always reencoded to H.264 to get rid of VP9/AV1. Fruit phones seem to have issues with these and also the check is not always reliable.

### /euribor

Values are fetched from Suomen Pankki dashboards with Playwright and cached at SQLite db located at `DATABASE_FILE`. Playwright used because the "official" dashboards available through APIs are not updated as quickly as this one dashboard.
```
Euribor-korot 04.04.
12 kk: 2.235 %
6 kk: 2.259 %
3 kk: 2.323 %
```
### /tuplilla \<jotain>

Dubz. Throws two dice responds in a proper way.
```
/tuplilla tehdään asia X
dubz:    Tuplat tuli 😎, tehdään asia X
no dubz: Ei tuplia 😿, ei tehdä asiaa X
```
`MISTRAL_TOKEN` required for this one because we try respond with grammatically correct negation. Sometimes works, sometimes not.

### /häppener

Sends a YLE teksti-TV page as an image. Both `/häppener` and `/happener` work; Telegram's command menu only accepts ASCII, so the menu entry is `/happener`. Enable with `ENABLED_FEATURES=happener`.

Pages come from `https://yle.fi/aihe/yle-ttv/json?P=<page>_<subpage>` which returns the rendered page as a base64 data URI. `utils.FetchTeletextPage` takes any page id in `<page>_<subpage>` format. Images are written to `TELETEXT_IMAGE_DIR` which is cleared periodically.

One page is picked at random per invocation from:

| Page | Id |
| --- | --- |
| Radiation levels | 867_0002 |
| Price of electricity | 189_0001 |
| Exchange | 180_0001 |
| Foreign currencies | 173_0002 |
| Marine weather | 403_0001 |
| Emergency warnings | 112_0001 |

## Sample configs

### Telegram with a lot of features enabled
```
PROXY_URLS="localhost:1235;localhost:1234" \
  YTDLP_TMP_DIR=/tmp/yt-dlp \
  EURIBOR_GRAPH_DIR=/tmp/euribor \
  DATABASE_FILE=/opt/euribor.db \
  MISTRAL_TOKEN=<mistral token> \
  TELEGRAM_TOKEN=<telegram token> \
  ENABLED_FEATURES="ping;dl;euribor;tuplilla;happener" \
  go run gpsp-bot.go telegram
```

### Discord with not so much features enabled
```
DISCORD_TOKEN=<telegram token> \
  ENABLED_FEATURES=ping \
  go run gpsp-bot.go discord
```

### Running built container with yt-dlp mounted from host
Container includes yt-dlp at build-time, but see /dl -section why it is useful to mount yt-dlp from host.
```
podman built -t gpsp-bot .
podman run -v /usr/bin/yt-dlp:/usr/bin/yt-dlp:z \
  -e ENABLED_FEATURES="ping;dl" \
  -e TELEGRAM_TOKEN=<token> gpsp-bot telegram
```