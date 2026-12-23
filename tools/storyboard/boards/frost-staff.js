// The Frost Staff: the Librarian's own reading staff. A book that is always open, a flake that never melts, and a date stamp on the foot.
import { sculpt, COL, THREE, rng } from '../kit.js';
const C = { ice: '#ffffff', mint: '#cdeee0', deep: '#93cdb8', wood: '#4d3b30', cover: '#2f5a4e', page: '#f6ecd2', ink: '#5b5348', brass: '#C49E48', rubber: '#2b2523' };
const inHex = (x, y, r) => Math.abs(x) <= r * .866 && Math.abs(x) * .5 + Math.abs(y) * .866 <= r * .866;
// The look at level 1, 5 and 10: a pocket book, a reading book, then a great book with small flakes beside the big one.
const staff = (name, L) => sculpt(name, { size: 1 / 32, build(g) {
  const wing = [13, 16, 20][L], R = [12, 14, 17][L], y0 = 30, deep = [5, 6, 7][L];
  g.box(-2, -40, -2, 2, y0, 2, C.wood); for (const y of [-30, -8, 8, 22]) g.box(-3, y, -3, 3, y + 2, 3, C.brass);
  g.box(-3, -44, -3, 4, -40, 4, C.wood); g.box(-6, -47, -5, 7, -44, 6, C.brass); g.box(-6, -49, -5, 7, -47, 6, C.rubber); // the date stamp
  for (const s of [1, -1]) for (let x = 0; x <= wing; x++) { const y = y0 + 1 + Math.round(5 * Math.sin(x / wing * 2.6)) + (L ? Math.round(x / 6) : 0), t = 5 - Math.round(x / wing * 2) + L; for (let z = -deep; z <= deep; z++) { g.box(s * x, y - 2, z, s * x + 1, y, z + 1, C.cover); if (Math.abs(z) < deep && x < wing) g.box(s * x, y, z, s * x + 1, y + t, z + 1, (_, yy) => yy % 2 ? C.page : '#d9cba9'); } }
  const cy = y0 + 11 + L + R;
  g.box(-1, y0 + 4, -1, 2, cy - R + 3, 2, C.brass);
  for (let x = -R; x <= R; x++) for (let y = -R; y <= R; y++) { if (!inHex(x, y, R)) continue; const rim = !inHex(x, y, R - 2.2), a = Math.atan2(y, x), d = Math.hypot(x, y), arm = [30, 90, 150].some(q => Math.abs(Math.sin(a - q * Math.PI / 180)) * d < 1.1), barb = [30, 90, 150, 210, 270, 330].some(q => { const u = x * Math.cos(q * Math.PI / 180) + y * Math.sin(q * Math.PI / 180), v = Math.abs(-x * Math.sin(q * Math.PI / 180) + y * Math.cos(q * Math.PI / 180)); return Math.abs(u - v - R * .42) < .8 && v < R * .32 && u > 0; });
    g.box(x, cy + y, -1, x + 1, cy + y + 1, 2, rim ? C.ice : C.mint, rim); if (arm || barb) { g.set(x, cy + y, 2, C.ice, true); g.set(x, cy + y, -2, C.ice, true); } else if (!rim) { g.set(x, cy + y, 1, C.deep); g.set(x, cy + y, -1, C.deep); } }
  if (L) for (let i = 0; i < 16; i++) g.box(wing - 4 + (i > 8), y0 + 2 - i, deep, wing - 1 + (i > 8), y0 + 3 - i, deep + 1, C.deep); // the ribbon
  if (L === 2) for (const s of [1, -1]) { for (let x = -7; x <= 7; x++) for (let y = -7; y <= 7; y++) if (inHex(x, y, 7)) g.box(s * 23 + x, cy - 5 + y, -1, s * 23 + x + 1, cy - 4 + y, 1, inHex(x, y, 5) ? C.mint : C.ice, true); g.box(-3, cy + R, -1, 4, cy + R + 4, 2, C.brass); g.box(-1, cy + R + 4, -1, 2, cy + R + 8, 2, C.ice, true); }
} });
staff('Frost staff', 0); staff('Frost staff 5', 1); staff('Frost staff 10', 2);
const V = (...p) => new THREE.Vector3(...p), D = Math.PI / 180;

/* Ice, made of cubes: six-sided plates, sheets, spikes, blocks; and the pages that fall when it lets go. */
const lam = c => new THREE.MeshLambertMaterial({ color: c }), icy = c => new THREE.MeshLambertMaterial({ color: c, emissive: c, emissiveIntensity: .38 }), box = new THREE.BoxGeometry(1, 1, 1);
const part = (g, p, s, m) => { const q = new THREE.Mesh(box, m); q.position.set(...p); q.scale.set(...s); q.castShadow = true; g.add(q); return q; };
function page(k, p, rot = [0, 0, 0], s = .42) {
  const g = new THREE.Group(); part(g, [0, 0, 0], [s * .75, .03, s], lam('#fff8e6'));
  for (const y of [.018, -.018]) for (let i = 0; i < 4; i++) part(g, [(-.24 + i * .15) * s, y, i === 3 ? -.1 * s : 0], [.06 * s, .01, s * (i === 3 ? .5 : .74)], lam(C.ink));
  g.position.set(...p); g.rotation.set(...rot); k.scene.add(g);
}
const pages = (k, at, r, n, { h = 2.6, seed = 1, floor = false, s = .42 } = {}) => { const q = rng(seed); for (let i = 0; i < n; i++) { const a = (i + q() * .7) / n * 6.283, d = r * (.45 + .55 * q()); page(k, [at[0] + d * Math.cos(a), floor ? .1 : at[1] + h * q(), at[2] + d * Math.sin(a)], floor ? [0, q() * 6, 0] : [q() * 1.6 - .8, q() * 6, q() * 1.6 - .8], s); } };
// Which six-sided cell x, z is in, and whether it is inside the cell or on a seam.
const hexAt = (x, z, R = .8) => {
  const q = (x * 2 / 3) / R, r = (-x / 3 + Math.sqrt(3) / 3 * z) / R; let a = Math.round(q), b = Math.round(r); const c = Math.round(-q - r), da = Math.abs(a - q), db = Math.abs(b - r), dc = Math.abs(c + q + r);
  if (da > db && da > dc) a = -b - c; else if (db > dc) b = -a - c;
  return { id: a * 31 + b * 17, inside: inHex(z - R * Math.sqrt(3) * (b + a / 2), x - R * 1.5 * a, R * .9) };
};
function sheet(k, x0, x1, z0, z1, inside, { h = .1, tile = .125, y = 0, seed = 2 } = {}) {
  const L = [], q = rng(seed), e = 1.6 * tile;
  for (let x = x0 + tile / 2; x < x1; x += tile) for (let z = z0 + tile / 2; z < z1; z += tile) {
    if (!inside(x, z)) continue; const rim = !inside(x + e, z) || !inside(x - e, z) || !inside(x, z + e) || !inside(x, z - e), c = hexAt(x, z), H = rim ? h * (1.2 + q() * 1.4) : c.inside ? h : h * .7;
    L.push({ p: [x, y + H / 2, z], s: [tile, H, tile], c: rim ? C.ice : c.inside ? ['#f4fffa', '#e6f7ef', '#d8f0e5'][Math.abs(c.id) % 3] : '#a3d3c0', glow: rim });
  } k.cubes(L);
}
const disc = (k, x0, z0, r, o) => sheet(k, x0 - r, x0 + r, z0 - r, z0 + r, (x, z) => { const a = Math.atan2(z - z0, x - x0); return Math.hypot(x - x0, z - z0) < r * (.95 + .05 * Math.sin(a * 9) * Math.sin(a * 4)); }, o);
const lane = (k, L, w = 3, o = {}) => { const q = rng(5), e = [...Array(90)].map(() => q() * .3); sheet(k, .5, .5 + L, -w / 2, w / 2, (x, z) => Math.abs(z) < w / 2 - (e[Math.floor(x * 4)] || 0) && x < .5 + L - (e[40 + Math.floor((z + 2) * 4)] || 0), o); };
const wedge = (k, r, arc, o) => sheet(k, .7, r, -r, r, (x, z) => Math.hypot(x, z) < r - .1 && Math.abs(Math.atan2(z, x)) < arc / 2 * D, o);
// What is left of a sheet as it melts: some of its plates.
const melt = (k, x0, x1, z0, z1, inside, keep = 2) => sheet(k, x0, x1, z0, z1, (x, z) => { const a = hexAt(x, z); return a.inside && Math.abs(a.id * 7) % 5 < keep && inside(x, z); }, { h: .07 });
// A standing plate that faces along yaw. mark: the date stamp's cross. pips: gold lights above it that count down.
function plate(k, c, r, { yaw = 0, cube = .1, mark = false, pips = 0, tilt = 0, thick = 1, op } = {}) {
  const g = new THREE.Group(), n = Math.ceil(r / cube), L = { rim: [], fill: [], ink: [] };
  for (let x = -n; x <= n; x++) for (let y = -n; y <= n; y++) { if (!inHex(x, y, n)) continue;
    const rim = !inHex(x, y, n - 1.8), d = Math.hypot(x, y), a = Math.atan2(y, x), arm = [30, 90, 150].some(q => Math.abs(Math.sin(a - q * D)) * d < .8) && d < n * .8, X = Math.abs(Math.abs(x) - Math.abs(y)) < 1.1 && Math.abs(x) < n * .45;
    L[mark && X ? 'ink' : rim || (arm && !mark) ? 'rim' : 'fill'].push([x, y]); }
  for (const [n2, col, z] of [['rim', '#ffffff', 1.5], ['fill', C.mint, 1], ['ink', C.cover, 1.7]]) { if (!L[n2].length) continue;
    const m = n2 === 'rim' ? new THREE.MeshBasicMaterial({ color: col }) : n2 === 'fill' ? icy(col) : lam(col); if (op && n2 === 'fill') { m.transparent = true; m.opacity = op; m.depthWrite = false; }
    const im = new THREE.InstancedMesh(box, m, L[n2].length), d = new THREE.Object3D(); L[n2].forEach(([x, y], i) => { d.position.set(0, y * cube, x * cube); d.scale.set(cube * z * thick, cube, cube); d.updateMatrix(); im.setMatrixAt(i, d.matrix); }); im.castShadow = !op; g.add(im); }
  for (let i = 0; i < pips; i++) part(g, [0, r + .3, (i - (pips - 1) / 2) * .42], [.26, .26, .26], new THREE.MeshBasicMaterial({ color: COL.gold }));
  g.position.set(...c); g.rotation.set(0, -yaw * D, tilt * D); k.scene.add(g);
}
// A spike of ice that leans out from its foot.
function spike(k, x, z, h, { lean = 20, yaw = 0, w = .3, y = 0 } = {}) {
  const g = new THREE.Group(); let b = 0;
  for (const [q, t, c] of [[1, .34, '#dff4ea'], [.74, .3, '#eefaf5'], [.46, .22, '#ffffff'], [.22, .14, '#ffffff']]) { part(g, [0, (b + t / 2) * h, 0], [w * q, t * h, w * q], q < .5 ? new THREE.MeshBasicMaterial({ color: c }) : icy(c)); b += t; }
  g.position.set(x, y, z); g.rotation.set(0, -yaw * D, -lean * D); k.scene.add(g);
}
const spikes = (k, x, z, r, n, h, o = {}) => { const q = rng(o.seed || 4); for (let i = 0; i < n; i++) { const a = (i + q() * .5) / n * 360; spike(k, x + r * Math.cos(a * D), z + r * Math.sin(a * D), h * (.6 + .7 * q()), { lean: 18 + 22 * q(), yaw: a, w: .26 + .16 * q(), ...o }); } };
const bits = (k, at, r, n, { up = 1.5, seed = 3, s = .16 } = {}) => { const q = rng(seed); k.cubes([...Array(n)].map(() => { const a = q() * 6.283, d = r * Math.sqrt(q()); return { p: [at[0] + d * Math.cos(a), at[1] + up * q() + .06, at[2] + d * Math.sin(a)], s: s * (.45 + q()), c: [C.ice, '#e3f6ee', C.mint][Math.floor(q() * 3)], glow: q() < .75, rot: [q() * 3, q() * 3, q() * 3] }; })); };
const snow = (k, at, r, n, h, seed = 1) => k.motes({ at, r, n, h, size: .1, c: ['#ffffff', '#e8f7f0'], kind: 'cube', seed });
// An enemy in a block of ice: see-through, with white edges.
function frozen(k, c, { pad = .14, op = .5, upto = 1 } = {}) {
  const s = c.box.getSize(V()), m = c.box.getCenter(V()), w = [Math.min(s.x, 3.4) / 2 + pad, s.y * upto + pad, Math.min(s.z, 2.3) / 2 + pad], g = [m.x, c.box.min.y, m.z], L = [];
  k.block([g[0], g[1] + w[1] / 2, g[2]], [w[0] * 2, w[1], w[2] * 2], '#d9f5e9', { opacity: op });
  for (const a of [-1, 1]) for (const b of [-1, 1]) L.push({ p: [g[0] + a * w[0], g[1] + w[1] / 2, g[2] + b * w[2]], s: [.09, w[1], .09], c: '#fff', glow: true }, { p: [g[0], g[1] + (a + 1) / 2 * w[1], g[2] + b * w[2]], s: [w[0] * 2, .09, .09], c: '#fff', glow: true }, { p: [g[0] + a * w[0], g[1] + (b + 1) / 2 * w[1], g[2]], s: [.09, .09, w[2] * 2], c: '#fff', glow: true });
  k.cubes(L);
}
const cap = (k, c, s = .5) => k.cubes([{ p: [c.top.x, c.top.y - .02, c.top.z], s: [s, .16, s], c: '#fff' }, { p: [c.top.x, c.top.y + .1, c.top.z], s: [s * .6, .14, s * .6], c: '#fff' }]);
const seed = (k, p, trail = [1, .1, 0]) => { k.cubes([{ p, s: .34, c: COL.ember, rot: [.4, .5, .2] }, { p, s: .24, c: '#ffd9a0', glow: true, rot: [1, .2, .9] }]); if (trail) k.ribbon([[p[0] + trail[0] * 1.5, p[1] + trail[1] * 1.5, p[2] + trail[2] * 1.5], [p[0] + trail[0] * .7, p[1] + trail[1] * .9, p[2]], p], .28, COL.ember, .7); };
const finger = (k, a) => { const p = a.bone('grip_l'); k.cubes([{ p: [p.x + .02, p.y + .2, p.z], s: [.1, .34, .1], c: k.silhouette ? '#0c0a09' : '#c98f66', glow: !!k.silhouette }]); };

const S = { main: 'Frost staff' };
/* One hit pose for each skill, shared by the skill boards and the silhouettes. */
const POSE = {
  shard: { reachR: [.85, 2.05, .35], aim: [1, .1, 0], gripL: -.62, pose: { Lean: 16, ChestLean: 6, HipL: 48, KneeL: 46, HipR: -36, KneeR: 10, AnkleR: -14 } },
  path: { reachR: [.95, 1.12, .3], aim: [1, -.42, 0], gripL: -.6, pose: { Lean: 40, ChestLean: 18, HipL: 78, KneeL: 88, HipR: -30, KneeR: 48, NeckNod: -34 } },
  snap: { reachR: [.85, 1.56, .2], aim: [.02, 1, 0], gripL: .5, pose: { Lean: 30, ChestLean: 20, HipL: 82, KneeL: 104, HipR: 50, KneeR: 112, HipOutL: 22, HipOutR: 22, NeckNod: -12 } },
  shush: { reachR: [-.45, 1.75, .75], aim: [-.85, .55, .1], reachL: [.66, 2.42, -.12], pose: { Lean: 16, ChestLean: 8, HipL: 34, KneeL: 26, AnkleL: -8, HipR: -16, KneeR: 8, AnkleR: -24, NeckNod: 4 } },
  globe: { reachR: [.3, 3.05, .4], aim: [.12, 1, .05], reachL: [.75, 2.75, -.55], pose: { Lean: -12, ChestLean: -12, HipL: 20, KneeL: 6, HipR: -14, KneeR: 6, AnkleL: -10, NeckNod: 8, HipOutL: 12, HipOutR: 12 } },
  stamp: { reachR: [.95, 1.42, .25], aim: [-.38, .92, 0], gripL: .55, pose: { Lean: 36, ChestLean: 16, HipL: 50, KneeL: 42, HipR: -46, KneeR: 58, NeckNod: -16 } },
};
const me = (k, p, o = {}) => k.keeper({ ...S, ...POSE[p], ...o, pose: { ...POSE[p].pose, ...(o.pose || {}) } });
const idle = { reachR: [.32, 1.6, .85], aim: [-.5, 1, .1], reachL: [.1, 1.35, -.55], pose: { HipL: 8, KneeL: 6, HipR: -6, KneeR: 4 } };
// At rest, with the staff on the shoulder and the flake turned to the camera.
const rest = (k, o = {}) => k.keeper({ ...S, ...idle, ...o, pose: { ...idle.pose, BladeEdgeR: 75, ...(o.pose || {}) } });
const PAL = [['ice white', '#E8F4F2'], ['pale mint', C.mint], ['page', C.page], ['book green', C.cover]], CAM = { yaw: 72, pitch: 13, dist: 7.8, look: [2, 1.55, 0] };
const sil = (name, p, more) => ({ cap: name, silhouette: true, sky: '#e9efe9', cam: { yaw: 82, pitch: 5, dist: 8.4, look: [.4, p === 'globe' ? 2.4 : 2, 0] }, draw(k) { k.ground('snow', { cover: false }); const a = me(k, p, { at: [{ shard: -.9, path: -.8, shush: .7 }[p] || 0, 0] }); if (more) more(k, a); } });

const sheetBoard = {
  id: 'frost-staff', title: 'Frost Staff', sub: 'The Librarian keeps the library freezing, so nobody dozes off on the books. The staff is a reading stand: an open book, a flake that never melts, and a date stamp on its foot.', palette: PAL, cam: CAM,
  rows: [{ title: 'The weapon', line: 'A book, a flake and a stamp.', facts: ['Ice Shard', 'Shot 14 blocks, 1 wide', 'Harm 11'], panels: [
    { cap: 'Six arms on the flake, two pages under it, one stamp below.', cam: { yaw: 90, pitch: 6, dist: 4.4, look: [.1, 1.5, 0] }, draw(k) { k.ground('plank'); k.item('Frost staff', { at: [-.05, 1.42, 0], rot: [0, 0, -58] }); } },
    { cap: 'The foot is a date stamp. It is for books that come back late.', cam: { yaw: 62, pitch: 20, dist: 3.5, look: [.15, .62, 0] }, draw(k) { k.ground('plank'); k.item('Frost staff', { at: [.35, 1.7, 0], rot: [0, 0, -42] }); page(k, [.75, .04, .1], [0, .5, 0], 1.3); plate(k, [.75, .1, .15], .42, { mark: true, cube: .05, tilt: 90 }); } },
    { cap: 'At rest: stood like a reading lamp, ready to say “shh”.', cam: { yaw: 40, pitch: 6, dist: 7, look: [.2, 1.9, 0] }, draw(k) { k.ground('plank'); rest(k, { reachR: [.42, 1.56, .8], aim: [.02, 1, 0], pose: { BladeEdgeR: -50 } }); page(k, [1.1, 1.2, .9], [.5, .4, .3]); page(k, [-1, .05, .8], [0, 1, 0]); } },
    { cap: 'Ice Shard: a straight poke, and one solid spike of ice.', cam: { dist: 7.8, look: [2.5, 1.6, 0] }, draw(k) { k.ground('grass'); const t = me(k, 'shard').main.tip, e = [t.x + 1.7, t.y - .05, t.z]; k.ribbon([[t.x - .2, t.y, t.z], [t.x + .8, t.y, t.z], e], .5, '#ffffff', .85); spike(k, e[0] - .2, e[2], .95, { y: e[1], lean: 90, w: .36 }); k.creature('Sproutling', { at: [5, .1], tip: 14 }); bits(k, [4.4, 1, .2], .6, 14); } },
  ] },
  { title: 'It grows with you', line: 'More pages and more arms of ice, on the same staff.', facts: ['Frost Path at levels 1, 5 and 10'], cam: { yaw: 66, pitch: 16, dist: 9.8, look: [1.7, 1.75, 0] },
    panels: [['Level 1: a pocket book and one flake. A clean sheet of ice.', 'Frost staff'], ['Level 5: a longer book with a ribbon. The path grows bright edges.', 'Frost staff 5'], ['Level 10: a great book and three flakes. Plates stand up along the path.', 'Frost staff 10']].map(([cap2, main], L) => ({ cap: cap2, draw(k) {
      k.ground('grass'); lane(k, 10); const a = me(k, 'path', { main }); k.item(main, { at: [-1.7, 1.54, .5], rot: [0, 16, 0] });
      if (L) for (let i = 0; i < 8; i++) for (const s of [1, -1]) spike(k, 1.6 + i * 1.15, s * 1.45, (.35 + .4 * L) * (s > 0 ? .7 : 1.1), { yaw: s * 90, lean: s > 0 ? 4 : 22, w: .22 + .08 * L });
      if (L === 2) { for (let i = 0; i < 3; i++) plate(k, [3.2 + i * 2.3, 1.5, -1.9], .95, { yaw: 90, op: .75 }); pages(k, [4, .6, 0], 2.6, 7, { h: 2 }); }
      bits(k, [a.main.tip.x + .5, 0, 0], .8, 16 + 10 * L, { up: .9 }); } })) },
  { title: 'Tell them apart', line: 'Six hits, six shapes.', cols: 6, height: 300, panels: [sil('Ice Shard', 'shard'), sil('Frost Path', 'path'), sil('Cold Snap', 'snap'), sil('Shush!', 'shush', finger), sil('Snow Globe', 'globe'), sil('Overdue', 'stamp')] }],
};

const slide = { base: 'none', reachR: [-.35, 1.9, .85], reachL: [.7, 2, -.8], pose: { Lean: -10, HipL: 46, KneeL: 8, HipR: 4, KneeR: 38, AnkleR: 6 } };
const wide = (x, z) => Math.hypot(x, z) < 6.8 && Math.abs(Math.atan2(z, x)) < 34 * D;
const first = {
  id: 'frost-staff-skills-1', title: 'Frost Staff: the first three', sub: 'Ice is a thing you can stand on, slip on and get stuck in. It comes as solid six-sided plates, never as a blue glow.', palette: PAL, cam: CAM,
  rows: [{ title: 'Frost Path', line: '“Paint an icy road! Friends slide, enemies slip.”', facts: ['Signature', 'Strip 10 × 3, 4 s', 'Harm 28', 'Wait 7 s'], panels: [
    { beat: 'Gather', ms: '0–250 ms', cap: 'A big wind-up, like a broom about to sweep.', cam: { dist: 8.4, look: [2, 1.6, 0] }, draw(k) { k.ground('grass'); k.strip({ at: [.5, 0, 0], length: 10, width: 3 }); k.keeper({ ...S, reachR: [-.6, 1.75, .55], aim: [-.88, .42, .1], reachL: [.75, 2, -.55], pose: { Lean: -8, Twist: 24, HipL: 34, KneeL: 14, HipR: -10, KneeR: 34, NeckTwist: -14 } }); k.creature('Brambleback', { at: [4.6, .2] }); k.arrow([-1.4, .8, 1.1], [.6, .35, 1.3], { bend: -.5 }); } },
    { beat: 'Release', ms: '250–400 ms', cap: 'The flake scrapes the ground, and the grass turns to plates.', cam: { dist: 8.8, look: [2.9, 1.45, 0] }, draw(k) { k.ground('grass'); k.strip({ at: [.5, 0, 0], length: 10, width: 3 }); lane(k, 4.2); me(k, 'path'); spikes(k, 4.5, 0, .9, 9, .8); bits(k, [4.6, 0, 0], 1, 30, { up: 1.3 }); k.creature('Brambleback', { at: [6.4, .2] }); } },
    { beat: 'Hit', ms: '400 ms', cap: 'A friend skates past. The enemy’s feet go up.', cam: { yaw: 60, pitch: 17, dist: 10.6, look: [4.3, 1.4, 0] }, draw(k) { k.ground('grass'); lane(k, 10); me(k, 'path'); k.keeper({ model: 'Ironbound', main: 'Arming sword', at: [4, .75], y: .1, ...slide }); k.ribbon([[1.6, .35, .75], [2.7, .3, .75], [3.8, .35, .75]], .5, '#ffffff', .8); k.creature('Brambleback', { at: [7.5, -.5], y: .75, tip: 62 }); k.star([7.6, .5, .6], .5); bits(k, [7.4, .1, -.4], 1.2, 18); } },
    { beat: 'Leave', ms: '+4 s', cap: 'It melts from the edges in. The enemy sits and thinks.', cam: { yaw: 64, pitch: 15, dist: 8.6, look: [3, 1.35, 0] }, draw(k) { k.ground('grass'); melt(k, 1, 9.5, -1.3, 1.3, () => true, 3); rest(k); k.creature('Brambleback', { at: [5.6, -.2], y: -.1, tip: 26 }); page(k, [2.2, 1.6, .4], [.5, .6, .4]); page(k, [3.2, .1, 1.3], [0, .7, 0]); } },
  ] },
  { title: 'Cold Snap', line: '“Stamp once, and everyone near you freezes!”', facts: ['Level 2, survival', 'Circle 3.5 round you', 'Harm 8, frozen 2 s', 'Wait 12 s'], cam: { yaw: 74, pitch: 18, dist: 9.4, look: [.1, 1.6, 0] }, panels: [
    { beat: 'Gather', ms: '0–180 ms', cap: 'Too many of them. Up on tiptoe, with a big cold breath.', draw(k) { k.ground('grass'); k.circle({ r: 3.5 }); k.keeper({ ...S, reachR: [.45, 2.35, .4], aim: [.1, 1, 0], gripL: -.45, pose: { Lean: -8, ChestLean: -12, HipL: 4, KneeL: 2, HipR: 0, KneeR: 2, AnkleL: -30, AnkleR: -30, NeckNod: -4 } }); k.creature('Sproutling', { at: [2.6, .5], motion: 'attack', t: .4 }); k.creature('Cinderhound', { at: [-2.7, .4], yaw: 0, motion: 'run' }); k.puff([.8, 2.5, .3], .45, '#ffffff', .8); k.puff([1.2, 2.45, .4], .3, '#ffffff', .7); } },
    { beat: 'Release', ms: '180–260 ms', cap: 'Down in a tight squat. The stamp hits, and the cold runs out.', draw(k) { k.ground('grass'); k.circle({ r: 3.5 }); disc(k, 0, 0, 1.9); me(k, 'snap'); spikes(k, 0, 0, 1.9, 14, .75); bits(k, [0, 0, 0], 2.4, 26, { up: .9 }); k.creature('Sproutling', { at: [2.9, -.1], y: .7, tip: -10 }); k.creature('Cinderhound', { at: [-3, .4], yaw: 0, motion: 'run' }); } },
    { beat: 'Hit', ms: '260 ms', cap: 'Snap! Each one is caught in a block, mid-pounce.', draw(k) { k.ground('grass'); disc(k, 0, 0, 3.5); me(k, 'snap'); for (const [n, x, z, y, m] of [['Sproutling', 2.7, -.1, 180, 'stand'], ['Cinderhound', -2.7, .3, 0, 'run'], ['Seedling', .7, -2.4, 90, 'run']]) frozen(k, k.creature(n, { at: [x, z], yaw: y, motion: m, t: .8, y: n === 'Sproutling' ? .5 : .1 })); spikes(k, 0, 0, 3.5, 20, .8); k.star([1.5, 2.1, .7], .32); k.star([-1.7, 1.9, .9], .26); } },
    { beat: 'Leave', ms: '+2 s', cap: 'You walk out. They shake off the last of it.', draw(k) { k.ground('grass'); melt(k, -3.5, 3.5, -3.5, 3.5, (x, z) => Math.hypot(x, z) < 3.4); k.keeper({ ...S, at: [.3, 1.5], yaw: 20, reachR: [.3, 1.6, .85], aim: [-.55, 1, .1], reachL: [-.3, 1.5, -.6], pose: { Lean: 8, HipL: 32, KneeL: 10, HipR: -26, KneeR: 34 } }); k.creature('Cinderhound', { at: [-2.5, .5], yaw: 20 }); cap(k, k.creature('Sproutling', { at: [2.3, -1.4] }), .5); bits(k, [-2.5, 0, .5], 1.2, 26, { up: 1.4 }); bits(k, [2.3, 0, -1.4], 1, 14, { up: .3 }); } },
  ] },
  { title: 'Shush!', line: '“Shh! Even flying things stop.”', facts: ['Level 4', 'Cone 7 long, 70° wide', 'Harm 18, slow 1.5 s', 'Wait 9 s'], cam: { yaw: 68, pitch: 13, dist: 9.2, look: [2.4, 1.65, 0] }, panels: [
    { beat: 'Gather', ms: '0–300 ms', cap: 'Seeds are flying. One finger goes up.', draw(k) { k.ground('grass'); k.sector({ r: 7, arc: 70 }); finger(k, k.keeper({ ...S, ...POSE.shush, reachL: [.7, 2.05, -.35], pose: { Lean: -4, HipL: 14, KneeL: 10, HipR: -10, KneeR: 8 } })); k.creature('Bloom Spitter', { at: [6, -.4], motion: 'attack', t: .8 }); seed(k, [3.6, 2.2, .3]); seed(k, [4.8, 1.9, -.9]); } },
    { beat: 'Release', ms: '300–450 ms', cap: '“Shhh…” A cone of snow rolls out from the lips.', draw(k) { k.ground('grass'); k.sector({ r: 7, arc: 70 }); finger(k, me(k, 'shush')); for (let i = 0; i < 4; i++) k.puff([1.1 + i * .7, 2.3 - i * .12, (i % 2 - .5) * .3 * i], .35 + i * .22, '#ffffff', .85); bits(k, [2.6, 1, 0], 1, 24, { up: 2 }); k.creature('Bloom Spitter', { at: [6, -.4], motion: 'attack', t: 1 }); seed(k, [3.9, 2.1, .3]); seed(k, [4.8, 1.7, -.9]); } },
    { beat: 'Hit', ms: '450 ms', cap: 'Everything stops. Each seed hangs in the air in its own flake.', draw(k) { k.ground('grass'); wedge(k, 7, 70, { h: .08 }); finger(k, me(k, 'shush')); for (const p of [[2.7, 2.35, .5], [3.9, 1.5, 1.2], [4.3, 2.9, -.8]]) { plate(k, [p[0] - .2, p[1], p[2]], .62, { yaw: 60, cube: .08, op: .8 }); seed(k, [p[0] + .05, p[1], p[2] + .2], null); } frozen(k, k.creature('Bloom Spitter', { at: [6, -.6], motion: 'attack', t: 1 }), { upto: .5 }); snow(k, [3.8, .3, 0], 2.6, 46, 3); } },
    { beat: 'Leave', ms: '+1.5 s', cap: 'Tick, tick, tick: they drop. The enemy feels told off.', draw(k) { k.ground('grass'); melt(k, .7, 7, -4.2, 4.2, wide); rest(k, { reachL: [.5, 1.3, -.5], pose: { Lean: -4, HipL: 8, KneeL: 6, HipR: -6, KneeR: 4, NeckNod: -6 } }); for (const p of [[2.7, .22, .7], [3.7, .22, 1.3], [4.3, .22, -.5]]) { seed(k, p, null); k.puff([p[0], .25, p[2]], .3, '#ffffff', .6); } cap(k, k.creature('Bloom Spitter', { at: [6, -.4], tip: 8 }), .7); page(k, [2, 1.9, .5], [.6, .3, .4]); } },
  ] }],
};

// A dome of ice: a see-through shell, six ribs, two rings and a foot. ball: the same as a whole globe that rolls (turn in degrees).
function globe(k, x, z, r, { op = .2, y = 0, snowN = 70, ball, turn = 0 } = {}) {
  const m = new THREE.Mesh(new THREE.SphereGeometry(r, 40, 24, 0, 6.2832, 0, ball ? Math.PI : Math.PI / 2), new THREE.MeshBasicMaterial({ color: '#f4fffa', transparent: true, opacity: op, depthWrite: false, side: ball ? THREE.FrontSide : THREE.DoubleSide, fog: false }));
  m.position.set(x, y, z); k.scene.add(m); const L = [], q = rng(9), dot = (a, b, c, s = .1) => L.push({ p: [x + a, y + b, z + c], s: r < 1 ? s * .5 : s, c: '#fff', glow: true });
  for (let j = 0; j < 6; j++) for (let i = 1; i < 32; i++) { const e = (ball ? i / 32 * 180 - 90 : i / 32 * 90) * D, a = (j * 60 + turn) * D; if (ball) { const u = r * Math.cos(e) * Math.cos(j * 60 * D), v = r * Math.sin(e); dot(u * Math.cos(turn * D) - v * Math.sin(turn * D), u * Math.sin(turn * D) + v * Math.cos(turn * D), r * Math.cos(e) * Math.sin(j * 60 * D)); } else dot(r * Math.cos(e) * Math.cos(a), r * Math.sin(e), r * Math.cos(e) * Math.sin(a)); }
  if (!ball) for (const e of [32, 62]) for (let i = 0; i < 90; i++) { const a = i / 90 * 6.2832, d = r * Math.cos(e * D); dot(d * Math.cos(a), r * Math.sin(e * D), d * Math.sin(a)); }
  if (!ball) for (let i = 0; i < 96; i++) { const a = i / 96 * 6.2832; L.push({ p: [x + r * Math.cos(a), y + .14, z + r * Math.sin(a)], s: .28, c: i % 8 < 4 ? '#fff' : C.mint, rot: [0, -a, 0] }); }
  for (let i = 0; i < snowN; i++) { const a = q() * 6.283, u = Math.acos(ball ? 2 * q() - 1 : q()), d = r * .92 * Math.cbrt(q()); dot(d * Math.sin(u) * Math.cos(a), d * Math.cos(u) + (ball ? 0 : .1), d * Math.sin(u) * Math.sin(a), .1 + .1 * q()); } k.cubes(L);
}
const second = {
  id: 'frost-staff-skills-2', title: 'Frost Staff: the grand ones', sub: 'The bigger the ice, the quieter the keeper. The joke lands after a wait.', palette: PAL, cam: CAM,
  rows: [{ title: 'Snow Globe', line: '“Shake up a snowstorm in a bubble!”', facts: ['Level 6', 'Circle 3.5, up to 16 away, 5 s', 'Harm 3 each ½ s, half speed', 'Wait 11 s'], cam: { yaw: 66, pitch: 14, dist: 10.4, look: [3.3, 1.9, 0] }, panels: [
    { beat: 'Gather', ms: '0–350 ms', cap: 'A tiny globe appears between your hands. You give it a shake.', draw(k) { k.ground('grass'); k.circle({ at: [5.4, 0, 0], r: 3.5 }); k.keeper({ ...S, reachR: [.65, 1.8, .55], aim: [-.5, 1, .35], reachL: [.8, 1.7, -.45], pose: { Lean: 16, HipL: 30, KneeL: 44, HipR: 4, KneeR: 40, NeckNod: 6 } }); globe(k, .98, .1, .42, { ball: true, y: 2.05, op: .4, snowN: 12 }); k.creature('Mire Newt', { at: [4.6, .8] }); k.creature('Brambleback', { at: [6.4, -1] }); } },
    { beat: 'Release', ms: '350–500 ms', cap: 'Up go the arms, and six ribs of ice close over the top.', draw(k) { k.ground('grass'); k.circle({ at: [5.4, 0, 0], r: 3.5 }); me(k, 'globe'); globe(k, 5.4, 0, 3.5, { op: .05, snowN: 18 }); k.creature('Mire Newt', { at: [4.6, .8] }); k.creature('Brambleback', { at: [6.4, -1] }); k.arrow([1.5, .8, 1], [3.2, 3.6, 1], { bend: .3 }); } },
    { beat: 'Hit', ms: '0.5–5.5 s', cap: 'Inside it snows and snows, and everyone moves like treacle.', draw(k) { k.ground('grass'); disc(k, 5.4, 0, 3.4, { tile: .25 }); const a = me(k, 'globe'); cap(k, k.creature('Mire Newt', { at: [4.4, 1], y: .1, motion: 'run' }), .5); cap(k, k.creature('Brambleback', { at: [6.4, -.9], y: .1, motion: 'run' }), .8); globe(k, 5.4, 0, 3.5, { op: .2, snowN: 130 }); k.star(a.main.tip, .5); } },
    { beat: 'Leave', ms: '+0.5 s', cap: 'The bubble pops. The snow falls down all at once.', draw(k) { k.ground('grass'); disc(k, 5.4, 0, 3.4, { tile: .25, h: .22 }); rest(k); cap(k, k.creature('Mire Newt', { at: [4.4, 1], y: .15 }), .7); cap(k, k.creature('Brambleback', { at: [6.4, -.9], y: .15 }), 1); bits(k, [5.4, .3, 0], 3.4, 60, { up: 1.6 }); for (const [x, z] of [[2.6, 1.6], [5.4, 2.9], [8, 1.4]]) k.puff([x, .5, z], .7, '#ffffff', .6); } },
  ] },
  { title: 'Overdue', line: '“Stamp! Three… two… one… time’s up!”', facts: ['Level 8', 'Mark up to 16 away, then a circle of 4', 'Harm 55 after 3 s', 'Wait 16 s'], cam: { yaw: 66, pitch: 13, dist: 9.8, look: [3.2, 1.75, 0] }, panels: [
    { beat: 'Gather', ms: '0–350 ms', cap: 'Lift the stamp. Breathe on it. Choose who is late.', draw(k) { k.ground('grass'); k.keeper({ ...S, reachR: [.55, 2.75, .25], aim: [-.72, .7, 0], gripL: -.5, pose: { Lean: -8, ChestLean: -10, HipL: 62, KneeL: 72, HipR: -8, KneeR: 8 } }); k.creature('Bloomwarden', { at: [5.6, -.2] }); k.creature('Sproutling', { at: [3.9, 1.7] }); } },
    { beat: 'Release', ms: '350–500 ms', cap: 'Thump. The mark lands on the biggest one, with three lights.', draw(k) { k.ground('grass'); k.circle({ at: [5.6, 0, -.2], r: 4 }); disc(k, 1.6, 0, .75); me(k, 'stamp'); bits(k, [1.6, 0, 0], .9, 18, { up: .7 }); const c = k.creature('Bloomwarden', { at: [5.6, -.2] }); k.creature('Sproutling', { at: [3.9, 1.7] }); plate(k, [c.mid.x - .3, c.mid.y + .5, c.box.max.z + .2], .85, { yaw: 66, mark: true, pips: 3 }); } },
    { beat: 'Hit', ms: '3.5 s', cap: 'Time’s up. It shatters over everyone who stood too near.', cam: { dist: 10.8, look: [4, 1.8, 0] }, draw(k) { k.ground('grass'); disc(k, 5.6, -.2, 4, { tile: .25 }); rest(k, { reachL: [.35, 1.45, -.75], pose: { Lean: -4, HipL: 8, KneeL: 6, HipR: -6, KneeR: 4 } }); k.creature('Bloomwarden', { at: [5.6, -.2], y: .15, tip: 14 }); k.creature('Sproutling', { at: [3.6, 2.2], y: .9, tip: 40, yaw: 230 }); k.creature('Seedling', { at: [7.9, 1.6], y: 1.1, tip: 40, yaw: 20 }); spikes(k, 5.6, -.2, 2, 13, 2.1, { w: .5 }); spikes(k, 5.6, -.2, 3.7, 20, .8); bits(k, [5.6, .6, 0], 3.4, 60, { up: 3, s: .24 }); k.star([5, 2.4, 1.2], .8); pages(k, [5.6, 2.6, 0], 3.2, 7, { h: 1.6 }); } },
    { beat: 'Leave', ms: '+1.5 s', cap: 'Lost pages float home. You catch one and read it.', draw(k) { k.ground('grass'); melt(k, 1.6, 9.6, -4.2, 3.8, (x, z) => Math.hypot(x - 5.6, z + .2) < 3.8); const a = rest(k, { reachL: [.62, 2.05, -.2], pose: { HipL: 8, KneeL: 6, HipR: -6, KneeR: 4, NeckNod: 14 } }), h = a.bone('grip_l'); page(k, [h.x + .1, h.y + .25, h.z + .05], [0, 0, 1], .5); cap(k, k.creature('Bloomwarden', { at: [6.4, -.4], tip: 10 }), .8); pages(k, [4.6, .7, 0], 2.8, 9, { h: 2.4, seed: 4 }); pages(k, [5, 0, 0], 3, 6, { floor: true, seed: 8 }); } },
  ] },
  { title: 'Mastery: Final Notice', line: '“The biggest stamp in the library!”', facts: ['Level 10, on Overdue', 'Marks everyone in a circle of 5', 'They all go at once'], cols: 2, height: 560, cam: { yaw: 64, pitch: 9, dist: 14, look: [4, 3, 0] }, panels: [
    { cap: 'A stamp as big as a house comes down where you stamp. Every enemy under it gets a mark.', draw(k) { k.ground('grass'); k.circle({ at: [6.4, 0, 0], r: 5 }); me(k, 'stamp', { main: 'Frost staff 10' }); plate(k, [6.4, 3.1, 0], 3.1, { cube: .16, tilt: 90, thick: 3 }); for (const [y, a, h, b, c] of [[3.8, 3.8, .9, 3.2, '#e6f7ef'], [4.45, 2.6, .5, 2.2, '#ffffff'], [6, 1, 3, 1, C.mint], [5.1, 1.25, .3, 1.25, C.brass], [6.6, 1.25, .3, 1.25, C.brass]]) part(k.scene, [6.4, y, 0], [a, h, b], icy(c)); for (const [n, x, z] of [['Brambleback', 6.2, -1.6], ['Sproutling', 4.4, 1.6], ['Sproutling', 8.5, 1.4], ['Mire Newt', 6.6, 2.3]]) k.creature(n, { at: [x, z] }); for (const [x, z] of [[3.5, 1], [9.3, .8]]) k.arrow([x, 6, z], [x, 3.6, z]); snow(k, [6.4, 0, 0], 4.6, 50, 6); } },
    { cap: 'Three seconds later every mark goes at once, and all the lost pages come out.', draw(k) { k.ground('grass'); disc(k, 6.4, 0, 5, { tile: .25 }); finger(k, rest(k, { main: 'Frost staff 10', reachL: [.66, 2.42, -.12] })); for (const [n, x, z, y, t] of [['Brambleback', 6.6, -1.8, .9, 30], ['Sproutling', 4, 2, 1.7, 50], ['Sproutling', 9.2, 1, 2.1, 50], ['Mire Newt', 6.7, 2.7, 1.3, 40]]) { k.creature(n, { at: [x, z], y, tip: t }); spikes(k, x, z, .8, 7, 1.7, { w: .42, seed: x | 0 }); } spikes(k, 6.4, 0, 1.4, 9, 3.6, { w: .8 }); spikes(k, 6.4, 0, 4.8, 26, .9); bits(k, [6.4, .5, 0], 4.6, 110, { up: 5, s: .28 }); pages(k, [6.4, 2, 0], 4.6, 20, { h: 4, s: .62 }); k.star([6.4, 3.3, 1.4], 1.1); } },
  ] }],
};

/* Things made of ice for the Twists. */
function ramp(k) { const L = []; for (let i = 0; i < 24; i++) { const t = i / 23, h = .1 + 1.55 * t * t; for (let j = 0; j < 12; j++) { const rim = j === 0 || j === 11 || i === 23; L.push({ p: [6 + t * 2.1, h / 2, -1.44 + j * .26], s: [.1, h, .26], c: rim ? '#ffffff' : (i >> 2) % 2 ? '#e6f7ef' : C.mint, glow: j === 11 || i === 23 }); } } k.cubes(L); }
function tile(k, p, rot) { const g = new THREE.Group(); part(g, [0, 0, 0], [.6, .1, .55], icy('#f4fffa')); part(g, [0, .06, 0], [.42, .04, .38], icy(C.mint)); g.position.set(...p); g.rotation.set(...rot, 'YXZ'); k.scene.add(g); }
function snowman(k) {
  const L = [], ball = (cy, r) => { const s = .125, n = Math.ceil(r / s); for (let a = -n; a <= n; a++) for (let b = -n; b <= n; b++) for (let c = -n; c <= n; c++) { const d = Math.hypot(a, b, c); if (d <= n && d > n - 1.8) L.push({ p: [a * s, cy + b * s, c * s], s, c: (a * 7 + b * 3 + c * 5) % 4 ? '#f6fbf9' : '#e2efe9' }); } };
  ball(.8, .85); ball(1.95, .62); ball(2.75, .42); const add = (p, s, c) => L.push({ p, s, c });
  add([0, 3.14, 0], [1.05, .1, 1.05], '#5b3a24'); add([0, 3.33, 0], [.6, .34, .6], '#6b4529'); add([0, 3.2, 0], [.64, .09, .64], '#3f2818'); add([.62, 2.72, .05], [.45, .12, .12], COL.gold);
  for (const s of [-1, 1]) { add([.4, 2.88, s * .17], [.12, .12, .12], '#2a241e'); add([.1, 2.2, s * .95], [.09, .09, .8], '#5d4128'); } for (const y of [2.2, 1.95, 1.7]) add([.62, y, 0], [.1, .11, .11], '#2a241e'); k.cubes(L); k.item('Frost staff', { at: [-.7, 1.54, 1.25], rot: [0, 25, 0] });
}
function shelf(k, x, full) {
  const q = rng(6), cols = [C.cover, C.page, '#ffffff', '#93cdb8', '#7a5a3c'], L = []; for (const z of [-1.9, 0, 1.9]) L.push({ p: [x, 1.35, z], s: [.5, 2.7, .16], c: '#e6f7ef' }); for (const y of [.1, .95, 1.8, 2.65]) L.push({ p: [x, y, 0], s: [.56, .14, 4], c: '#ffffff', glow: true });
  for (const y of [.17, 1.02, 1.87]) for (let z = -1.75; z < 1.75; z += .17) { const h = .45 + .22 * q(); if (Math.abs(z) < .15 || q() < (full ? .1 : .45)) continue; L.push({ p: [x, y + h / 2, z], s: [.42, h, .13], c: cols[Math.floor(q() * 5)] }); } k.cubes(L); for (const [y, z] of [[1.3, .9], [2.15, -.9]]) seed(k, [x - .2, y, z], null);
}
const twists = {
  id: 'frost-staff-twists', title: 'Frost Staff: Twists', sub: 'Two picks at each level. Neither is the right one.', palette: PAL, cam: CAM,
  rows: [{ title: 'Level 3: Frost Path', line: 'A jump, or a floor that gives way.', cam: { yaw: 62, pitch: 15, dist: 10, look: [3.9, 1.7, 0] }, panels: [
    { beat: 'Ski Jump', cap: 'The far end of the path curls up into a ramp.', draw(k) { k.ground('grass'); lane(k, 7); ramp(k); me(k, 'path'); k.keeper({ model: 'Ironbound', main: 'Arming sword', at: [4.2, .5], y: .1, ...slide }); k.ribbon([[2, .35, .5], [3, .3, .5], [4, .35, .5]], .5, '#fff', .8); } },
    { cap: 'Friends fly over the enemy’s head and land behind it.', cam: { dist: 12.4, look: [5.2, 2.6, 0] }, draw(k) { k.ground('grass'); lane(k, 7); ramp(k); rest(k); k.keeper({ model: 'Ironbound', main: 'Arming sword', at: [8.8, .4], y: 2.4, base: 'none', reachR: [.2, 2.9, .8], reachL: [.4, 2.8, -.8], pose: { Lean: 14, HipL: 70, KneeL: 80, HipR: 10, KneeR: 70 } }); k.ribbon([[6.8, 1.7, .5], [7.7, 2.8, .5], [8.7, 3.4, .5]], .7, '#fff', .85); k.creature('Brambleback', { at: [9.4, -.6] }); bits(k, [7.6, 1.4, .3], .7, 14); } },
    { beat: 'Thin Ice', cap: 'The path is thin. It creaks and cracks under enemies.', draw(k) { k.ground('grass'); lane(k, 10, 3, { h: .06 }); me(k, 'path'); k.creature('Brambleback', { at: [6, 0], y: .06, motion: 'run' }); k.cracks({ at: [6, .1, 0], r: 1.7, c: C.cover }); k.label([6, 2.9, 0], 'creak…'); } },
    { cap: 'Plop! It is knee-deep in slush, and cannot walk for 2 s.', draw(k) { k.ground('grass'); lane(k, 10, 3, { h: .06 }); rest(k); k.creature('Brambleback', { at: [6, 0], y: -.75 }); for (let i = 0; i < 9; i++) { const a = i * 40 * D; tile(k, [6 + 1.5 * Math.cos(a), .34, 1.35 * Math.sin(a)], [.5 * Math.sin(a), a, .6]); } bits(k, [6, .1, 0], 1.6, 34, { up: 1.5 }); k.label([6, 2.5, 0], 'plop!'); } },
  ] },
  { title: 'Level 5: Cold Snap', line: 'Hide in plain sight, or let the cold spread.', cam: { yaw: 62, pitch: 14, dist: 9.4, look: [1.7, 1.6, 0] }, panels: [
    { beat: 'Snowman', cap: 'You vanish into a snowman. It has your hat on.', draw(k) { k.ground('grass'); disc(k, 0, 0, 3.5); snowman(k); frozen(k, k.creature('Sproutling', { at: [2.9, .2], y: .1 })); k.puff([.9, .4, .9], .6, '#fff', .7); k.puff([-.9, .5, .7], .6, '#fff', .7); } },
    { cap: 'Enemies walk right past for 2 s, or until you move.', draw(k) { k.ground('grass'); disc(k, 0, 0, 1.2, { h: .06 }); snowman(k); const c = k.creature('Sproutling', { at: [2.4, 1], yaw: 20, motion: 'run' }); k.creature('Cinderhound', { at: [2.8, -1.8], yaw: 150, motion: 'run' }); k.label([c.top.x, c.top.y + .3, c.top.z], '?'); } },
    { beat: 'Catching Cold', cap: 'One stays frozen. Another bumps into it…', draw(k) { k.ground('grass'); disc(k, 0, 0, 1.9); me(k, 'snap', { at: [-.6, 0] }); frozen(k, k.creature('Sproutling', { at: [1.8, .2], y: .1 })); k.creature('Cinderhound', { at: [3.9, .2], motion: 'run' }); k.arrow([4.2, 2.5, .2], [2.5, 2.1, .2], { bend: .4 }); } },
    { cap: '…and freezes too. The cold hops on up to three times.', draw(k) { k.ground('grass'); rest(k, { at: [-.6, 0] }); disc(k, 3, .2, 2.4); frozen(k, k.creature('Sproutling', { at: [1.6, .2], y: .1 })); frozen(k, k.creature('Cinderhound', { at: [4.1, .2], y: .1, motion: 'run' })); spikes(k, 3, .2, 2.4, 14, .7); k.star([2.5, 1.6, 1], .5); } },
  ] },
  { title: 'Level 7: Shush!', line: 'Keep what they threw, or teach them manners.', cam: { yaw: 64, pitch: 13, dist: 9, look: [2.9, 1.6, 0] }, panels: [
    { beat: 'Bookshelf', cap: 'The stopped shots join up into a shelf of ice.', draw(k) { k.ground('grass'); finger(k, me(k, 'shush')); shelf(k, 3, false); k.creature('Bloom Spitter', { at: [6.3, -.4], motion: 'attack', t: .8 }); snow(k, [2.2, .4, 0], 1.3, 26, 2.4); } },
    { cap: 'It stands for 3 s, and stops the next shots too.', draw(k) { k.ground('grass'); shelf(k, 3, true); rest(k, { at: [-1.1, .2] }); k.keeper({ model: 'Emberforged', main: 'Fire staff', at: [1.7, 1.2], reachR: [.3, 1.4, .8], aim: [-.4, 1, 0], pose: { Lean: 10, HipL: 40, KneeL: 60, HipR: 10, KneeR: 60 } }); k.creature('Bloom Spitter', { at: [6.3, -.4], motion: 'attack', t: 1 }); seed(k, [4.2, 1.5, .4]); k.star([3.4, 1.5, .5], .5); } },
    { beat: 'Indoor Voices', cap: 'Now they must whisper, and creep about on tiptoe.', draw(k) { k.ground('grass'); wedge(k, 7, 70, { h: .07 }); finger(k, me(k, 'shush')); for (const [n, x, z] of [['Brambleback', 5.6, -.9], ['Sproutling', 3.7, .8]]) { const c = k.creature(n, { at: [x, z], y: .32, motion: 'run', tip: -6 }); k.label([c.top.x, c.top.y + .35, c.top.z], 'shh'); for (const s of [-1, 1]) k.puff([x + .7 * s, .2, z + .5], .22, '#ffffff', .7); } } },
    { cap: 'For 3 s they cannot start an attack. Out they creep.', draw(k) { k.ground('grass'); melt(k, .7, 7, -4.2, 4.2, wide); rest(k); for (const [n, x, z] of [['Brambleback', 5.7, -1.1], ['Sproutling', 3.8, .9]]) { const c = k.creature(n, { at: [x, z], yaw: 10, tip: -6, motion: 'run' }); plate(k, [c.top.x, c.top.y + .5, c.top.z], .42, { yaw: 64, cube: .07 }); } k.arrow([3.2, .3, 1.8], [5.8, .3, 1.8], { bend: .5 }); page(k, [2.4, 1.9, 0], [.5, .3, .4]); } },
  ] },
  { title: 'Level 9: Snow Globe', line: 'Shake it, or roll it.', cam: { yaw: 64, pitch: 13, dist: 11.2, look: [3.8, 2.1, 0] }, panels: [
    { beat: 'Shake It', cap: 'Press again: you grab the air and shake.', draw(k) { k.ground('grass'); globe(k, 5.6, 0, 3.5, { snowN: 110, op: .14 }); k.keeper({ ...S, reachR: [.75, 2.5, .5], aim: [-.4, 1, .5], reachL: [.8, 2.4, -.5], pose: { Lean: 6, Roll: 14, HipL: 34, KneeL: 40, HipR: 0, KneeR: 40, HipOutL: 16, HipOutR: 16 } }); k.creature('Mire Newt', { at: [4.7, .9] }); k.creature('Brambleback', { at: [6.5, -.9] }); k.arrow([1.5, 3.5, 0], [.2, 3.7, 1.4], { bend: .3 }); k.arrow([.2, 1, 1.4], [1.6, .8, .4], { bend: -.2 }); } },
    { cap: 'Everyone inside tumbles about, once, and lands dizzy.', draw(k) { k.ground('grass'); disc(k, 5.6, 0, 3.4, { tile: .25 }); globe(k, 5.6, 0, 3.5, { y: .3, snowN: 150, op: .16 }); k.keeper({ ...S, reachR: [.75, 2.3, .5], aim: [-.4, 1, -.5], reachL: [.8, 2.6, -.5], pose: { Lean: 6, Roll: -14, HipL: 34, KneeL: 40, HipR: 0, KneeR: 40, HipOutL: 16, HipOutR: 16 } }); k.creature('Mire Newt', { at: [4.6, 1], y: 2.2, tip: 150 }); k.creature('Brambleback', { at: [6.6, -.2], y: 1, tip: 75 }); k.arrow([4.2, 4.3, .5], [7, 4.3, .5], { bend: .8 }); } },
    { beat: 'Roll Away', cap: 'Give it a push, and the globe rolls the way you look.', draw(k) { k.ground('grass'); globe(k, 4.2, 0, 2.3, { ball: true, y: 2.3, op: .3, snowN: 60 }); k.keeper({ ...S, at: [.6, 0], reachR: [1.05, 2.1, .45], aim: [-.3, 1, .5], reachL: [1.05, 2, -.4], pose: { Lean: 34, HipL: 44, KneeL: 40, HipR: -34, KneeR: 20 } }); k.creature('Sproutling', { at: [4.2, .2], y: .5, motion: 'run' }); k.creature('Cinderhound', { at: [7.5, .3] }); k.arrow([4.4, 5, 0], [7, 4.2, 0], { bend: .7 }); } },
    { cap: 'It scoops up more on its way, 10 blocks, then it pops.', draw(k) { k.ground('grass'); lane(k, 5.4, 2, { h: .05 }); rest(k, { reachL: [1, 2.5, -.4], pose: { Lean: 4, HipL: 20, KneeL: 10, HipR: -16, KneeR: 8 } }); globe(k, 6.4, 0, 2.3, { ball: true, y: 2.3, turn: 35, op: .3, snowN: 60 }); k.creature('Sproutling', { at: [5.9, .4], y: 3, tip: 170 }); k.creature('Cinderhound', { at: [6.5, 0], y: .7, tip: 20, scale: .85 }); for (const y of [1, 2.6]) k.ribbon([[2, y, .6], [3, y, .6], [4, y, .6]], .3, '#ffffff', .8); } },
  ] }],
};

export const boards = [sheetBoard, first, second, twists];
