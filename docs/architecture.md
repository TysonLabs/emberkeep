# Architecture

Technical decisions made so far, with the reason for each. Sections marked
**Planned** describe intent; nothing in them is built yet. The
[roadmap](roadmap.md) says what exists.

## Decisions

| Area | Decision | Reason |
|---|---|---|
| Language | Go for both client and server | One language, shared world and protocol code, and strong server tooling |
| Shape | Authoritative server, native client | The server owns world state, combat, and loot; this also blocks cheating |
| Single player | The client runs the server in-process | One code path for single player and multiplayer |
| Block size | 0.5 m | Visibly less blocky than 1 m blocks for 8× the data; 0.25 m would cost 64× |
| Textures | 32×32 pixels per block face, in one atlas | The target look; point-filtered so pixels stay crisp |
| Chunk size | 32×32×32 blocks (a 16 m cube) | Small enough to mesh and send quickly |
| World size | Fixed and small (target about 500 m × 500 m) | No endless terrain to stream; the whole world can stay loaded |
| Client library | `raylib-go` to start | Window, input, textures, and audio through a small API with no editor |
| Group size | Co-op for 2 to 8 players | A massive online world is out of scope |

## Units

- One block is 0.5 m. World positions in code are in **blocks** unless a name
  says metres.
- A chunk is 32 blocks per side. A chunk coordinate is a block coordinate
  divided by 32, rounded down.

## Code layout

| Path | Contents |
|---|---|
| `cmd/emberkeep` | The game client |
| `internal/world` | Block types, the block registry, and chunks. Shared by client and server |
| `internal/worldgen` | Terrain generation |
| `internal/mesh` | Turns a chunk into triangles, drawing only visible faces. No graphics library dependency, so it is unit tested |
| `internal/atlas` | Builds the block texture atlas. The textures are generated in code, so there are no image files |
| `internal/flycam` | The free-flying camera's maths |

Packages under `internal/` do not import the graphics library. Only code
under `cmd/` does. This keeps the shared code usable by a server with no
window, and lets it be unit tested without one.

## Rendering today

- The client draws one chunk, generated from the seed at chunk (0, 0, 0).
- The mesher emits a face only where a solid block borders a non-solid one.
  Blocks outside the chunk count as air, so the chunk's outer faces are drawn.
- Faces are not merged. Each visible face is two triangles.
- Lighting is a fixed brightness per face direction, stored in vertex colours.
  It stands in for real lighting.
- The atlas is point-filtered with no mipmaps, so distant textures shimmer.
- A block ID with no definition is drawn solid with a magenta checker, so bad
  data is visible.

## Planned: server and protocol

- The server generates and saves the world, validates every block change, runs
  the simulation tick, and broadcasts updates.
- The client receives chunks, builds meshes, renders, reads input, and predicts
  the local player's movement.
- The protocol starts as length-prefixed binary messages over TCP.
- Every message carries a **world ID** from the first version. A dungeon
  instance is another world the server runs beside the valley.
- Players, monsters, quest givers, and dropped items are all **entities**: one
  kind of server object with a position and state.
- Combat is decided on the server. The client asks to use an ability; the
  server decides hits, damage, and loot.
- Characters, inventories, and progress live in a database, not in world save
  files.
- Monsters, items, loot tables, and abilities are defined in data files.

## Planned: lighting

1. Start with a plain renderer: textured faces with simple directional shading.
2. Keep the renderer behind a small interface so it can be replaced.
3. Add ray tracing by stepping rays through the block grid in shaders. The
   world near the player is uploaded to the graphics card as a 3D texture.
4. Order of effects: sun shadows, then reflections on water and glass, then
   light-emitting blocks and bounced light with denoising.

The ray traced mode needs OpenGL 4.3 or later, so it targets Windows and Linux
with a modern graphics card. `raylib` does not expose what it needs, so the
renderer moves to `go-gl` at that point. macOS caps OpenGL at 4.1 and keeps the
plain renderer.

Hardware ray tracing through Vulkan is not planned. It would need a different
client language.
