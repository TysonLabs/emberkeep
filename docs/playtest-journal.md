# The playtest journal

For tuning a fight or a quest we need to know what happened, and where. The game can keep
that, on your own computers (#622). It is off until you turn it on. Nothing is sent
anywhere. There is no chat, no voice, no password and no key in it.

## Marks

Turn on **Playtest marks**: Esc, Settings, Playtest. Then press **F9** when something is worth
a word. The game keeps the moment of the press at once: a picture of the screen, the place,
the time, your level, weapon and health, your quest step, and the creatures within 40 blocks
with their levels and health.

Then a small box asks what happened. Enter saves your note. Esc keeps the mark with no note.
A mark is written before the box opens, so it is not lost when you close the box, or the
game. The world does not stop while you type.

In a fight the box waits until 5 seconds after the last blow. The words "Mark kept" show
until then. You can mark up to 12 moments in one fight and write about each of them after it;
more are kept too, but not asked about.

It works in every world, also on a friend's server: the server is told nothing.

### Where it is

In the folder `playtest` of the game's own folder, beside `settings.json`:

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/Emberkeep/playtest` |
| Windows | `%AppData%\Emberkeep\playtest` |
| Linux | `~/.config/Emberkeep/playtest` |

`marks.jsonl` has one JSON line for each mark (`"event":"mark"`) and one for each note
(`"event":"note"`, with the `id` of its mark). The pictures are beside it, at most 1600
pixels wide. To delete all of it, delete the folder. The game makes a new one.

**The limits:** 300 pictures, the oldest go first, and their words stay. `marks.jsonl` grows
to 8 MB, then becomes `marks.older.jsonl`, and a new one starts.

A goroutine of its own writes (`internal/journal`): the game never waits for the disk. When
the disk refuses, the game says so and goes on.
