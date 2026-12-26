package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The block shaders are raylib's defaults (texture × vertex colour × tint)
// with two changes, both there to keep each face inside its own atlas tile.
//
// First, the texture coordinate is interpolated at the centroid. With
// anti-aliasing on, a pixel on the edge of a face is otherwise sampled just
// outside the face, which lands in the neighbouring tile of the atlas.
//
// They also add the flash of light a big hit gives to the light baked into
// the vertex colours (cmd/internal/glow), and fade distant blocks into a fog colour, which gives the valley
// depth in the air and hides everything but the near water when diving.
//
// Second, the fragment shader picks the mipmap level itself and never goes
// past the last level that keeps tiles apart. It works the level out from a
// second, ordinary copy of the coordinate, because the rate of change of a
// centroid value is not reliable at face edges.
//
// The light of a lit chunk is baked in three parts (mesh.LightCode): the
// sky's, the sun's and the glow's. The fragment shader mixes them with
// the hour's colours of the sky's and the sun's light (internal/daytime,
// #400), so a chunk never has to be meshed again as the day passes.
// Everything else drawn with the block material (the plain look, the far
// outlines, the overlays) has its light in its colour, and is tinted by
// the hour's share of the day's light.
//
// Third, a face the mesher joined from several blocks' faces (mesh.Mesh's
// Repeats) has texture coordinates that run on past its tile, one tile per
// block. The fragment shader takes the tile's width off once for each
// whole block the point is into the face, so the tile is laid again on
// each block, exactly as on faces one block wide. The mipmap level still
// comes from the running coordinate, so it is the same as before too.
const blockVertexShader = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec2 vertexTexCoord2; // mesh.Mesh's Repeats; 0 for meshes without them
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
// The wind on the Keep's banners (#369 K11, alive.go): the time in
// seconds, how far the cloth sways in blocks (0: still) and how many
// seconds a wave takes. A banner's faces have an alpha of 254
// (mesh.BannerAlpha) and are never joined, so each corner moves.
uniform vec3 wind;
centroid out vec2 fragTexCoord;
centroid out vec2 fragRepeat;
out vec2 smoothTexCoord;
out vec4 fragColor;
out float fragDepth;
out vec2 fragPlace; // where the point is on the ground plane, in blocks
out vec3 fragWorld; // where the point is in the world, in blocks
void main() {
    vec3 pos = vertexPosition;
    if (wind.y > 0.0 && abs(vertexColor.a * 255.0 - 254.0) < 0.5) {
        // Waves run down the cloth, from the wind in the west.
        vec3 at = (matModel * vec4(pos, 1.0)).xyz;
        float phase = at.y * 0.35 + 6.2831853 * wind.x / wind.z + at.x * 0.11 + at.z * 0.13;
        pos.x += wind.y * sin(phase);
        pos.z += wind.y * 0.5 * sin(phase * 0.7 + 1.3);
    }
    fragWorld = (matModel * vec4(pos, 1.0)).xyz;
    fragPlace = fragWorld.xz;
    fragTexCoord = vertexTexCoord;
    fragRepeat = vertexTexCoord2;
    smoothTexCoord = vertexTexCoord;
    fragColor = vertexColor;
    gl_Position = mvp * vec4(pos, 1.0);
    fragDepth = gl_Position.w; // distance in front of the camera, in blocks
}
`

// The %d are the most placed hexagons there can be, the atlas size in
// pixels and the last usable mipmap level. The two %s are a tile's width
// and height in texture coordinates, the height negative as v runs up a
// face from v1 to v0 (atlas.UV).
const blockFragmentShader = `#version 330
centroid in vec2 fragTexCoord;
centroid in vec2 fragRepeat;
in vec2 smoothTexCoord;
in vec4 fragColor;
in float fragDepth;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform vec3 fogColor;
uniform vec3 fogRange; // where fog starts, where it is thickest, and how thick
// The fog over land that is not placed (worldgen.Land.Mist): the middles of
// the placed hexagons, how many there are, and half the distance across a
// hexagon, the depth of the fog, the thickness it gathers near the border,
// and over how many blocks it does.
uniform vec2 placed[%d];
uniform int placedCount;
uniform vec4 mist;
// The mist in the Keep's Chasm (worldgen.Land.KeepMist): its middle and
// its inner and outer radius, and the heights of the mist's top and the
// Chasm's floor. chasm.w is 0 with no Chasm.
uniform vec4 chasm;
uniform vec2 chasmY;
// The fog round the Keep (#369 K4, far.go farZone): its middle, and the
// radius within which the fog is farFog's and the radius by which it is
// the air's again (0: no Keep); farFog's start, end and most, and how much
// of it to use (none under water).
uniform vec4 farZone;
uniform vec4 farFog;
// The Keep's great cavern (worldgen.Land.KeepHall): its middle, reach and
// top, its bottom, and the light that fills it (#433). hall.z is 0 with
// none.
uniform vec4 hall;
uniform float hallBottom;
uniform vec3 hallLight;
// keepLit is where the Keep's own light is (keeplight.go): its middle, how
// far it reaches, 0 for no Keep, and its floor. keepFill is the light its
// pale stone throws into shade by day, and keepIn its fires' indoors.
uniform vec4 keepLit;
uniform vec3 keepFill;
uniform vec3 keepIn;
// The Great Hall: its walls from (x, z) to (z, w) of keepHall, and from the
// first height of keepHallY to the second.
uniform vec4 keepHall;
uniform vec2 keepHallY;
// The Bubbling Bog (#567, bog.go): the middles of its hexagons and how many
// there are, 0 for none; the height of its pools; and the lanterns nearest
// to the camera, each with its strength. There the baked light of glowing
// blocks is the pools' lime, and the lanterns' own light is added.
uniform vec2 bogHex[%d];
uniform int bogCount;
uniform float bogY;
uniform vec4 bogLamp[%d];
uniform vec3 bogMist;
// The Mossy Meadowlands (#570, meadow.go): the middles of its hexagons and
// how many there are, 0 for none.
uniform vec2 meadowHex[%d];
uniform int meadowCount;
// The Goblin Crags (#575, crags.go): the middles of their hexagons, with 1
// for the quarry, and how many there are, 0 for none.
uniform vec3 cragsHex[%d];
uniform int cragsCount;
// The Whispering Amberwood (#576, amberwood.go): the middles of its hexagons
// and how many there are, 0 for none, and the height of its ground, below
// which mist lies in its hollows.
uniform vec2 amberHex[%d];
uniform int amberCount;
uniform float amberY;
// Dragon's Mountain Keep (#578, mountain.go): the middle of its hexagon, and
// how many there are, 0 for none.
uniform vec2 mountainHex[%d];
uniform int mountainCount;
// The tended grass round the hearths nearest to the camera (#570,
// tended.go): where each is, and 1 for one that is there. turf is the first
// and the last material of grass in detail's palette.
uniform vec3 tended[%d];
uniform vec2 turf;
in vec2 fragPlace;
in vec3 fragWorld;
uniform vec3 sunDir;
uniform float flowTime; // how far flowing water's streaks have moved, in tiles (0 to 1)
// 1 while fine detail is drawn (#459): the texture is then detail's
// palette, and its alpha is each material's grain (detail.Grain), not a
// transparency.
uniform float grain;
// The hour's light (#400): the colours of the sky's and the sun's light
// for a code of 1, the glow's, and a face that glows itself (mesh.LightCode);
// coded says the colours are codes (a lit chunk); dayTint is what other
// colours are multiplied by.
uniform vec3 skyCol;
uniform vec3 sunCol;
uniform vec3 lampCol;
uniform vec3 faceCol;
uniform float coded;
uniform float lifeT; // the seconds the lamps breathe by (life.go); below 0: they are still
uniform vec3 dayTint;
// SHADOW
// GLOW
out vec4 finalColor;
// A number from the place of a cell of the world's grid, the same every
// time and on every card.
uint grainHash(vec3 c) {
    uint h = uint(int(c.x)) * 0x9E3779B1u ^ uint(int(c.y)) * 0xC2B2AE3Du ^ uint(int(c.z)) * 0x85EBCA77u;
    h ^= h >> 15; h *= 0x2C1B3C6Du; h ^= h >> 12; h *= 0x297A2D39u; h ^= h >> 15;
    return h;
}
// The grain of a material of fine detail at a point of a face: a little
// lighter or darker for each 3 cm voxel of the world's grid, in four
// shades, and again in patches four voxels across; along one axis the
// voxels are drawn out into streaks, the grain of wood. It costs no faces
// and never moves, because it is counted on the world's grid. It fades
// out where a voxel is smaller than a pixel, and the patches a little
// later. code is detail.Grain: the strength in its low six bits, in
// 255ths, and over them 0 for speckle or 1, 2 and 3 for streaks along x,
// y and z.
float grainOf(int code, vec3 world) {
    vec3 fn = normalize(cross(dFdx(world), dFdy(world)));
    vec3 q = world * 16.0 - fn * 0.5; // inside the voxel behind the face
    float span = max(length(dFdx(world)), length(dFdy(world))) * 16.0; // voxels a pixel
    float near = 1.0 - smoothstep(0.6, 1.5, span);
    float far = 1.0 - smoothstep(2.4, 6.0, span);
    if (far <= 0.0) {
        return 1.0;
    }
    int kind = code / 64;
    vec3 c = floor(q);
    vec3 big = floor(q / 4.0);
    if (kind > 0) {
        int ax = kind - 1;
        float along = c[ax];
        c[ax] = 0.0;
        float start = float(grainHash(c) >> 9 & 15u);
        c[ax] = 1.0 + floor((along + start) / 11.0);
        big = floor(q / 2.0);
        big[ax] = 0.0;
    }
    float fineShade = float(grainHash(c) >> 8 & 3u) / 1.5 - 1.0;
    float patchShade = float(grainHash(big + vec3(7.0, 3.0, 5.0)) >> 8 & 3u) / 1.5 - 1.0;
    float strength = float(code - kind * 64) / 255.0;
    return 1.0 + strength * (fineShade * near + 0.6 * patchShade * far);
}
// flick is a lamp's breath: at most a share a either way, one over a few
// blocks, so that no seam shows.
float flick(vec3 p, float a) {
    if (lifeT < 0.0) return 1.0;
    float h = p.x * 0.9 + p.y * 0.5 + p.z * 1.1;
    return 1.0 + a * (0.6 * sin(lifeT * 6.1 + h) + 0.4 * sin(lifeT * 9.7 - h * 1.7));
}
void main() {
    vec2 px = smoothTexCoord * %d.0;
    vec2 dx = dFdx(px), dy = dFdy(px);
    float level = 0.5 * log2(max(dot(dx, dx), dot(dy, dy)));
    // The vertex colour is the light baked in when the chunk was meshed;
    // a hit's flash adds to it (cmd/internal/glow).
    vec3 baked = fragColor.rgb * dayTint;
    // How deep inside the bog the point is: 0 at its border and outside, 1
    // from 14 blocks in, and 1 on a side two of its hexagons share, where
    // each gives a half.
    float bog = 0.0;
    for (int i = 0; i < bogCount; i++) {
        vec2 d = abs(fragPlace - bogHex[i]);
        bog += clamp(0.5 - (max(d.y, d.x * 0.8660254 + d.y * 0.5) - mist.x) / 28.0, 0.0, 1.0);
    }
    bog = clamp(2.0 * bog - 1.0, 0.0, 1.0);
    float meadow = 0.0; // the same of the meadow
    for (int i = 0; i < meadowCount; i++) {
        vec2 d = abs(fragPlace - meadowHex[i]);
        meadow += clamp(0.5 - (max(d.y, d.x * 0.8660254 + d.y * 0.5) - mist.x) / 28.0, 0.0, 1.0);
    }
    meadow = clamp(2.0 * meadow - 1.0, 0.0, 1.0);
    float crags = 0.0, quarry = 0.0; // the same of the crags, and of their quarry alone
    for (int i = 0; i < cragsCount; i++) {
        vec2 d = abs(fragPlace - cragsHex[i].xy);
        float deep = clamp(0.5 - (max(d.y, d.x * 0.8660254 + d.y * 0.5) - mist.x) / 28.0, 0.0, 1.0);
        crags += deep;
        quarry += deep * cragsHex[i].z;
    }
    crags = clamp(2.0 * crags - 1.0, 0.0, 1.0);
    float amber = 0.0; // the same of the Amberwood
    for (int i = 0; i < amberCount; i++) {
        vec2 d = abs(fragPlace - amberHex[i]);
        amber += clamp(0.5 - (max(d.y, d.x * 0.8660254 + d.y * 0.5) - mist.x) / 28.0, 0.0, 1.0);
    }
    amber = clamp(2.0 * amber - 1.0, 0.0, 1.0);
    float mountain = 0.0; // the same of the mountain
    for (int i = 0; i < mountainCount; i++) {
        vec2 d = abs(fragPlace - mountainHex[i]);
        mountain += clamp(0.5 - (max(d.y, d.x * 0.8660254 + d.y * 0.5) - mist.x) / 28.0, 0.0, 1.0);
    }
    mountain = clamp(2.0 * mountain - 1.0, 0.0, 1.0);
    if (coded > 0.5) {
        vec3 lamps = mix(mix(lampCol, vec3(0.50, 1.05, 0.24), bog), vec3(0.72, 0.84, 0.74), meadow);
        // The fires' light is pale gold and the crystals' cyan: no lamp in the
        // crags makes their terracotta glow like a danger mark.
        lamps = mix(lamps, mix(vec3(0.86, 0.74, 0.48), vec3(0.20, 0.86, 1.00), min(quarry, 1.0)), crags);
        // The lantern mushrooms' light is pale gold, never the orange of danger.
        lamps = mix(lamps, vec3(0.92, 0.84, 0.50), amber);
        // The vents' light is amber-gold, yellower than a danger mark.
        lamps = mix(lamps, vec3(0.90, 0.74, 0.34), mountain);
        baked = fragColor.b > 0.998 ? mix(faceCol, vec3(1.0), max(max(max(bog, meadow), max(crags, amber)), mountain)) * flick(fragWorld, 0.07) : min(skyCol * fragColor.r + sunCol * fragColor.g + lamps * fragColor.b * flick(fragWorld * 0.15, 0.06), vec3(1.0));
        if (hall.z > 0.0 && fragColor.b <= 0.998) {
            // The great cavern is filled with the ember's warm light, so its
            // far walls and roof show, at every hour.
            float r = length(fragWorld.xz - hall.xy);
            float inside = (1.0 - smoothstep(hall.z - 6.0, hall.z + 6.0, r)) * step(hallBottom, fragWorld.y) * (1.0 - smoothstep(hall.w - 2.0, hall.w + 2.0, fragWorld.y));
            baked = min(baked + hallLight * inside, vec3(1.0));
        }
        if (keepLit.z > 0.0 && fragColor.b <= 0.998) {
            float inside = (1.0 - smoothstep(keepLit.z - 8.0, keepLit.z + 8.0, length(fragWorld.xz - keepLit.xy))) * step(keepLit.w, fragWorld.y);
            float in_ = 1.0 - smoothstep(0.50, 0.70, fragColor.r); // under a roof: the sky hardly reaches it
            vec3 more = keepFill * fragColor.r * (1.0 - min(fragColor.g / 0.7, 1.0)) * (1.0 - in_) + keepIn * min(fragColor.r / 0.25, 1.0) * in_;
            // The Great Hall's windows are so tall that the sky reaches all of
            // it, and by night it would be dark between its fires.
            if (fragWorld.y > keepHallY.x && fragWorld.y < keepHallY.y && all(greaterThan(fragWorld.xz, keepHall.xy)) && all(lessThan(fragWorld.xz, keepHall.zw))) {
                more = max(more, keepIn * 1.35 * min(fragColor.r / 0.25, 1.0));
            }
            baked = min(baked + more * inside, vec3(1.0));
        }
    }
    if (coded > 0.5 && bog > 0.0 && fragColor.b <= 0.998) {
        // The night over the bog is a deep green dusk, never black.
        baked += (1.0 - 0.75 * min(skyCol.g + sunCol.g, 1.0)) * vec3(0.24, 0.31, 0.27) * bog * (0.4 + 0.6 * fragColor.r);
        vec3 n = normalize(cross(dFdx(fragWorld), dFdy(fragWorld)));
        for (int i = 0; i < %d; i++) {
            vec3 to = bogLamp[i].xyz - fragWorld;
            float d = length(to);
            float near = max(1.0 - d / 18.0, 0.0);
            baked += vec3(1.55, 1.22, 0.70) * bogLamp[i].w * near * near * (0.45 + 0.55 * max(dot(n, to / max(d, 0.01)), 0.0));
        }
        baked = min(baked, vec3(1.0));
    }
    if (coded > 0.5 && meadow > 0.0 && fragColor.b <= 0.998) {
        // The night over the meadow is moonlit, never black.
        baked = min(baked + (1.0 - min(skyCol.g + sunCol.g, 1.0)) * vec3(0.29, 0.37, 0.42) * meadow * (0.45 + 0.55 * fragColor.r), vec3(1.0));
    }
    if (coded > 0.5 && crags > 0.0 && fragColor.b <= 0.998) {
        // The night over the crags is a cool dusk, never black.
        baked = min(baked + (1.0 - min(skyCol.g + sunCol.g, 1.0)) * mix(vec3(0.31, 0.33, 0.42), vec3(0.23, 0.34, 0.44), min(quarry, 1.0)) * crags * (0.45 + 0.55 * fragColor.r), vec3(1.0));
    }
    if (coded > 0.5 && amber > 0.0 && fragColor.b <= 0.998) {
        // The night under the Amberwood's crowns is a warm lantern dusk, never
        // black, and the gold of the leaves stays gold.
        baked = min(baked + (1.0 - min(skyCol.g + sunCol.g, 1.0)) * vec3(0.48, 0.44, 0.45) * amber * (0.50 + 0.50 * fragColor.r), vec3(1.0));
    }
    if (coded > 0.5 && mountain > 0.0 && fragColor.b <= 0.998) {
        // The night over the mountain is a cold dusk, never black.
        baked = min(baked + (1.0 - min(skyCol.g + sunCol.g, 1.0)) * vec3(0.33, 0.36, 0.50) * mountain * (0.45 + 0.55 * fragColor.r), vec3(1.0));
    }
    // A banner's alpha (254) marks its cloth for the wind: it is drawn whole.
    vec4 lit = vec4(glowLit(fragWorld, baked), fragColor.a > 0.99 ? 1.0 : fragColor.a);
    // Back to the face's own tile on a joined face (see blockVertexShader).
    vec2 uv = fragTexCoord - vec2(%s, %s) * floor(fragRepeat);
    // FLOW
    vec4 texel = textureLod(texture0, uv, clamp(level, 0.0, %d.0));
    float mown = 0.0;
    for (int i = 0; i < %d; i++) {
        mown = max(mown, tended[i].z * (1.0 - smoothstep(%d.0, %d.0, length(fragPlace - tended[i].xy))));
    }
    if (mown > 0.0) {
        // Only the game's own grass, never a green block of a player's.
        vec2 size = grain > 0.5 ? vec2(textureSize(texture0, 0)) : vec2(%d.0);
        vec2 cell = floor(uv * size);
        float is = cell.y * size.x + cell.x;
        if (grain > 0.5 ? is > turf.x - 0.5 && is < turf.y + 0.5 : abs(is - %d.0) < 0.5) {
            // Lighter, and more even: fine detail's patches of dry grass fade.
            vec3 light = min(texel.rgb * vec3(1.28, 1.20, 1.16) + vec3(0.03, 0.03, 0.0), vec3(1.0));
            texel.rgb = mix(texel.rgb, mix(light, vec3(0.42, 0.65, 0.27), grain > 0.5 ? 0.6 : 0.2), mown);
        }
    }
    if (grain > 0.5) {
        int code = int(floor((1.0 - texel.a) * 255.0 + 0.5));
        texel.a = 1.0;
        if (code > 0) {
            texel.rgb = min(texel.rgb * grainOf(code, fragWorld), vec3(1.0));
        }
    }
    vec4 color = texel * colDiffuse * lit;
    if (shadowTint.a > 0.0) {
        // The character's shadow falls only on faces the sun reaches. The
        // way a face points is found from how the place changes across it.
        vec3 n = normalize(cross(dFdx(fragWorld), dFdy(fragWorld)));
        float shade = figureShade(fragWorld) * smoothstep(0.0, 0.15, dot(n, sunDir));
        color.rgb = mix(color.rgb, color.rgb * shadowTint.rgb, shade * shadowTint.a);
    }
    if (hall.z > 0.0 && fragColor.a < 0.99 && length(fragWorld.xz - hall.xy) < hall.z && fragWorld.y > hallBottom && fragWorld.y < hall.w) {
        // In the great cavern a waterfall's sides are white water, catching
        // the ember's light (#433); the lake stays clear.
        vec3 n = normalize(cross(dFdx(fragWorld), dFdy(fragWorld)));
        float side = 1.0 - smoothstep(0.2, 0.5, abs(n.y));
        color.rgb = mix(color.rgb, vec3(0.93, 0.9, 0.84) * (0.75 + 0.25 * color.b / max(color.r + color.g + color.b, 0.01) * 3.0), 0.55 * side);
        color.a = mix(color.a, 0.9, side);
    }
    float fog = clamp((fragDepth - fogRange.x) / (fogRange.y - fogRange.x), 0.0, 1.0) * fogRange.z;
    if (farZone.w > 0.0 && farFog.w > 0.0) {
        // Round the Keep the fog is lighter, so it reads against the sky
        // from the farthest plot; it fades back to the air's fog past its
        // Chasm.
        float clear = clamp((fragDepth - farFog.x) / (farFog.y - farFog.x), 0.0, 1.0) * farFog.z;
        float inside = 1.0 - smoothstep(farZone.z, farZone.w, length(fragPlace - farZone.xy));
        fog = mix(fog, min(fog, clear), inside * farFog.w);
    }
    if (placedCount > 0) {
        // How far outside the nearest placed hexagon (hexgrid.Grid.Outside).
        float outside = 1.0e9;
        for (int i = 0; i < placedCount; i++) {
            vec2 d = abs(fragPlace - placed[i]);
            outside = min(outside, max(d.y - mist.x, d.x * 0.8660254 + d.y * 0.5 - mist.x));
        }
        if (outside > 0.0) {
            fog = max(fog, mist.z * smoothstep(0.0, mist.w, outside) + (1.0 - mist.z) * min(1.0, outside / mist.y));
        }
    }
    vec3 haze = fogColor;
    if (bog > 0.0 && fragWorld.y < bogY + 14.0) {
        // Mist lies low over the bog: thin at the feet, thicker far away.
        float low = 1.0 - smoothstep(bogY, bogY + 14.0, fragWorld.y);
        float m = bog * low * 0.42 * smoothstep(14.0, 95.0, fragDepth);
        if (m > fog) {
            haze = mix(bogMist, fogColor, fog);
            fog = m;
        }
    }
    if (amber > 0.0 && fragWorld.y < amberY - 0.6) {
        // Mist fills the Amberwood's hollows, thicker with depth.
        float m = amber * (0.20 + 0.36 * clamp((amberY - fragWorld.y) / %d.0, 0.0, 1.0)) * smoothstep(2.0, 16.0, fragDepth);
        if (m > fog) {
            haze = max(fogColor, vec3(0.34, 0.35, 0.40));
            fog = m;
        }
    }
    if (chasm.w > 0.0 && fragWorld.y < chasmY.x) {
        // In the Chasm a blue-grey mist thickens with depth and darkens
        // towards the floor, so it reads as depth, not as snow; it thins
        // out at its edges. Lit by the hour: dark at night.
        float r = length(fragWorld.xz - chasm.xy);
        float edge = smoothstep(chasm.z - 16.0, chasm.z + 4.0, r) * (1.0 - smoothstep(chasm.w - 4.0, chasm.w + 2.0, r));
        float deep = clamp((chasmY.x - fragWorld.y) / max(chasmY.x - chasmY.y, 1.0), 0.0, 1.0);
        float m = edge * (0.15 + 0.55 * deep);
        if (m > fog) {
            vec3 high = vec3(0.42, 0.48, 0.56), low = vec3(0.10, 0.13, 0.18);
            haze = mix(high, low, deep) * dayTint;
            fog = m;
        }
    }
    finalColor = vec4(mix(color.rgb, haze, fog), color.a);
    // Sunset can turn even golden leaves orange. Keep bright, saturated
    // gold above the danger hue of 33 degrees, allowing for byte rounding.
    if (amber > 0.0 && finalColor.r >= 0.7 && finalColor.b <= 0.5 * finalColor.r) {
        finalColor.g = max(finalColor.g, mix(finalColor.b, finalColor.r, 33.0 / 60.0) + 2.0 / 255.0);
    }
}
`

// flowShader moves the streaks of flowing water (#388): a point on one of
// the four flow tiles (world.TileFlowDown, Up, Right and Left, in that
// order) takes the tile's colour from a little way back along the way it
// runs, wrapping round the tile, so the streaks move that way. The %d are
// the tiles in a row of the atlas and the first flow tile.
const flowShader = `{
        vec2 cell = floor(uv * %d.0);
        float k = cell.y * %d.0 + cell.x - %d.0;
        if (k > -0.5 && k < 3.5) {
            vec2 way = k < 0.5 ? vec2(0.0, 1.0) : k < 1.5 ? vec2(0.0, -1.0) : k < 2.5 ? vec2(1.0, 0.0) : vec2(-1.0, 0.0);
            uv = (cell + fract(uv * %d.0 - cell - way * flowTime)) / %d.0;
        }
    }`

// flowSpeed is how fast flowing water's streaks move, in blocks a second.
const flowSpeed = 1.5

// blockFragment is the block fragment shader with its numbers filled in.
func blockFragment() string {
	u0, v0, u1, v1 := atlas.UV(0)
	span := func(f float32) string { return strconv.FormatFloat(float64(f), 'f', -1, 32) }
	row := atlas.Size / atlas.TileSize
	flow := fmt.Sprintf(flowShader, row, row, world.TileFlowDown, row, row)
	return strings.Replace(fmt.Sprintf(blockFragmentShader, worldgen.MaxPlaced, bog.MaxHexes, bogLampsMost, meadow.MaxHexes, crags.MaxHexes, amberwood.MaxHexes, mountain.MaxHexes, tendedMost, atlas.Size, bogLampsMost, span(u1-u0), span(v0-v1), atlas.MaxMipLevel, tendedMost, tendedReach-tendedFade, tendedReach, row, world.TileGrassTop, amberwood.HollowDeep), "// FLOW", flow, 1)
}

// drawn is one chunk on the graphics card. A mesh with no vertices is not
// there: the chunk has nothing of that kind to draw.
type drawn struct {
	at     rl.Matrix
	middle [3]float64 // the chunk's middle, in blocks
	solid  rl.Mesh    // every solid face: opaque, dressed and near are runs of it (solidMesh)
	water  rl.Mesh
	opaque meshRun // the faces of the blocks without detail
	// dressed is the plain faces of the blocks fine detail is drawn for
	// (mesh.ChunkMesh.Dressed, #459), one run a cell, and cells the cell
	// of each that has any (detail_view.go). A cell is drawn either as
	// its detail or as its part here, never both.
	//
	// near is the plain faces of the blocks that are in detail only at
	// 6 cm and finer (mesh.ChunkMesh.Near): drawn while the cell is plain
	// and while its detail is the coarse one.
	dressed   [mesh.DressedParts]meshRun
	near      [mesh.DressedParts]meshRun
	cells     [mesh.DressedParts]*detailCell
	partFaces [mesh.DressedParts]int
	nearFaces [mesh.DressedParts]int
	// parted and coarse are the mixed and chipped blocks of each cell, with
	// every small cube and at half fineness (mesh.ChunkMesh.Parted): one of
	// the two is drawn, by distance.
	parted, coarse           [mesh.DressedParts]rl.Mesh
	partedFaces, coarseFaces [mesh.DressedParts]int
	faces                    int
}

// fog is how blocks fade with distance. Distances are in blocks.
type fog struct {
	color      rl.Color
	start, end float32 // where it begins and where it is thickest
	most       float32 // how much of the block colour it replaces at the end
}

var (
	// airFog also gives the sky its colour. It never fully hides the far
	// mountains: the whole valley should stay in view.
	airFog = fog{rl.NewColor(135, 190, 235, 255), 90, 760, 0.8}
	// waterFog is what the player sees with the eyes under water.
	waterFog = fog{rl.NewColor(28, 78, 128, 255), 0, 56, 1}
	// hallFog is the haze in the Keep's great cavern (#433): warm and far,
	// so the far wall and the roof show through it.
	hallFog = fog{rl.NewColor(62, 44, 36, 255), 90, 640, 0.55}
	// hallLight is the light that fills the great cavern.
	hallLight = [3]float32{0.25, 0.22, 0.21}
	// caveFog is what the player sees deep in a cavern (#368): a warm dark,
	// not the sky.
	caveFog = fog{rl.NewColor(20, 16, 14, 255), 40, 260, 0.9}
)

// between gives the fog a share t of the way from a to b.
func between(a, b fog, t float32) fog {
	mix := func(p, q uint8) uint8 { return uint8(float32(p) + (float32(q)-float32(p))*t + 0.5) }
	return fog{
		color: rl.NewColor(mix(a.color.R, b.color.R), mix(a.color.G, b.color.G), mix(a.color.B, b.color.B), 255),
		start: a.start + (b.start-a.start)*t, end: a.end + (b.end-a.end)*t, most: a.most + (b.most-a.most)*t,
	}
}

// fieldOfView is the vertical view angle in degrees.
const fieldOfView = 70

// chunkRadius is the distance from a chunk's middle to its corners, in blocks.
var chunkRadius = world.ChunkSize * math.Sqrt(3) / 2

// underRockFar is how far away, across the level, a chunk deep in the rock
// is left undrawn while the camera is over the rock (#368).
const underRockFar = 64

// underRock reports whether the chunk with its middle at middle is deep in
// the rock, where the caverns are, and far from a camera at eye that is
// over the rock: it cannot be seen, as rock stands between, so it is not
// drawn. Near ones are, so a cavern shows down a shaft dug into it.
func underRock(eye, middle [3]float64) bool {
	deep := float64((worldgen.RockChunks - 1) * world.ChunkSize)
	return eye[1] >= worldgen.Lift && middle[1]+world.ChunkSize/2 <= deep &&
		math.Hypot(middle[0]-eye[0], middle[2]-eye[2]) > underRockFar
}

// keepRock is the rock round the Keep's caverns (worldgen.Land.KeepHidden):
// its middle, radius and top. ok is false with no caverns.
type keepRock struct {
	x, z, radius, top float64
	wells             [][4]float64 // never hidden: they open it from above
	ok                bool
}

// deepHides is underRock except while the camera is down in the Keep's
// caverns. Their lake starts at deep's top, so its transparent water can
// show the bed in the deep chunks from more than underRockFar away.
func (k keepRock) deepHides(eye, middle [3]float64) bool {
	down := k.ok && eye[1] < k.top && math.Hypot(eye[0]-k.x, eye[2]-k.z) <= k.radius
	return !down && underRock(eye, middle)
}

// keepRockFar is how far away, across the level, a chunk in the rock round
// the Keep's caverns must be to be left out. A line of sight down a well
// (12 blocks across, 116 deep through the rock) leans at most 12 in 116,
// so from the world's top it meets the hall's floor within 40 blocks; a
// well of 32 would within 97.
const keepRockFar = 100

// hides reports whether the chunk with its middle at middle is inside the
// rock round the Keep's caverns, and far from a camera at eye that is
// over it: the Crag's rock stands between, so it is not drawn. Near ones
// are, so the hall shows down a well; and all are once the camera is down
// in the caverns, a well or the Chasm (#433).
func (k keepRock) hides(eye, middle [3]float64) bool {
	const half = world.ChunkSize / 2
	for _, w := range k.wells {
		if middle[0]+half > w[0] && middle[0]-half < w[2] && middle[2]+half > w[1] && middle[2]-half < w[3] {
			return false
		}
	}
	return k.ok && eye[1] >= k.top && middle[1]+half <= k.top &&
		math.Hypot(math.Abs(middle[0]-k.x)+half, math.Abs(middle[2]-k.z)+half) <= k.radius &&
		math.Hypot(middle[0]-eye[0], middle[2]-eye[2]) > keepRockFar
}

// scene is everything drawn in the 3D view.
type scene struct {
	// keepRock is the rock round the Keep's caverns, left out from over it.
	keepRock keepRock
	// detail is the fine detail drawn over the chunks' blocks (#459,
	// detail_view.go); nil when its data could not be read. loaded says
	// the land has loaded: no detail is made before.
	detail *detailView
	// work is the budget of what is made on the frame thread (framework.go).
	work   frameWork
	loaded bool
	// wild is the land's animals (wildlife.go, #387).
	wild *wild
	// ducks are the Duck Families of the meadow's streams (ducks.go, #570).
	ducks ducks
	// cast is those who talk (cast.go, #463).
	cast  *castView
	giant giantLook // the light round the Old Keeper (giantdraw.go, #485)
	// life is the signs of life and light (life.go, #459).
	life  *lifeView
	lifeT int32 // the shader's lifeT: the seconds the lamps breathe by
	// alive is the Keep's life (alive.go): its birds, spray, light shafts
	// and the wind in its banners; nil away from the land.
	alive *keepAlive
	// again is the chunks to mesh again in the background (remesh.go).
	again remesher
	// regrow is the carved blocks growing back, drawn at regrowNow on the
	// game's clock, through overlay.
	regrow    *carving.Regrow
	regrowNow float64
	overlay   carving.Overlay
	// pops are the blocks placed in Build Mode popping in (#280), drawn at
	// popsNow on the game's clock, through popOverlay. While one pops the
	// chunks round it are not meshed again (remesh).
	pops       *buildfx.Pops
	popsNow    float64
	popOverlay carving.Overlay
	// arms are the player's own arms, and what they hold, in first person
	// this frame, or nil; armsLayer is the picture they are drawn into.
	arms *figure.FirstPerson
	// trails are the swings' trails drawn in the world; armsTrail is the
	// player's own in first person, drawn with the arms.
	trails    []*impact.Trail
	armsTrail *impact.Trail
	armsLayer figure.Canvas
	// ground is the shape to draw on the ground this frame, or nil.
	things map[int]*seen      // what is in the world besides players
	dprops map[int]proto.Prop // a dungeon's props (#324)
	// dpieces and hpieces are the pieces of a dungeon's props and the
	// hearth's, as meshes.
	dpieces, hpieces *setPieces
	// keepChests are the Keep's chests near, as this keeper sees them, and
	// keepChestT the time their glow breathes by (#451).
	keepChests []keepChestShown
	keepChestT float64
	loot       []lootShown    // the loot on the ground (loot_drops.go, #604)
	lootArt    lootArt        // the pictures of the keeper's loot (lootpane_draw.go, #604)
	quest      questScene     // what the quests draw (#464)
	rack       rackShown      // the Starter Weapon Rack (rack.go, #609)
	waystones  waystonesShown // the pillars and the swirls (waystones.go, #633)
	heroic     heroicShown    // the banners and the plaques (heroic.go, #635)
	charms     charmsShown    // the keepsakes' looks (charms.go, #466)
	hints      hintArt        // the pictures of the mixes and Echoes (codexhintsdraw.go, #483)
	echoes     []echoLook     // the Echoes' (echoes.go, #486)
	bubbles    []bubbleLook   // the Hearth-Bubbles (hearthbubble.go, #609)
	ground     *impact.Shape
	// The gear on armour stands (stands.go, #604).
	stands       []standDrawn
	standMade    standMade
	standPicture standPicture
	// thrown is what the player's hits throw up, and frames its pictures.
	thrown *impact.Effects
	frames impact.Frames
	// telegraphs are the enemy attacks shown on the ground this frame, at
	// the time telegraphNow on the same clock as their start. The
	// creatures of a sparring run fill them (creatures.go). See
	// "Telegraphs" in docs/ui.md.
	telegraphs   []telegraph.Telegraph
	telegraphNow float64
	// volley is the arrows, bolts and placed circles to draw (spots.go).
	volley volley
	// beasts are the creatures' bodies to draw this frame, and cues their
	// stars and spawn rings.
	beasts []*figure.Figure
	halos  []glow.Halo // the beasts' halos, kept for their room
	cues   []cue
	// garden is what the Elemental's Garden draws in the world this frame
	// (#325), and still says motion is reduced.
	garden gardenMarks
	// The Acorn Slingers' giant acorns, logs and rockets (slinger_tricks.go).
	weak         []glow.Halo // staggered creatures (stagger.go)
	trickThings  []trickThing
	trickBits    []trickBit
	trickFlashes []trickFlash
	hearth       hearthProps
	still        bool

	// hud is the UI kit the HUD is drawn with. It only shows: the pointer
	// and the keys are the game's.
	hud *ui.Kit
	// playing is where the player plays, for the Guide's Statistics page.
	playing where
	// icons are the pictures of the fighting bar's skills.
	icons icons
	// menuLayer is what the game menu is drawn into while it fades in.
	menuLayer menuLayer
	// sparLayer is what a Sparring screen is drawn into while it fades
	// in, and sparArt its pictures. sparRing says the Sparring ring is drawn
	// on the sand: the player is in the training grounds.
	sparLayer menuLayer
	sparArt   sparArt
	sparRing  bool
	// border is how far the land border's label has faded in, 0 to 1.
	border float32
	whole  wholeView // the Map (worldmap.go)
	// mapLayer is what the Map is drawn into while it fades.
	mapLayer menuLayer

	// others are the other players to draw this frame.
	others []*figure.Figure
	// took, if set, is told each chunk that comes from the mesher.
	took func(c [3]int)

	material rl.Material
	shadowed bool  // the material has been told where the character's shadow is kept
	fogColor int32 // shader locations
	fogRange int32
	skyCol   int32
	sunCol   int32
	coded    int32
	dayTint  int32
	// day is the light of the hour this frame (daylight.go, #400), and
	// air the fog of the open air at that hour.
	day     dayView
	air     fog
	placed  int32
	placedN int32
	mist    int32
	chasm   int32
	chasmY  int32
	keepLoc [5]int32 // the shader's keepLit, keepFill, keepIn, keepHall and keepHallY
	hallLoc [3]int32 // the shader's hall, hallBottom and hallLight
	// keepHall is the Keep's great cavern, for its haze.
	keepHall keepHall
	flowTime int32 // the shader's flowTime (flowShader)
	grain    int32 // the shader's grain: 1 while fine detail is drawn
	windLoc  int32 // the shader's wind (alive.go)
	// bog is the Bubbling Bog (bog.go), nil in a land without one.
	bog    *bogView
	bogLoc [5]int32
	// meadow is the Mossy Meadowlands (meadow.go), nil in a land without.
	meadow    *meadowView
	meadowLoc [2]int32 // the shader's meadowHex and meadowCount
	// crags is the Goblin Crags (crags.go), nil in a land without.
	crags    *cragsView
	cragsLoc [2]int32 // the shader's cragsHex and cragsCount
	// amber is the Whispering Amberwood (amberwood.go), nil in a land without.
	amber    *amberView
	amberLoc [3]int32 // the shader's amberHex, amberCount and amberY
	// mountain is Dragon's Mountain Keep (mountain.go), nil in a land without.
	mountain    *mountainView
	mountainLoc [2]int32 // the shader's mountainHex and mountainCount
	tendedLoc   [2]int32 // the shader's tended and turf (tended.go)
	hearths     [][2]float64
	atlas       rl.Texture2D
	tint        carving.Tint // paints the atlas again when -data changes the tints of carved faces
	// painted is the atlas as it is on the card, and customTiles the
	// players' own blocks' tiles painted on it (myblocks.go).
	painted     *image.RGBA
	customTiles map[world.Tile][]byte
	preview     blockPreview   // the painter's turning block (painter.go)
	chunks      []drawn        // in the order they first arrived
	where       map[[3]int]int // chunk coordinates to its place in chunks
	faces       int            // faces on the graphics card, for the overlay
	shown       int            // chunks in view in the last frame drawn
	drawn       int            // faces drawn in the last frame: chunks and ground cover
	inView      []int          // their places in chunks; kept to spare the memory
	runs        []meshRun      // what is drawn of one chunk (plainRuns); kept to spare the memory
	farWater    []int          // chunks in view a far piece stands for that have water (far.go)
	// far is what is seen from far away by its outline (far.go), and
	// farNow the pieces drawn so this frame.
	far    []farPiece
	farNow []*farPiece
	birds  int // the Keep's birds drawn in the last frame (alive.go)
	// farJob is the Keep's far piece being made on a worker (far.go), nil
	// when none is; farLit draws the far pieces' lights; zone is the fog
	// round the Keep, and farZoneLoc and farFogLoc its shader locations.
	farJob     chan keepFarMade
	farLit     rl.Material
	zone       farZone
	farZoneLoc int32
	farFogLoc  int32
	// glowTex is the soft round glow a beacon is drawn with, made the
	// first time one is drawn.
	glowTex rl.Texture2D
	// puffTex is a puff of spray or smoke (puff).
	puffTex rl.Texture2D
	look    look   // how chunks are meshed and the sky is drawn
	props   *props // what grows on the ground in the lit look; may be nil
	plot    *plot  // the preview of a player's hexagon; may be nil
	room    bool   // the player is in their workshop: its room's edges are drawn
	// slice is how many of the room's layers are drawn, 0 for all; picked
	// is the box chosen with the toolbar, outlined while shown is true.
	slice int
	ghost ghost // the copy a place puts down, meshed (ghost.go)
	// placing is the small thing in hand where a click would put it, or nil:
	// the game sets it each frame, and placingAt is it meshed (ghost.go).
	placing    *fittingGhost
	placingAt  fittingGhostMesh
	picked     [2][3]int
	pickedShow bool
	thumbs     thumbs // the blueprints' pictures (thumbs.go)
}

// newScene loads the block atlas. The window must be open.
func newScene() (*scene, error) {
	painted, tint := carving.Atlas()
	image := rl.NewImageFromImage(painted)
	texture := rl.LoadTextureFromImage(image)
	rl.UnloadImage(image)
	if texture.ID == 0 {
		return nil, errors.New("could not load the block texture atlas")
	}
	// Up close, each texture pixel stays a crisp square. Far away, smaller
	// copies of the atlas (mipmaps) are used, which stops distant ground
	// from shimmering.
	rl.GenTextureMipmaps(&texture)
	rl.SetTextureFilter(texture, rl.FilterPoint)
	rl.TextureParameters(texture.ID, rl.TextureMinFilter, rl.TextureFilterNearestMipLinear)

	shader := rl.LoadShaderFromMemory(blockVertexShader, glow.With(figure.WithShadow(blockFragment())))
	if shaderLoadFailed(shader.ID, rl.GetShaderIdDefault()) {
		// A compile failure has ID zero; a link failure falls back to the
		// default shader. UnloadShader also releases the locations raylib
		// allocates for the zero-ID case.
		rl.UnloadShader(shader)
		rl.UnloadTexture(texture)
		return nil, errors.New("could not compile the block shader")
	}

	// The material is finished before it goes into the scene: the library
	// may not be handed a pointer into a Go value that holds Go pointers.
	material := rl.LoadMaterialDefault()
	material.Shader = shader
	rl.SetMaterialTexture(&material, rl.MapDiffuse, texture)
	dir, _, _ := mesh.Sun()
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "sunDir"), dir[:], rl.ShaderUniformVec3)
	glow.Use(shader)
	sky, sun, lamp, face := mesh.LightCode()
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "lampCol"), lamp[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "faceCol"), face[:], rl.ShaderUniformVec3)
	s := &scene{
		material:    material,
		fogColor:    rl.GetShaderLocation(shader, "fogColor"),
		fogRange:    rl.GetShaderLocation(shader, "fogRange"),
		skyCol:      rl.GetShaderLocation(shader, "skyCol"),
		sunCol:      rl.GetShaderLocation(shader, "sunCol"),
		coded:       rl.GetShaderLocation(shader, "coded"),
		dayTint:     rl.GetShaderLocation(shader, "dayTint"),
		air:         airFog,
		placed:      rl.GetShaderLocation(shader, "placed"),
		placedN:     rl.GetShaderLocation(shader, "placedCount"),
		mist:        rl.GetShaderLocation(shader, "mist"),
		chasm:       rl.GetShaderLocation(shader, "chasm"),
		chasmY:      rl.GetShaderLocation(shader, "chasmY"),
		keepLoc:     [5]int32{rl.GetShaderLocation(shader, "keepLit"), rl.GetShaderLocation(shader, "keepFill"), rl.GetShaderLocation(shader, "keepIn"), rl.GetShaderLocation(shader, "keepHall"), rl.GetShaderLocation(shader, "keepHallY")},
		hallLoc:     [3]int32{rl.GetShaderLocation(shader, "hall"), rl.GetShaderLocation(shader, "hallBottom"), rl.GetShaderLocation(shader, "hallLight")},
		flowTime:    rl.GetShaderLocation(shader, "flowTime"),
		grain:       rl.GetShaderLocation(shader, "grain"),
		windLoc:     rl.GetShaderLocation(shader, "wind"),
		lifeT:       rl.GetShaderLocation(shader, "lifeT"),
		farZoneLoc:  rl.GetShaderLocation(shader, "farZone"),
		bogLoc:      [5]int32{rl.GetShaderLocation(shader, "bogHex"), rl.GetShaderLocation(shader, "bogCount"), rl.GetShaderLocation(shader, "bogY"), rl.GetShaderLocation(shader, "bogLamp"), rl.GetShaderLocation(shader, "bogMist")},
		meadowLoc:   [2]int32{rl.GetShaderLocation(shader, "meadowHex"), rl.GetShaderLocation(shader, "meadowCount")},
		cragsLoc:    [2]int32{rl.GetShaderLocation(shader, "cragsHex"), rl.GetShaderLocation(shader, "cragsCount")},
		amberLoc:    [3]int32{rl.GetShaderLocation(shader, "amberHex"), rl.GetShaderLocation(shader, "amberCount"), rl.GetShaderLocation(shader, "amberY")},
		mountainLoc: [2]int32{rl.GetShaderLocation(shader, "mountainHex"), rl.GetShaderLocation(shader, "mountainCount")},
		tendedLoc:   [2]int32{rl.GetShaderLocation(shader, "tended"), rl.GetShaderLocation(shader, "turf")},
		farFogLoc:   rl.GetShaderLocation(shader, "farFog"),
		atlas:       texture,
		tint:        tint,
		painted:     painted,
		customTiles: map[world.Tile][]byte{},
		where:       map[[3]int]int{},
	}
	rl.SetShaderValue(shader, s.skyCol, sky[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, s.sunCol, sun[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, s.dayTint, []float32{1, 1, 1}, rl.ShaderUniformVec3)
	return s, nil
}

func shaderLoadFailed(id, defaultID uint32) bool {
	return id == 0 || id == defaultID
}

// unload frees everything the scene put on the graphics card.
func (s *scene) unload() {
	s.detail.close() // before the block shader, which its material borrows
	for i := range s.chunks {
		s.free(&s.chunks[i])
	}
	s.dropFar()
	s.dropFarGlow()
	// The shadow's picture is not the material's to unload.
	s.material.GetMap(rl.MapEmission).Texture = rl.Texture2D{}
	glow.Forget(s.material.Shader)
	rl.UnloadMaterial(s.material) // also unloads the atlas texture and the shader
	s.frames.Unload()
	s.overlay.Unload()
	s.popOverlay.Unload()
	s.menuLayer.unload()
	s.sparLayer.unload()
	s.armsLayer.Unload()
	s.whole.unload()
	s.mapLayer.unload()
	s.hints.unload()
	s.lootArt.unload()
	s.standMade.unload()
	s.standPicture.unload()
}

// setLand tells the block shader which hexagons are placed, so that it draws
// fog over the land that is not. Call it at the start and when a player
// joins.
func (s *scene) setLand(l worldgen.Land) {
	shader := s.material.Shader
	var middles []float32
	for _, p := range l.Placed() {
		middles = append(middles, float32(p[0]), float32(p[1]))
	}
	rl.SetShaderValueV(shader, s.placed, middles, rl.ShaderUniformVec2, int32(len(middles)/2))
	// The library takes every value as float32s: an integer goes as its bits.
	rl.SetShaderValue(shader, s.placedN, []float32{math.Float32frombits(uint32(len(middles) / 2))}, rl.ShaderUniformInt)
	rl.SetShaderValue(shader, s.mist, []float32{float32(l.Grid().Across() / 2), worldgen.MistDepth, worldgen.MistEdge, worldgen.MistBlend}, rl.ShaderUniformVec4)
	// The Chasm's mist; an outer radius of 0 turns it off.
	x, z, inner, outer, top, floor, _ := l.KeepMist()
	rl.SetShaderValue(shader, s.chasm, []float32{x, z, inner, outer}, rl.ShaderUniformVec4)
	rl.SetShaderValue(shader, s.chasmY, []float32{top, floor}, rl.ShaderUniformVec2)
	s.setBog(l)
	s.setMeadow(l)
	s.setCrags(l)
	s.setAmberwood(l)
	s.setMountain(l)
	s.hearths = l.Hearths()
	s.setFarZone(keepZone(l))
	s.setKeepLight(keepLightOf(l))
	var k keepRock
	k.x, k.z, k.radius, k.top, k.wells, k.ok = l.KeepHidden()
	s.keepRock = k
	var h keepHall
	h.x, h.z, h.reach, h.bottom, h.top, h.ok = l.KeepHall()
	h.chasm, h.wells = float64(outer), k.wells
	s.keepHall = h
	reach := float32(0) // no hall: no light
	if h.ok {
		reach = float32(h.reach)
	}
	rl.SetShaderValue(shader, s.hallLoc[0], []float32{float32(h.x), float32(h.z), reach, float32(h.top)}, rl.ShaderUniformVec4)
	rl.SetShaderValue(shader, s.hallLoc[1], []float32{float32(h.bottom)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(shader, s.hallLoc[2], hallLight[:], rl.ShaderUniformVec3)
}

// keepHall is the Keep's great cavern (worldgen.Land.KeepHall): its
// middle, reach, bottom and top. ok is false with none.
type keepHall struct {
	x, z, reach, bottom, top float64
	chasm                    float64      // the Chasm's outer radius
	wells                    [][4]float64 // the wells' squares
	ok                       bool
}

// keepHallSeen is how far round a well's square, across the level, a chunk
// over the hall may be seen up the well from in the hall: a line of sight
// up a well (12 across, 148 high) leans at most 12 in 148, so it rises
// past the world's top within 20 blocks.
const keepHallSeen = 64

// hides reports whether the chunk with its middle at middle cannot be seen
// from a camera at eye in the great cavern, so is not drawn (#433): over
// the hall's top, where only the wells open, or past the Chasm, where only
// the tunnels look out, onto the Chasm's floor and its far wall.
func (h keepHall) hides(eye, middle [3]float64) bool {
	if !h.in(eye) {
		return false
	}
	const half = world.ChunkSize / 2
	if math.Hypot(math.Max(math.Abs(middle[0]-h.x)-half, 0), math.Max(math.Abs(middle[2]-h.z)-half, 0)) > h.chasm+world.ChunkSize {
		return true
	}
	if middle[1]-half < h.top {
		return false
	}
	for _, w := range h.wells {
		if middle[0]+half > w[0]-keepHallSeen && middle[0]-half < w[2]+keepHallSeen && middle[2]+half > w[1]-keepHallSeen && middle[2]-half < w[3]+keepHallSeen {
			return false
		}
	}
	return true
}

// in reports whether the camera at eye is in the great cavern.
func (h keepHall) in(eye [3]float64) bool {
	return h.ok && eye[1] >= h.bottom && eye[1] < h.top && math.Hypot(eye[0]-h.x, eye[2]-h.z) < h.reach
}

// caveFog is the fog deep in the rock where the camera at eye is: the
// great cavern's haze in it, the caverns' dark elsewhere.
func (s *scene) caveFog(eye [3]float64) fog {
	if s.keepHall.in(eye) {
		return hallFog
	}
	return caveFog
}

// held returns how many chunks have anything to draw.
func (s *scene) held() int {
	n := 0
	for i := range s.chunks {
		if s.chunks[i].faces > 0 {
			n++
		}
	}
	return n
}

// free takes one chunk's meshes off the graphics card.
func (s *scene) free(d *drawn) {
	gpumesh.Free(&d.solid)
	gpumesh.Free(&d.water)
	for i := range d.dressed {
		gpumesh.Free(&d.parted[i])
		gpumesh.Free(&d.coarse[i])
		d.dressed[i], d.near[i] = meshRun{}, meshRun{}
		d.partFaces[i], d.nearFaces[i], d.partedFaces[i], d.coarseFaces[i] = 0, 0, 0, 0
	}
	d.opaque = meshRun{}
	s.faces -= d.faces
	d.faces = 0
}

// receive uploads chunk meshes that the background workers have finished,
// until none are waiting or this frame's time budget is spent (takeMeshes).
// It returns what it took, with the chunks that have nothing to draw.
func (s *scene) receive(meshes <-chan mesh.Result) uploads {
	return takeMeshes(meshes, uploadBudget, time.Now, func(r mesh.Result) {
		c := [3]int{r.CX, r.CY, r.CZ}
		if s.took != nil {
			s.took(c)
		}
		s.put(c, r.Mesh)
	})
}

// remesh builds the given chunks again from the world, at once, and swaps
// them in. It is for the few chunks an edit touches: they are made side by
// side on the workers, with the small things the edit put there, and the
// frame waits for them. Nothing else may be
// reading the world for meshing at the same time. A chunk a placed
// block's pop covers keeps its mesh until the pop ends (buildfx.Pops).
func (s *scene) remesh(w *world.World, chunks [][3]int) {
	// Detail learns of the change before the pops hold any chunk back:
	// the cells at the edit fall to plain at once (docs/detail.md,
	// "Edits").
	began := time.Now()
	landChanged(chunks)
	s.detail.changedIn(chunks, s.slice)
	fresh := s.detail.fresh(chunks)
	if s.pops != nil {
		all := chunks
		chunks = s.pops.Hold(chunks)
		s.detail.hold(heldBack(all, chunks))
	}
	if len(chunks) == 0 && len(fresh) == 0 {
		return
	}
	before := s.again.waited // of the game's own settle, before the edit
	s.settle()
	s.whole.m.Forget(chunks)
	things := s.detail.makeFresh(fresh)
	for m := range mesh.BuildAsyncWith(context.Background(), w, chunks, len(chunks), s.builder()) {
		s.put([3]int{m.CX, m.CY, m.CZ}, m.Mesh)
	}
	s.detail.takeFresh(things)
	if s.props != nil {
		s.props.forget(chunks)
		s.dpieces.forget(chunks)
		s.hpieces.forget(chunks)
		s.quest.pieces.forget(chunks)
	}
	s.life.forget(chunks)
	took := time.Since(began)
	s.note(took)
	s.detail.clicked(before + took)
}

// put uploads a chunk's meshes. A chunk that is already drawn keeps its place
// in the drawing order and has its old meshes freed.
func (s *scene) put(c [3]int, m *mesh.ChunkMesh) {
	s.detail.meshed(c)
	i, known := s.where[c]
	if !known {
		if m.Empty() {
			s.detail.settleChunk(c, m.Split)
			return
		}
		i = len(s.chunks)
		s.where[c] = i
		s.chunks = append(s.chunks, drawn{
			at:     rl.MatrixTranslate(float32(c[0]*world.ChunkSize), float32(c[1]*world.ChunkSize), float32(c[2]*world.ChunkSize)),
			middle: [3]float64{(float64(c[0]) + 0.5) * world.ChunkSize, (float64(c[1]) + 0.5) * world.ChunkSize, (float64(c[2]) + 0.5) * world.ChunkSize},
		})
	}
	d := &s.chunks[i]
	s.free(d)
	var solid mesh.Mesh
	solid, d.opaque, d.dressed, d.near = solidMesh(m)
	d.solid, d.water = upload(&solid), upload(&m.Water)
	d.faces = (m.Opaque.VertexCount() + m.Water.VertexCount()) / 6
	// The eight parts of Dressed, and the cell of each. A mesh made
	// without a Dresser (Split false) has none, so none of its cells is
	// made or drawn: all its faces are in Opaque.
	for k, cell := range detail.CellsOf(c) {
		part, near := &m.Dressed[k], &m.Near[k]
		d.cells[k] = s.detail.source(cell, m.Split && part.VertexCount() > 0, m.Split && near.VertexCount() > 0)
		if !m.Split {
			continue
		}
		d.partFaces[k], d.nearFaces[k] = part.VertexCount()/6, near.VertexCount()/6
		d.faces += d.partFaces[k] + d.nearFaces[k]
	}
	for k := range m.Parted {
		d.parted[k], d.coarse[k] = upload(&m.Parted[k]), upload(&m.Coarse[k])
		d.partedFaces[k], d.coarseFaces[k] = m.Parted[k].VertexCount()/6, m.Coarse[k].VertexCount()/6
		d.faces += d.partedFaces[k] + d.coarseFaces[k]
	}
	s.faces += d.faces
	s.detail.settleChunk(c, m.Split)
}

// cubesReach is how far mixed and chipped blocks are drawn with every small
// cube (detail.CubesReach).
func (s *scene) cubesReach() float64 {
	if s.detail == nil {
		return float64(detail.CubesReach(detail.Off))
	}
	return float64(detail.CubesReach(s.detail.quality))
}

// partedOf gives the mesh to draw of a cell's mixed and chipped blocks from
// eye, and its faces.
func (d *drawn) partedOf(k int, eye [3]float64, reach float64) (*rl.Mesh, int) {
	if d.partedFaces[k] > 0 && d.cell(k).Distance(eye) <= reach {
		return &d.parted[k], d.partedFaces[k]
	}
	return &d.coarse[k], d.coarseFaces[k]
}

// cell gives cell k of the chunk (detail.CellsOf).
func (d *drawn) cell(k int) detail.Cell {
	const n = world.ChunkSize
	return detail.CellsOf([3]int{int(d.middle[0]) / n, int(d.middle[1]) / n, int(d.middle[2]) / n})[k]
}

// heldBack gives the chunks of all that are not in now: those a placed
// block's pop holds back (buildfx.Pops.Hold).
func heldBack(all, now [][3]int) [][3]int {
	if len(all) == len(now) {
		return nil
	}
	meshed := make(map[[3]int]bool, len(now))
	for _, c := range now {
		meshed[c] = true
	}
	var out [][3]int
	for _, c := range all {
		if !meshed[c] {
			out = append(out, c)
		}
	}
	return out
}

// upload sends one mesh to the graphics card. An empty mesh gives the zero Mesh.
func upload(m *mesh.Mesh) rl.Mesh {
	if m.VertexCount() == 0 {
		return rl.Mesh{}
	}
	gpu := rl.Mesh{
		VertexCount:   int32(m.VertexCount()),
		TriangleCount: int32(m.VertexCount() / 3),
		Vertices:      &m.Positions[0],
		Texcoords:     &m.UVs[0],
		Colors:        &m.Colors[0],
	}
	if len(m.Repeats) > 0 {
		gpu.Texcoords2 = &m.Repeats[0]
	}
	cardUpload(&gpu) // the graphics card has the only copy now
	return gpu
}

// cardUpload puts a mesh on the graphics card: gpumesh.Upload. Tests,
// which have no window, put their own in its place.
var cardUpload = gpumesh.Upload

// builder gives how chunks are meshed now: chunkBuilder with the scene's
// look, the layers of the workshop's room that are shown, and detail's
// Dresser. Every place that meshes chunks for the scene uses it.
func (s *scene) builder() mesh.Builder {
	return chunkBuilder(s.look, s.slice, s.detail.dresser(s.look))
}

// drawRoom draws a faint outline of the workshop's room to build, so the
// space reads at a glance (#296). It must be called inside the 3D view.
// The edges on the floor are lifted off it a little, or the floor hides
// them.
func drawRoom() {
	drawEdges([3]float32{workshop.Min, workshop.Floor + 0.03, workshop.Min},
		[3]float32{workshop.Min + workshop.Size, workshop.Floor + workshop.Height, workshop.Min + workshop.Size},
		rl.NewColor(255, 190, 70, 190)) // the gold of the land's border (plot.go), fainter
}

// drawPicked outlines the box chosen with the toolbar, a little outside
// its blocks so their faces do not hide it.
func drawPicked(lo, hi [3]int) {
	const out = 0.02
	drawEdges([3]float32{float32(lo[0]) - out, float32(lo[1]) - out, float32(lo[2]) - out},
		[3]float32{float32(hi[0]) + out, float32(hi[1]) + out, float32(hi[2]) + out},
		rl.NewColor(110, 200, 255, 235))
}

// drawEdges draws the 12 edges of a box from lo to hi.
func drawEdges(lo, hi [3]float32, line rl.Color) {
	corners := [4][2]float32{{lo[0], lo[2]}, {hi[0], lo[2]}, {hi[0], hi[2]}, {lo[0], hi[2]}}
	for i, a := range corners {
		b := corners[(i+1)%4]
		for _, y := range [2]float32{lo[1], hi[1]} {
			rl.DrawLine3D(rl.NewVector3(a[0], y, a[1]), rl.NewVector3(b[0], y, b[1]), line)
		}
		rl.DrawLine3D(rl.NewVector3(a[0], lo[1], a[1]), rl.NewVector3(a[0], hi[1], a[1]), line)
	}
}

// draw clears the frame and renders the scene from the camera. underwater
// says the camera is in water, which changes the fog and tints the view.
// cave is how dark it is where the camera is, from rock over it (0 to 1):
// the fog turns from the sky's to the cavern's.
// who is the character to show, or nil for none. reticule marks the middle
// of the screen, which is where the camera is aimed.
//
// mark, when not nil, is the build preview: what a break and a place at the
// block aimed at will change (preview.go).
func (s *scene) draw(cam *flycam.Camera, underwater bool, cave float32, who *figure.Figure, reticule bool, mark *preview) {
	eyeAt := [3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)}
	dark := s.caveFog(eyeAt)
	f := between(s.air, dark, cave)
	if underwater {
		f = waterFog
	}
	if !s.shadowed {
		figure.UseShadow(&s.material)
		s.shadowed = true
	}
	figure.CastShadow(who)
	// Design's -data may have changed the tints of carved faces.
	s.tint.Keep(&s.atlas, s.overCustom)
	shader := s.material.Shader
	rl.SetShaderValue(shader, s.fogColor, []float32{float32(f.color.R) / 255, float32(f.color.G) / 255, float32(f.color.B) / 255}, rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, s.fogRange, []float32{f.start, f.end, f.most}, rl.ShaderUniformVec3)
	s.setFarFog(underwater, cave)
	_, moved := math.Modf(rl.GetTime() * flowSpeed)
	rl.SetShaderValue(shader, s.flowTime, []float32{float32(moved)}, rl.ShaderUniformFloat)
	s.work.begin()
	s.tendDetail(cam)
	rl.SetShaderValue(shader, s.lifeT, []float32{s.life.flicker()}, rl.ShaderUniformFloat)
	s.bog.light(s, [3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)})
	s.tend(float64(cam.X), float64(cam.Z))
	rl.SetShaderValue(shader, s.windLoc, s.alive.windSway(rl.GetTime()), rl.ShaderUniformVec3)

	rl.ClearBackground(f.color)
	if s.look == lit && !underwater {
		drawSky(between(fog{color: s.day.top}, dark, cave).color, f.color)
	}
	fx, fy, fz := cam.Forward()
	lens := rl.Camera3D{
		Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
		Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	}
	rl.BeginMode3D(lens)
	// Chunks behind or beside the camera, and far ones deep in the rock
	// while the camera is over it, are left out. The rest are noted,
	// so the water pass below draws the same ones.
	eye := [3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)}
	ahead := [3]float64{float64(fx), float64(fy), float64(fz)}
	aspect := float64(rl.GetScreenWidth()) / float64(max(1, rl.GetScreenHeight()))
	if s.look == lit && !underwater && cave < 0.5 {
		s.drawSkyLights(lens)
	}
	s.inView = s.inView[:0]
	s.drawn = 0
	s.farNow = s.farNow[:0]
	for i := range s.far {
		if p := &s.far[i]; p.far(eye) {
			s.farNow = append(s.farNow, p)
		}
	}
	s.setCoded(s.look == lit)
	s.farWater = s.farWater[:0]
	reach := s.cubesReach()
	plainCalls := 0 // the calls over one a chunk that plain parts between detail cost, for F3 and the bench
	pass := startSolid(&s.material)
	for i := range s.chunks {
		d := &s.chunks[i]
		if d.faces == 0 || s.keepRock.deepHides(eye, d.middle) || s.keepRock.hides(eye, d.middle) || s.keepHall.hides(eye, d.middle) || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, d.middle, chunkRadius) {
			continue
		}
		if s.farCovers(d.middle) {
			// Its outline stands for its blocks, but not for its water:
			// the Keep's waterfalls are drawn far away too.
			if d.water.VertexCount > 0 {
				s.farWater = append(s.farWater, i)
			}
			continue
		}
		s.inView = append(s.inView, i)
		// Its mixed and chipped blocks, a cell at a time: every cube near
		// by, half fineness further off.
		for k := range d.parted {
			if d.partedFaces[k]+d.coarseFaces[k] == 0 {
				continue
			}
			m, faces := d.partedOf(k, eye, reach)
			s.drawn += faces - d.partedFaces[k] - d.coarseFaces[k]
			if faces > 0 {
				pass.whole(m, d.at)
			}
		}
		// Each cell that has dressed blocks: its detail, when it holds
		// any, or else its part of Dressed, today's drawing.
		runs, hidden := d.plainRuns(s.runs, s.detail)
		if len(runs) > 0 {
			pass.draw(&d.solid, d.at, runs...)
			plainCalls += len(runs) - 1
		}
		s.runs = runs
		s.drawn += d.faces - hidden
	}
	pass.end()
	s.detail.draw(s, float32(moved))
	s.drawn += s.detail.drew(plainCalls)
	s.shown = len(s.inView)
	// The far pieces' outlines are lit by the hour as the lit chunks are,
	// in either look: their colours are light codes (mesh.Outline.Lit).
	s.setCoded(true)
	s.drawFar(eye, ahead, aspect)
	// From here on, what the block material draws has its light in its
	// colours, until the water of the chunks.
	s.setCoded(false)
	if s.prepareProps(cam.X, cam.Z) {
		s.drawn += s.props.draw(cam.X, cam.Z, func(middle [3]float64, radius float64) bool {
			return view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, middle, radius)
		})
	}
	s.wild.draw(eye, ahead, aspect)
	s.life.draw(s, lens, eye, ahead, aspect, f)
	if !underwater {
		s.birds = s.alive.drawBirds(eye, ahead, aspect, s.day.tint, rl.GetTime())
	}
	shimmer := s.drawRegrow()
	s.drawPops()
	if who != nil {
		who.Draw()
	}
	parts.run("others", func() {
		for _, o := range s.others {
			o.Draw()
		}
	})
	parts.run("stands", func() { // #604
		s.drawStands(eye, ahead, aspect)
	})
	s.drawCharms(s.charms) // #466
	s.drawEchoes(s.echoes) // #486
	parts.run("beasts", func() {
		for _, b := range s.beasts {
			b.Draw()
		}
	})
	if len(s.things) > 0 {
		drawThings(s.things)
		rl.DrawRenderBatchActive() // before the water, as below
	}
	if len(s.dprops) > 0 {
		s.drawDungeonProps(lens, s.dprops)
		rl.DrawRenderBatchActive()
	}
	if len(s.keepChests) > 0 {
		drawKeepChests(s.keepChests, s.keepChestT)
		rl.DrawRenderBatchActive()
	}
	if s.rack.on {
		s.drawRackStand(s.rack)
		rl.DrawRenderBatchActive()
	}
	if len(s.waystones.stones) > 0 {
		s.drawWaystones(s.waystones)
		rl.DrawRenderBatchActive()
	}
	if len(s.heroic.banners)+len(s.heroic.plaques) > 0 {
		s.drawHeroic(s.heroic)
		rl.DrawRenderBatchActive()
	}
	if len(s.loot) > 0 {
		parts.run("loot", func() { s.drawLootPieces(lens) })
		rl.DrawRenderBatchActive()
	}
	s.drawDragon(s.quest.world, eye, ahead, aspect, f) // #473
	s.drawQuestWorld(lens, s.quest.world)              // #464
	s.cast.draw(s, lens, eye, ahead, aspect, f)
	if mark != nil && mark.copy != nil {
		s.drawGhost(mark.copy)
	}
	if s.placing != nil {
		s.drawFittingGhost(*s.placing)
	}
	if mark != nil {
		mark.draw()
	}
	parts.run("halos", func() { s.drawHalos(lens) }) // #557
	// The design's order (spec vfx_destruction_v1.md, section 4): the
	// mend shimmer, the marks on the ground, the flash and the gold shape of the
	// player's blow, then what the hits throw up, which writes no depth,
	// then the creatures' telegraphs over all of it, so a telegraph always
	// shows whole.
	if shimmer != nil {
		carving.DrawShimmer(shimmer)
	}
	if s.thrown != nil {
		parts.run("marks", func() { s.thrown.DrawDecals(&s.frames) })
	}
	s.drawWaystoneLights(s.waystones) // under every danger mark
	s.drawHeroicLights(s.heroic)
	if s.sparRing {
		drawRing()
	}
	if s.thrown != nil {
		parts.run("flashes", s.thrown.DrawFlashes)
	}
	if s.ground != nil {
		s.ground.Draw()
	}
	parts.run("spots", func() { drawVolley(s.volley) })
	s.drawGiantLight(lens) // the key and the light of the Old Keeper (#485)
	if s.thrown != nil {
		parts.run("thrown", func() { s.thrown.DrawThrown(lens, &s.frames) })
		parts.run("abilities", func() { s.thrown.DrawAbilities(lens, &s.frames) }) // the ability effects from data (#353)
	}
	parts.run("trails", func() {
		for _, t := range s.trails {
			t.Draw()
		}
	})
	// The light of loot is under every danger mark. With none it waits until
	// the water is drawn, which else hides a beam that stands before it.
	lootWaits := len(s.telegraphs) == 0
	if len(s.loot) > 0 && !lootWaits {
		parts.run("loot", func() { s.drawLootLights(lens) })
	}
	if len(s.bubbles) > 0 && !lootWaits {
		drawBubbles(s.bubbles) // as the light of loot: under every danger mark
	}
	parts.run("telegraphs", func() { telegraph.Draw(s.telegraphs, s.telegraphNow) })
	drawTricks(s.trickThings, s.trickBits, s.trickFlashes)
	drawGarden(s.garden, s.still)     // #325: seeds, the weak spot, the mending, the hearth
	s.hpieces.draw(s.hearth.pieces()) // #337: the Hearth's signpost and anvil
	// A creature's embers show over its telegraph.
	if s.thrown != nil {
		s.thrown.DrawCreatureEffects(lens)
	}
	// The creatures' cues are see-through, and over everything solid.
	for _, c := range s.cues {
		figure.DrawSpawnRing(c.feet, c.ring)
		figure.DrawStars(c.over, c.stars, c.turn, lens.Position)
	}
	if len(s.cues) > 0 {
		rl.DrawRenderBatchActive() // before the water, as below
	}
	if s.plot != nil && s.plot.shown {
		s.plot.draw()
		rl.DrawRenderBatchActive() // before the water, as for the frame above
	}
	if s.room {
		drawRoom()
		if s.pickedShow {
			drawPicked(s.picked[0], s.picked[1])
		}
		rl.DrawRenderBatchActive()
	}
	if who != nil || mark != nil {
		// Send these to the graphics card now, before the water, so that
		// water in front of them is blended over them.
		rl.DrawRenderBatchActive()
	}
	// Water is see-through, so it is drawn after everything solid.
	s.setCoded(s.look == lit)
	pass = startMeshes(&s.material)
	for _, i := range s.inView {
		if d := &s.chunks[i]; d.water.VertexCount > 0 {
			pass.whole(&d.water, d.at)
		}
	}
	for _, i := range s.farWater {
		d := &s.chunks[i]
		pass.whole(&d.water, d.at)
	}
	pass.end()
	if len(s.loot) > 0 && lootWaits {
		parts.run("loot", func() { s.drawLootLights(lens) })
	}
	if len(s.bubbles) > 0 && lootWaits {
		drawBubbles(s.bubbles)
	}
	if !underwater {
		s.bog.draw(s, lens, eye)
		s.meadow.draw(s, lens, eye)
		s.crags.draw(s, lens, eye)
		s.amber.draw(s, lens, eye)
		s.mountain.draw(s, lens, eye)
		s.alive.drawSpray(lens, s.puff(), s.day.tint, rl.GetTime())
		s.alive.drawDraughts(lens, s.glow(), eye, s.day.tint, rl.GetTime()) // #444
		s.alive.drawShafts(eye, s.day.sun, 1-float64(s.day.look.Stars))
		s.drawFarLights(eye, ahead, aspect)
		s.drawBeacons(lens)
	}
	rl.EndMode3D()
	if s.arms != nil {
		// The arms are drawn with their own depth and laid over the world,
		// so a wall close by never cuts them.
		w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
		s.armsLayer.Begin(w, h)
		rl.ClearBackground(rl.Blank)
		rl.BeginMode3D(lens)
		s.arms.Draw()
		if s.armsTrail != nil {
			s.armsTrail.Draw()
		}
		rl.EndMode3D()
		s.armsLayer.End()
		s.armsLayer.Lay(rl.NewRectangle(0, 0, float32(w), float32(h)))
	}
	if underwater {
		rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), rl.NewColor(20, 70, 130, 70))
	}
	if reticule {
		drawReticule(int32(rl.GetScreenWidth())/2, int32(rl.GetScreenHeight())/2)
	}
}

// prepareProps maintains the GPU patch cache for every look, and reports
// whether the patches should be drawn in this one.
func (s *scene) prepareProps(x, z float32) bool {
	if s.props == nil {
		return false
	}
	s.props.trim(x, z)
	return s.look == lit
}

// look is how the world is lit.
type look int

const (
	lit   look = iota // sun, shadows and ground cover: the game's look
	plain             // every face lit the same and no ground cover: for comparing, and for slow machines
	looks             // how many there are; keep last
)

func (l look) String() string { return [looks]string{"lit", "plain"}[l] }

// drawSky fills the frame with a sky that is the hour's colour overhead
// (deeper blue by day) and fades to the fog's colour at the horizon, so far
// hills still melt into it.
func drawSky(top, horizon rl.Color) {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.DrawRectangleGradientV(0, 0, w, h*6/10, top, horizon)
}

// drawReticule draws a small cross with a gap in the middle: light with a
// dark edge, so it shows against both sky and shade.
func drawReticule(cx, cy int32) {
	const gap, arm, thick = 4, 7, 2
	dark, light := rl.NewColor(0, 0, 0, 150), rl.NewColor(255, 255, 255, 230)
	bar := func(x, y, w, h int32) {
		rl.DrawRectangle(x-1, y-1, w+2, h+2, dark)
		rl.DrawRectangle(x, y, w, h, light)
	}
	bar(cx-gap-arm, cy-thick/2, arm, thick) // left
	bar(cx+gap, cy-thick/2, arm, thick)     // right
	bar(cx-thick/2, cy-gap-arm, thick, arm) // top
	bar(cx-thick/2, cy+gap, thick, arm)     // bottom
}
