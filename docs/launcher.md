# The launcher and releases

The launcher is a small program that gets the newest version of the game and
starts it. A player downloads the launcher once. After that the launcher
keeps the game current.

![The launcher: the name of the game, one line that says what it did, and a PLAY button](images/launcher.png)

**Status.** The launcher, the update check and the tool that signs a release
are built and tested. **No release has been made yet**, and the launcher
holds no release key, so today it downloads nothing. See "What is not built".

## What it does

1. It asks where releases are published for the list of the newest
   release's files, and for the signature of that list.
2. It checks the signature. A list that is not signed by the makers of the
   game is refused.
3. If the game for this computer is already installed at that version, it
   downloads nothing.
4. Otherwise it downloads the game, and keeps it only if it is exactly the
   size and has exactly the hash the list gives.
5. It shows PLAY. Press Enter or click to start the game. The launcher then
   closes.

If any step fails, the launcher plays the version that is already installed,
and says why in one line. With no network a player can still play. If no
version is installed, PLAY stays grey.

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

## Where the game is kept

The folder is `Emberkeep` in the system's folder for settings:
`%AppData%\Emberkeep` on Windows, `~/Library/Application Support/Emberkeep`
on a Mac, `~/.config/Emberkeep` on Linux.

```text
Emberkeep/
  current                      the version in use: one line, such as 0.4.2
  versions/
    0.4.1/emberkeep-windows-amd64.exe
    0.4.2/emberkeep-windows-amd64.exe
```

- Each version has a folder of its own. An update never writes over a game
  that works.
- A download has another name until it has been checked, so a download that
  stops half way is never taken for the game.
- The version before is left on disk. Nothing removes old versions yet.
- The game is started with the `Emberkeep` folder as its working folder, so
  a `models` folder there is read. See [Making a character](models.md).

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

## What is trusted

The launcher trusts one thing: the public half of the release key, which is
built into it (`cmd/launcher/keys.go`). It does not trust the place the files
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

## What is not built

- **Releases.** No workflow builds the files and publishes them on a version
  tag yet. The key pair has not been made.
- **Host and Join.** The launcher only starts the game. There is no server
  program to host or join yet. See "Server and client" in the
  [architecture](architecture.md).
- **The launcher updating itself.** A new launcher is downloaded by hand.
- **Channels.** There is one line of releases, not `stable` and `test`.
- **Signing for Windows and macOS.** The programs are not signed with a
  certificate from Microsoft or Apple. Windows shows "Windows protected your
  PC" the first time the launcher runs; a Mac needs a right-click and Open.
  The game itself, which the launcher downloads, is not stopped this way.
- **Removing old versions.**
