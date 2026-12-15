# Emberkeep launcher redesign

Design proposal for a new launcher, made on 15 December 2026 after the owner asked whether we could learn from the look of OneClient by Polyfrost. OneClient (the OneLauncher repository) is **GPL-3.0**, so nothing of it is used here: no code, art, icons, layout or wording. Only general interface principles were taken from it. Every picture here was drawn for Emberkeep with Python and Pillow from the UI kit tokens in `cmd/internal/ui/tokens.go`, with the kit fonts (Cinzel Bold, Barlow Semi Condensed, both OFL). The backdrop and the world pictures are original stand-in art. Licence: made for Emberkeep, CC0 / MIT.

## Files

| File | What it shows |
|---|---|
| `launcher_home_clean.png`, `launcher_home_annotated.png` | Home, with the big PLAY |
| `launcher_home_downloading_clean.png` | Home while an update downloads |
| `launcher_home_starting_clean.png` | Home while the world opens |
| `launcher_first_run_clean.png`, `launcher_first_run_annotated.png` | First start: choosing a name |
| `launcher_worlds_clean.png`, `launcher_worlds_annotated.png` | Worlds |
| `launcher_friends_clean.png`, `launcher_friends_annotated.png` | Friends: host, join, servers joined before |
| `launcher_hosting_clean.png`, `launcher_hosting_annotated.png` | Hosting: the address friends join at |
| `launcher_news_clean.png`, `launcher_news_annotated.png` | What's new |
| `launcher_settings_clean.png`, `launcher_settings_annotated.png` | Settings, Player tab |
| `launcher_files_clean.png` | Settings, Files and logs tab |
| `launcher_states_sheet.png` | Every part in every state, with colours (1600x1440) |
| `backdrop.png` | The dusk backdrop alone, 1280x720 |

Clean screens are 1280x720. Annotated screens are 1720x720: the screen with numbered pins and a legend on the right.

The full spec is in the launcher redesign issue.
