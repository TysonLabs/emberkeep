# The launcher and releases

The launcher is a small program that gets the newest version of the game and
starts it: alone, on a server it starts on this computer, or on someone
else's server. A player downloads the launcher once. After that the
launcher keeps the game, the server program and itself current.

![The launcher's Home: a sidebar with Home, Worlds, Friends, What's new and Settings, the player and the version; a greeting; the chosen world with a large PLAY; a WHAT'S NEW card with the newest version, its title, its first new thing and "See all updates"; and a card with HOST A GAME and JOIN A FRIEND](images/launcher.png)

**Status.** Built and in use. The first release is 0.1.0, on the
[releases page](https://github.com/TysonLabs/emberkeep/releases). A launcher
built from this code fetched it, checked it and installed it on a Mac; the
game and the server of the release then ran together there. On a Windows
PC, the launcher of release 0.1.0 installed the game, PLAY ALONE ran it,
and JOIN A GAME joined a server on a Mac on the same network, where a block
was placed and kept. HOST A GAME has not been run on Windows yet.

**A known fault, seen once.** On that Windows PC, after leaving the server
and joining again, the land never finished loading and nothing could be
built. It did not happen again, on Windows or on a Mac. The game now writes
what it needs to explain it: see [Logs](logs.md#loading-that-stops).

## Getting the game

1. Open the [newest release](https://github.com/TysonLabs/emberkeep/releases/latest).
2. Download the launcher: `emberkeep-launcher-windows-amd64.exe` for
   Windows, `emberkeep-launcher-darwin-arm64` for a Mac with an Apple chip.
3. Start it.
   - **Windows:** "Windows protected your PC" is shown the first time.
     Choose "More info", then "Run anyway".
   - **Mac:** it is a plain program, not an app, so it is started from
     Terminal, in the folder it was downloaded to:

     ```sh
     chmod +x emberkeep-launcher-darwin-arm64
     xattr -d com.apple.quarantine emberkeep-launcher-darwin-arm64
     ./emberkeep-launcher-darwin-arm64
     ```

     The second line takes off the mark macOS puts on a download; without
     it macOS refuses a program that is not signed by Apple's rules.
4. Type your name and choose how to play.

**What a computer needs.**

| | |
|---|---|
| Windows | Windows 10 or 11, 64-bit, with a graphics driver that has OpenGL 3.3 |
| Mac | An Apple chip (M1 or newer) and macOS 12 or newer. |
| Linux | The server only |

## What it does

1. It asks where releases are published for the list of the newest
   release's files, and for the signature of that list.
2. It checks the signature. A list that is not signed by the makers of the
   game is refused.
3. If the release has a newer launcher, it downloads it, checks it the same
   way, puts it in its own place, and starts again. See "The launcher
   updates itself" below.
4. If the game and the server program for this computer are already
   installed at that version, it downloads nothing.
5. Otherwise it downloads them, and keeps each only if it is exactly the
   size and has exactly the hash the list gives.
6. It shows three ways to play.

If any step fails, the launcher plays the version that is already installed,
and says why in one line. With no network a player can still play. If no
version is installed, the buttons stay grey.

### Updates while the launcher is open

The launcher does not have to be closed to find a new version.

- **By itself:** it looks every 15 minutes, and when a game ends. A look
  reads only the release's signed list. It downloads nothing and changes
  nothing, so it does not disturb a game or a server. A look that fails says
  nothing, and the next one tries again. If the first install failed, a
  successful look offers UPDATE and waits for you to press it.
- **When a version is out,** PLAY becomes **UPDATE**, and the bottom of the
  sidebar says "Version 2.7.0 is out · Update". Press either one. The
  launcher takes the steps above: it starts again as the new launcher, gets
  the game, and shows PLAY.
- **While a game or your server runs,** the sidebar says that the version is
  out, and nothing else changes. Close the game and stop the server to
  update.
- **To look now,** press **CHECK FOR UPDATES** in **Settings**, **Files and
  logs**, or press the version at the bottom of the sidebar. The launcher
  says what it found.
- **An update that fails** does not lock you out: PLAY comes back and plays
  the version that is installed. UPDATE is offered again at the next look.
- A version that did not start on this computer is not offered again.

The code is in `cmd/launcher/live.go`.

## Three ways to play

On the first start the launcher asks for your name: 1 to 24 letters,
digits, spaces, `-` or `_`. It is what other players see. The launcher
remembers it; press your name at the bottom of the sidebar to change it.

| On Home | What it does |
|---|---|
| **PLAY** (or Enter) | Opens the chosen world for you only, and starts the game in it. The world is saved. It is the PLAY ALONE of older launchers |
| **HOST A GAME** | Starts the server program on this computer, with no password, then shows the address others join at, with COPY. Press PLAY there to play on it yourself. To set a password first, host from **Friends** |
| **JOIN A FRIEND** | Opens **Friends**, where you type the host's address (and the password, if the host set one) and press JOIN. A server under **Recent friends** on Home is joined with one press |

![Friends: a card to host a game, a card to join a friend with the address field and JOIN, and the friends joined before, each with JOIN](images/launcher-join.png)

**Friends** (in the sidebar) has both: **Host a game**, with "A password,
if you want one ›" to set one before hosting, and **Join a friend**, with
"Password, if your friend set one ›". Under them are the servers joined
before, newest first, each with JOIN. Enter joins the address typed, or
the newest server if no address is typed.

**The launcher stays open while you play.** If the game stops with an
error, such as a wrong password or a server that is not there, the launcher
says why in red.

**Playing alone.** The launcher starts the server program for this
computer only (`127.0.0.1`), waits until the world is open, and starts the
game on it. Nobody else can join. When you close the game, the server
saves the world and stops, and the launcher says "Your world is saved."

- PLAY and HOST A GAME open the same world: the chosen one. What you
  build alone is there when others join.
- If you host already, PLAY plays on your server.
- If another server already runs on this computer, the launcher says so
  and starts nothing: two servers must not write one world.
- A version with no server program for the computer plays as before, in a
  world that is not saved. The launcher says so.

**Worlds.** Home shows the chosen world, with when it was last played.
**Worlds** in the sidebar opens the list of worlds.

| On **Worlds** (in the sidebar) | What it does |
|---|---|
| **A world's card** (or Left and Right) | Makes that world the chosen one. PLAY and HOST A GAME open it |
| **New world** card | Asks for a name, makes the world, and chooses it. The world itself is made the first time it is played |
| **PLAY** (or Enter) | Plays the chosen world alone |
| **RENAME** | Gives the chosen world a new name |
| **BACKUPS** | Shows the chosen world's copies: see [Hosting a server](server.md#the-saved-world) |
| **REMOVE…** | Takes the chosen world off the list, after a question. The first world cannot be removed |

- The list holds 6 worlds. Remove one to make another.
- **REMOVE deletes nothing.** The world's folder is moved to
  `worlds/removed/<id>-<date>-<time>` in the launcher's folder. To get it
  back, move that folder to `worlds/<id>` and add it to `launcher.json`.
- The first world cannot be removed: its files are in the launcher's own
  folder.
- A world cannot be chosen, made or removed while the game or your server
  runs. It can be renamed.
- Every world has the same player: your name and player key do not change.

**Hosting.** The server runs for as long as the launcher's window is open.
STOP HOSTING (after a question), or closing the window, saves the world and stops it; so does
anything that ends the launcher. The first world is kept in the `world`
folder of the `Emberkeep` folder, and each other world in
`worlds/<id>/world`. The chosen world is loaded the next time you host. A password is
optional and is not remembered. On a Mac or a Windows PC the system may ask
once whether the server may accept connections: allow it. For a computer
that hosts all day with no screen, run the server program itself: see
[Hosting a server](server.md).

**Joining.** The address is the one the host's launcher shows, such as
`192.168.1.20`. The launcher remembers the last address, and never the
password.

Under the fields, **Joined before** shows the last three servers that let
you in, the latest first, with how long ago: today, yesterday, a number of
days, or long ago. Click one to type its address; then type the password
if it has one, and press JOIN. A password typed for another server is
cleared by the click. A server goes in the list only when it has
let you in: an address that was wrong, or a wrong password, adds nothing.
The launcher keeps the last eight, each once. A game on the server this
launcher hosts is not in the list.

Your player is known to a server by a key, not by your name: see
"Join it" in [Hosting a server](server.md).

```sh
make build
./bin/launcher                 # the window
./bin/launcher -check          # no window: update, print where the game is, exit
```

| Option | What it does |
|---|---|
| `-check` | Update with no window, print the path of the game, and exit. Exit code 1 means there is no game to play |
| `-dir <folder>` | Keep the game in this folder |
| `-from <address>` | Ask this address for releases. It must be `https`, except an address on this computer. A redirect to an address that breaks this rule is not followed |
| `-snap <file>` | Save a picture of the window once the check has ended, and exit |
| `-screen <name>` | With `-snap`: the screen to take the picture of: `home`, `name` (the first start), `join` (Friends), `files`, `backups`, `worlds`, `news` (What's new), `update` (Home when a newer version is out), `hosting`, which starts a server for the picture, or `hosting-look`, the hosting screen with a made-up address and no server |
| `-size <W>x<H>` | With `-snap`: the window's size, such as `1024x600` (at least 1024x600) |

## What's new

![What's new: the versions on the left, newest first, with the installed one tagged INSTALLED; on the right, the chosen version's day, title, and what is new, better and fixed](images/launcher-news.png)

**What's new** in the sidebar shows what changed in each version.

- The versions are on the left, newest first, with the day of each. The
  version of the game that is installed has an INSTALLED tag.
- The notes of the chosen version are on the right: its title, then
  NEW, BETTER and FIXED, then a line for grown-ups. An empty part is
  left out.
- Up and Down (or Left and Right) choose a version. A click chooses
  one. The mouse wheel, Page Up and Page Down scroll notes that do not
  fit. Esc goes Home.
- What's new opens at the newest version.

**On Home**, the WHAT'S NEW card shows the newest version, its title and
its first new thing. "See all updates ›" opens What's new. The card is
above PLAY WITH FRIENDS. When the window is too low for both cards at
full height, HOST A GAME and JOIN A FRIEND sit side by side.

**Where the notes come from.** They are in `cmd/launcher/notes.json`,
which is built into the launcher. They are not a file of the release:

- The launcher is signed, and updates itself every release, so its
  notes are always current. They need no network.
- A new kind of file in the release's list would break every launcher
  already installed: a launcher refuses a kind it does not know.

`notes.json` is a list, newest first. Each entry is:

```json
{"version": "0.2.0", "date": "2026-12-15", "title": "A new menu and a fresh new look!",
 "new": ["…"], "better": ["…"], "fixed": ["…"], "grown_ups": "For grown-ups: …"}
```

- `version`, `title` and at least one item in `new`, `better` or
  `fixed` are required. `date` is a day, such as `2026-12-15`.
- The notes of the release being made have `"version": "next"` and no
  date. Only the first entry can be `next`.
- A launcher of a release shows `next` as its own version. A launcher
  built by hand shows it as "Coming next", "Not released yet".
- Every entry shows as a version a player could get. A version that was never
  published has no entry: what was new in it goes in the next one that is. So
  2.0 to 2.5 are in the notes of 2.6.0.
- Home shows the start of the first item in `new`, and `grown_ups` is drawn
  last. What everybody must know before they play goes in that first item.
- The content lead writes the `next` entry. Before a release, a pull
  request gives it its version and date: see "Making a release".
- A test checks that the file reads, and that every entry follows these
  rules (`cmd/launcher/news_test.go`).

## Where the game is kept

The folder is `Emberkeep` in the system's folder for settings:
`%AppData%\Emberkeep` on Windows, `~/Library/Application Support/Emberkeep`
on a Mac, `~/.config/Emberkeep` on Linux.

```text
Emberkeep/
  current                      the version in use: one line, such as 0.4.2
  previous                     the version that was in use before it
  rejected                     a version that did not start on this computer, if there is one
  versions/
    0.4.1/emberkeep-windows-amd64.exe
    0.4.2/emberkeep-windows-amd64.exe
    0.4.2/emberkeep-server-windows-amd64.exe
  launcher.json                your name, the last address, the servers you joined, the list of worlds, and the game's folder if you moved it
  player.key                   your player: see "Join it" in Hosting a server
  world/                       the world of the server you host, and its last save before
  backups/                     copies of that world: see WORLD BACKUPS in Hosting a server
  worlds/w1/world/             another world of the list, and
  worlds/w1/backups/           its copies
  worlds/removed/              worlds taken off the list: nothing is deleted
  pictures/                    each world's picture: see World pictures
  logs/                        what the game, the server and the launcher did: see Logs
  launcher/                    a newer launcher, while it is put in place
```

- Each version has a folder of its own. An update never writes over a game
  that works.
- A download has another name until it has been checked, so a download that
  stops half way is never taken for the game.
- **One version is kept to go back to.** After an update the launcher
  keeps the version in use and the one before it, and removes the older
  ones. It removes only its own programs and marker: other files or folders
  inside a version's folder, and anything in `versions` whose name is not a
  version, are left alone.
- A program that is still running from an old version is not harmed. On
  Windows its file cannot be removed while it runs, so it is left and
  removed at a later start. On a Mac and on Linux the file goes and the
  program runs on.
- **Stray files are cleared at each start:** a download that never ended,
  a newer launcher that was never put in place, and the `launcher` folder.
  Only files at least an hour old go, so a second launcher that is at work
  loses nothing.
- The game is started with the `Emberkeep` folder as its working folder, so
  a `models` folder there is read. See [Making a character](models.md).
- **OPEN LOGS** in **Settings**, **Files and logs**, opens the `logs` folder. The
  launcher tells the game and the server to keep their logs there. See
  [Logs](logs.md).

### Settings: your name, and the game's folder

**Settings** in the sidebar has two tabs.

- **Player** shows your name. **CHANGE** opens the name card, as the
  player chip at the bottom of the sidebar does.
- **Files and logs** shows the folder the game's files are in, the
  version, how much room the files take, and how much room the disk has.

![Settings, Files and logs: the game's folder with OPEN FOLDER and CHANGE FOLDER…, the row for a new folder with CHOOSE…, MOVE and CANCEL, CHECK FILES and OPEN LOGS](images/launcher-settings.png)

- **OPEN FOLDER** shows the folder in the system's file browser.
- **CHECK FOR UPDATES** looks for a newer version now. See "Updates while the
  launcher is open".
- **CHECK FILES** compares the files with the release now and fetches
  again what is damaged. The version at the bottom of the sidebar shows how it goes. See
  "Downloads and damaged files".
- **OPEN LOGS** opens the folder of log files. See [Logs](logs.md).
- **CHANGE FOLDER…** takes the game to another folder, for example on a
  larger disk.
  1. Close the game and stop the server.
  2. Press **CHANGE FOLDER…**. A row for the new folder opens.
  3. Press **CHOOSE…** and pick a folder in the system's own window. Or
     type or paste the whole path, such as `D:\Games`. A path that begins
     with `~` is in your own folder.
  4. Press **MOVE** (or Enter). **CANCEL** or Esc closes the row.

What a move does:

- The game goes in a folder named `Emberkeep`. If the folder you typed has
  another name, an `Emberkeep` folder is made inside it.
- The files are copied, each copy is read back and compared, and only then
  is the new folder used and the old one cleared. If anything fails, what
  was copied is removed and the game stays where it was.
- **Only the game moves:** `current`, `previous`, `rejected`, `versions`
  and `launcher`. Your settings, player key, logs, hosted world and its
  backups stay in the launcher's own folder.
- Only the launcher's own files are removed from the old folder. Other
  files there are left alone.
- The move needs room for the game and 16 MB more on the new disk.
- If the folder cannot be used at a later start (a disk that is not
  plugged in), the launcher keeps the game in its own folder that time and
  downloads it there. The log says so.
- To move the game back, type the launcher's own folder.
- A path with letters outside English cannot be typed: see "What is not
  built".

## The launcher updates itself

When a release holds a launcher newer than the one running, the launcher:

1. Downloads it and checks its size and hash against the signed list.
2. Gives its own file another name (`.old` at the end), and puts the new
   one in its place. If that fails, the old one is put back and the game is
   played with the old launcher.
3. Starts the new launcher and ends. The new launcher removes the `.old`
   file.

A launcher that was started this way does not replace itself in its first
check, so two launchers can never start each other for ever. It can later,
when you press UPDATE. A launcher
built by hand (version `0.0.0`) and `-check` never replace anything.

## What a release is

A release is a set of files with fixed names:

| File | What it is |
|---|---|
| `emberkeep-<system>-<chip>[.exe]` | The game. For example `emberkeep-windows-amd64.exe` |
| `emberkeep-server-<system>-<chip>[.exe]` | The server |
| `emberkeep-launcher-<system>-<chip>[.exe]` | The launcher |
| `manifest.json` | The list: the version, and each file's name, kind, system, size and SHA-256 hash |
| `manifest.json.sig` | The Ed25519 signature of `manifest.json`, in base64 |

The system and chip are named as Go names them: `windows`, `darwin`, `linux`;
`amd64`, `arm64`. A version is three numbers, such as `0.4.2`. The game needs
no other files: its textures and characters are made in code.

`cmd/mkrelease` writes the list and signs it:

```sh
go run ./cmd/mkrelease -newkey                       # once: prints a key pair
EMBERKEEP_RELEASE_KEY=<the secret key> go run ./cmd/mkrelease -version 0.4.2 -dir dist
```

It reads the list back as a launcher will, and writes nothing if a launcher
would refuse it.

## Making a release

A release is made by pushing a version tag. Nothing else publishes one.

**Before the tag**, merge a pull request that renames the `"next"`
entry of `cmd/launcher/notes.json` to the new version, and adds the
day. A day before the one of the note below it fails a test, and so the release. What's new then shows the right version and day. If there is no
`next` entry, add one for the release.

```sh
git switch main && git pull
git tag v0.4.2
git push origin v0.4.2
```

`.github/workflows/release.yml` then:

1. Checks that the tag is on the default branch. A release holds only code
   that was merged.
2. On a Windows machine and on a Mac: runs the tests, and builds the game,
   the launcher and the server with the version set from the tag. On a
   Linux machine: tests and builds the server alone.
3. On a third machine: writes the list of files and signs it, checks the
   result as a launcher will (`mkrelease -verify`), and publishes the files
   as a release on GitHub, with `THIRD_PARTY_NOTICES.txt` beside them. That file
   is not in the signed list, so a launcher does not fetch it.

The tests take most of the time: 15 to 30 minutes, and more when GitHub has no
free Mac. A build job is stopped after 90 minutes.

If any step fails, nothing is published. Fix the cause and push the next
version number; a version is never published twice.

**The one exception.** Release 0.1.0 was published twice on its first day,
before anyone but its makers had it. The first had no server, no Host or
Join, and Mac files that needed macOS 26. It was deleted and the number
given to the release that has them right.

| Built today | Not yet |
|---|---|
| The game, the launcher and the server for Windows (`windows-amd64`) | The game and the launcher for Linux |
| The game, the launcher and the server for a Mac with an Apple chip (`darwin-arm64`) | A Mac with an Intel chip |
| The server for Linux (`linux-amd64`, `linux-arm64`) | |

**The release key.** The secret half is a secret of the `release`
environment of the repository on GitHub (`EMBERKEEP_RELEASE_KEY`). GitHub
gives it only to the last job of the release workflow, and only for a tag
of the form `v*`. It is in no file and no person has a copy: it was made
and sent to GitHub in one step. GitHub does not show a secret again, so if
it must be replaced, make a new pair and follow "Changing the key" below.
The public half is in `internal/update/keys.go`.

## What is trusted

The launcher trusts one thing: the public half of the release key, which is
built into it (`internal/update/keys.go`). It does not trust the place the files
come from.

| If someone | Then |
|---|---|
| Changes the game on the download site | The hash does not match. The file is not kept |
| Changes the list | The signature does not match. Nothing is downloaded |
| Offers an old release that is still signed | It is older than the installed version. It is refused |
| Puts a path in a file name, such as `../../x` | The list is refused. A name is letters, digits, `.`, `-` and `_` only |
| Sends a list or a file that never ends | A list stops at 64 KB and a file at the size the list gives |

**What this does not protect against:** someone who has the secret half of
the key, or a player who downloads a false launcher in the first place. The
secret key is kept as a secret of the repository on GitHub and nowhere in
the code.

**Changing the key.** The launcher takes a list signed by any one of its
keys. To change the key: add the new public key, release a launcher, wait
until players have it, then sign with the new key and remove the old one.

## Downloads and damaged files

- **The files are checked at each start, and when you press CHECK FILES**
  in Settings, Files and logs. When the launcher can reach
  the releases and the version in use is the newest, it compares the game
  and the server program on disk with the sizes and hashes the signed
  release lists. A file that is missing or differs is fetched again, and
  the home screen says that the version was repaired. On Windows a program
  that is running cannot be replaced: close the game and any server first.
- **A download that stops is gone on with.** What has come is kept as a
  file named `.part-…` in the version's folder. The next start asks the
  server for the rest only. If the server cannot give the rest, or the
  part does not fit the file, the download begins again. The whole file
  is checked against the release's hash either way, so a part can never
  make a wrong game. A part that is not used for 7 days is removed.
- **Room on the disk is checked first.** A download is not started unless
  the disk has room for what is still to come and 16 MB more. The launcher
  says how much is needed.

## When a new version does not start

A new version can be broken on one kind of computer. The launcher goes
back by itself:

1. A version counts as one that starts once its game has run for 20
   seconds, or has been closed without an error. The launcher notes this
   in the version's folder (a file named `.ran`).
2. If a version that has never run ends with an error in its first 20
   seconds, or its file cannot be started at all, the launcher marks it
   `rejected` and makes the version before it the one in use.
3. The home screen says so. PLAY starts the older version.
4. The rejected version is not downloaded again. **TRY AGAIN** on
   the home screen forgets the mark and gets it once more. A newer release
   is tried by itself.

A game that a server turned away has not failed to start. The game ends
with exit code 3 for a server that could not be joined or was lost, and
the launcher does not go back for it.

If there is no version before, nothing is gone back to, and the error is
shown as it is. An older version may not be able to join a server that
runs the new one: see the next section.

## When the game and a server are different versions

A game and a server must be the same version to play together. The game
says which of the two is older:

| The game says | What to do |
|---|---|
| "this game is older than the server" | Nothing: the launcher looks for the newest version at once. Press JOIN again when it is ready. Started by hand, get the newest game |
| "the server is older than this game" | Whoever hosts updates the server and starts it again |

A server the launcher hosts is always the launcher's own version: stop it
and press HOST A GAME again after an update. A server program that is run
by itself is updated by hand: see "Update it" in
[Hosting a server](server.md).

## The window and the new look

- **The window** can be resized and maximised, down to 1024 by 600. F11,
  or Alt+Enter, makes it full screen without a border, and back. Its
  size, place and whether it was maximised are kept in
  `launcher-window.json` beside `launcher.json`, and it opens that way
  next time. Full screen is not kept.
- **The new look** (issue #92) is built: a sidebar with Home, Worlds,
  Friends, What's new and Settings, a readable font, the version as a
  status, the friends joined before, and a picture of each world (see
  "World pictures" below). Still to come: a Discord link. The details are in
  [User interface standards](ui.md#the-launcher).

## World pictures

![Worlds: three cards, each with a picture of its own land from above, and a new world that has no save yet with the dusk art](images/launcher-world-pictures.png)

Each world card on **Worlds**, and the CONTINUE card on Home, show a
picture of that world: its land from above, drawn from the seed in the
world's save. It shows the hills, ponds, sand, rocky tops, trees, the
roads, a glow at each hearth, and the fogged land in mist. It is the
land as it was made: what players built is not in it. The heart is in
the middle; a card shows the middle of the picture.

- **Drawn once.** A picture is drawn when the launcher first sees a
  world's save, on a thread of its own, in about a second. The window
  does not wait for it: the dusk art is shown until it is ready. The
  launcher keeps it in `pictures/` in the Emberkeep folder, named
  `<world>-<seed>-<hexagons>-v<version>.png`, for example
  `w1-40613261-12-v1.png`. The next start reads that file and draws
  nothing.
- **Drawn again** only when the name no longer matches: a world with
  another seed (a new world that got the id of a removed one, or a copy
  of another world put in its folder), more players' land, or a new way
  of drawing (`worldmap.Version` in `internal/worldmap`). The world's
  older pictures are then removed.
- **Before the first save** a world has no seed to draw from, so it
  shows the dusk art. The launcher looks at each shown world's save again
  every 3 seconds, and reads it only if it changed, so the picture comes
  soon after the first save of a new world.
- **The dusk art stays** when a save cannot be read, or the picture
  cannot be made or kept. A save that is being written is looked at
  again later.
- **A kept picture is checked** before it is used: it must be a PNG of at
  most 4 MB, 480 by 270. A file that fails is drawn again and replaced.
  Deleting `pictures/` is safe: the pictures are drawn again.
- **Removing a world** removes its pictures. A picture that is being
  drawn at that moment may still be kept; it is never shown, and it is
  removed when a new world gets the same id and its own picture.

The picture is drawn by `internal/worldmap` from the land generator in
`internal/worldgen`, with no window and no graphics library, so the
launcher needs neither the game nor a server to make one.

## What is not built

- **A Mac program a player can double-click.** The Mac files are plain
  programs, not an app in a `.app` folder. They are started from Terminal.
- **More than one player on one computer.** The launcher keeps one name
  and one player key. Two people who share a computer are one player to a
  server, unless the game is started by hand with `-key`.
- **Letters outside English in the launcher's fields.** The launcher's
  font has none, so a name typed there is English letters, digits, spaces,
  `-` and `_`. The game itself takes other letters: start it by hand with
  `-name`.
- **Choices for a hosted server.** The launcher hosts on port 27400 with
  room for 12 players. For another port or size, run the server program
  itself.
- **Channels.** There is one line of releases, not `stable` and `test`.
- **Signing for Windows and macOS.** The programs are not signed with a
  certificate from Microsoft or Apple. Windows shows "Windows protected your
  PC" the first time the launcher runs; a Mac needs
  the steps in "Getting the game".
  The game itself, which the launcher downloads, is not stopped this way.
- **A folder window on every Linux desktop.** CHOOSE… needs
  `zenity` or `kdialog` on Linux. Without them the folder is typed or pasted,
  and its path can hold only English letters.
- **Moving the launcher's own folder** (settings, logs, world) in the
  window. `-dir` does it from a command line.
- **Putting a removed world back in the window.** It is done by hand.
- **More than 6 worlds,** and a different player per world.
