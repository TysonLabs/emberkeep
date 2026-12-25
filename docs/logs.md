# Logs

Each program keeps a log: a text file that says what the program did and
when. A log is how a fault on someone else's computer is found afterwards.
The game on Windows has no console, so its log file is the only record
there is.

**Status.** Built. Not yet in a release: 0.1.0 keeps no log files.

## Where the logs are

The launcher puts every log in one folder, `logs`, in the
[Emberkeep folder](launcher.md#where-the-game-is-kept):
`%AppData%\Emberkeep\logs` on Windows,
`~/Library/Application Support/Emberkeep/logs` on a Mac.

**OPEN LOGS** in the launcher's **Settings**, **Files and logs**, opens that folder.

| File | Written by | What is in it |
|---|---|---|
| `game.log` | The game | One run of the game |
| `server.log` | The server | One run of a server the launcher started |
| `launcher.log` | The launcher | One run of the launcher |

- A log holds one run. When a program starts, the log of the run before is
  kept as `game.1.log`, the one before that as `game.2.log`, up to five.
- A log stops at 8 MB. Its last line then says that it is full.
- If two copies of a program run at once on Windows, both write to the
  same file. Each line is still whole.

**To report a fault:** press OPEN LOGS and send `game.log`. If the game has been
started again since the fault, send `game.1.log` as well. For a fault on a
server, send its `server.log` too.

### A program started by hand

| Program | Log by default | To change it |
|---|---|---|
| `emberkeep` | `logs/game.log` in the Emberkeep folder | `-log <file>`, or the environment variable `EMBERKEEP_LOG` |
| `emberkeep-server` | `logs/server.log` in the world's folder (`-dir`) | `-log <file>`, or the environment variable `EMBERKEEP_SERVER_LOG` |

- `-log none` keeps no log.
- The option comes before the environment variable.
- The server prints its log as well as keeping it. The file and what is
  printed are the same.
- A game started with `-screenshot` or `-bench` keeps no log unless `-log`
  says where.
- A log that cannot be opened is said once on standard error. The program
  then runs without one.

## What the game logs

```text
2026/12/15 08:59:15.597 emberkeep 0.1.1 started: windows amd64, 12 cores, go1.26.4, process 4312
2026/12/15 08:59:15.597 started with: -join=192.168.1.115 -key=...\player.key -name=Ann
2026/12/15 08:59:15.648 joined the server at 192.168.1.115:27400 as "Ann"; the world is coming
2026/12/15 08:59:15.695 the world has come: player 2 of 12, seed 2029459187, 5021 chunks (the welcome said 5021), 0 other events, 0.0 s
2026/12/15 08:59:15.703 drawing the land: 19600 chunks on 11 workers, player 2 of 12 at 1377.0 971.6
2026/12/15 08:59:15.9   graphics: ... the graphics card, its driver, the screen ...
2026/12/15 08:59:16.088 the land is loaded: 19600 chunks, 6269613 faces, 0.4 s
2026/12/15 09:00:16.100 running: 60 frames a second, 6269613 faces, 1 other players, at 1377 28 971
2026/12/15 09:14:02.511 stopped
```

- **Start:** the version, the system, the cores, and the options it was
  started with.
- **Join:** the address, the player's number, how many chunks the server
  promised and how many came, and how long that took.
- **Graphics:** everything the graphics library says while the window
  opens, which names the graphics card and its driver. After that, only
  warnings and errors.
- **Loading:** how far it is, every 5 seconds, and one line when it is done.
  Each says how many chunks went to the graphics card in how many frames,
  and how long that took: the first of each frame apart from the rest. Much
  time on the first says that the graphics driver waits there. Many
  `finished meshes wait` says that the uploads hold loading up, not the
  mesher. "The player comes in" then says that the loading screen went, and
  whether the plants and the detail near the player were there.
- **Running:** one line a minute: frames a second, faces on the graphics
  card, faces drawn in the last frame (chunks in view and the ground cover
  in view), other players, and where the player is. The example above is
  from before the faces drawn were added.
- **End:** `stopped`, or `stopped with an error:` and the error.
- **A crash:** what Go prints when a program fails outright, with where
  every part of the program was.

### Loading that stops

If no chunk is counted for 10 seconds while the land loads, the game:

1. writes a `WARNING` line with how far loading got;
2. writes how many chunks have not come from the mesher, how that compares
   with the count, and the nearest of them;
3. writes where every part of the program is (every goroutine);
4. shows on the loading screen: "The land has stopped loading", with a
   button that closes the game.

It is written once for each stop. If loading goes on again, the log says so.

This is for a fault seen once on Windows on 15 December 2026: after a
player left a server and joined again, every face was drawn but the count
of chunks stayed short of the total, so building never started. It could
not be made to happen again, and nothing had been written down.

## What the server logs

```text
2026/12/15 08:59:12 emberkeep-server 0.1.1, protocol 2, on darwin arm64 with 16 cores, process 68788
2026/12/15 08:59:13 loaded the world ... / made a new world with seed 40613261: 12 places (1.1s)
2026/12/15 08:59:13 listening on [::]:27400
2026/12/15 08:59:14 Ann joined as player 1 from 192.168.1.30:64557 (1 here)
2026/12/15 08:59:14 sending the world to Ann: 2188 events, 2.9 MB
2026/12/15 08:59:15 turned away 192.168.1.31:64566, who gave the name "Bo": the password is wrong
2026/12/15 09:00:13 since the last report: 1 here, 812 requests (3 changed blocks), 1 connections turned away, at most 0 KB waiting to be sent to one player
2026/12/15 09:00:13 saved the world in 88ms
2026/12/15 09:02:41 the connection of Ann ended: the game closed it
2026/12/15 09:02:41 Ann left (0 here)
```

- **Each join:** the name, the player's number, the address it came from,
  and how much of the world was sent.
- **Each connection turned away:** the address, the name it gave, and the
  reason: wrong password, wrong version, server full, name taken, and so on.
  A connection that ends before it joins is logged with how it ended.
- **Each leave:** how the connection ended: the game closed it, it sent
  something that is not a message, or the network error.
- **Each save:** how long it took, or why it failed.
- **Once a minute, if anything happened:** players here, requests taken,
  how many changed blocks, connections turned away, and the most data any
  one player had waiting to be sent. A quiet server writes nothing.

## What the launcher logs

- The version, the system, the folder the game is kept in, and where
  releases come from.
- Each step of the check for a newer release, as the window shows it. Not
  each step of a download.
- Each game and server it starts: the file, the options and the process
  number. Then how each ended.
- What a game prints on standard error. An older game that keeps no log of
  its own is recorded this way.
- A world picture that could not be read or kept (see "World pictures"
  in [the launcher](launcher.md#world-pictures)). A picture drawn as it
  should be is not logged.

## What is not logged

- **No password**, of a server or typed by a player. Tests check this.
- No player key.
- No chat: there is none yet.
- Not each move or each block. The server counts requests; the game writes
  the player's position once a minute.

A log does hold the player's name, the address of the server joined, the
addresses players join from, and the paths of files on the computer, which
often hold the name of the user's account. Read a log before you post it
in public.

A name is typed by a stranger. In the server's log it is in quotes, with
line ends written as `\n`, so a name cannot make a line that looks like
another event.

## In the code

| Where | What |
|---|---|
| `internal/logfile` | The log file: the runs kept, the size limit, crash output, and where a log goes |
| `cmd/emberkeep/gamelog.go` | What the game logs, and the watch on loading |
| `internal/host` | What the server logs, through `Options.Log` |
| `cmd/emberkeep-server` | Prints the log and keeps it in a file |
| `cmd/launcher` | Its own log, where the game and server keep theirs, and the OPEN LOGS button |
