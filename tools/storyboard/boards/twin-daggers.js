// The Twin Daggers: one from a retiring burglar (it still opens doors), one from a very shy ghost (it hides its eyes).
import { sculpt, COL } from '../kit.js';
const C = { steel: '#c9d2dc', edge: '#f3f7fb', dark: '#5b6470', night: '#2f2a3c', wrap: '#453c58', brass: '#C49E48', violet: '#9A86C8', pale: '#d9cdf2', deep: '#6c589c', light: '#efe8ff', blush: '#e7a3c4', eye: '#2a2140' };
const V = COL.violet, PALE = C.pale, GOLD = COL.gold, INK = '#0c0a09';

/* ---- the pair. grow 0, 1 or 2: level 1, 5 and 10 ---- */
const burglar = (name, grow = 0) => sculpt(name, { size: 1 / 32, build(g) {
  const L = 25 + grow * 4;
  g.box(-2, -5, -2, 2, 6, 2, C.night); for (let y = -4; y < 6; y += 3) g.box(-2, y, -2, 2, y + 1, 2, C.wrap);
  // the pommel is the bow of a key: a ring
  for (let x = -5; x < 5; x++) for (let y = -14; y < -4; y++) { const d = Math.hypot(x + .5, y + 9.5); if (d < 5.2 && d > 2.2) g.box(x, y, -1, x + 1, y + 1, 1, C.brass); }
  // the guard is a burglar's mask, with two eyes peeping out
  g.box(-8, 6, -3, 8, 11, 3, C.night); g.box(-9, 8, -2, 9, 12, 2, C.night);
  for (const s of [-1, 1]) for (const z of [-4, 3]) { g.box(s * 4 - 2, 7, z, s * 4 + 2, 11, z + 1, C.edge); g.box(s * 4, 8, z, s * 4 + 2, 10, z + 1, C.eye); }
  // a broad blade; its back is cut like a key
  for (let y = 11; y < 11 + L; y++) { const e = 11 + L - y, w = Math.min(4, Math.ceil(e / 2)); g.box(-w, y, -1, w + 1, y + 1, 1, x => x >= w - 1 ? C.edge : x <= -w + 1 ? C.dark : C.steel); }
  for (const y of [15, 20, 25].concat(grow ? [30] : [])) g.box(-8, y, -1, -3, y + 3, 1, grow > 1 ? C.brass : C.steel);
  if (grow) { g.box(-1, 13, -2, 1, 8 + L, 2, grow > 1 ? '#ffe9a8' : C.brass, grow > 1); g.box(-10, 11, -2, -8, 15, 2, C.brass); g.box(8, 11, -2, 10, 15, 2, C.brass); }
  if (grow > 1) { g.box(-12, 13, -1, -10, 20, 1, C.brass); g.box(10, 13, -1, 12, 20, 1, C.brass); }
} });
const ghostly = (name, grow = 0) => sculpt(name, { size: 1 / 32, slot: 'off hand', build(g) {
  const L = 25 + grow * 4;
  g.box(-2, -5, -2, 2, 6, 2, C.deep); for (let y = -4; y < 6; y += 3) g.box(-2, y, -2, 2, y + 1, 2, C.violet);
  // the pommel is a wisp of a tail
  g.box(-3, -8, -2, 3, -5, 2, C.pale); g.box(-1, -11, -2, 4, -8, 2, C.pale); g.box(2, -13, -1, 5, -10, 1, C.light);
  // the guard is a small ghost with both hands over its eyes
  g.ball(0, 10, 0, 8, 6, 4, C.pale); g.box(-10, 7, -2, -6, 10, 2, C.pale); g.box(6, 7, -2, 10, 10, 2, C.pale);
  for (const z of [-5, 4]) { for (const s of [-1, 1]) { g.box(s * 4 - 2, 9, z, s * 4 + 2, 13, z + 1, C.light); g.box(s * 5 - 1, 7, z, s * 5 + 1, 8, z + 1, C.blush); } g.box(-1, 6, z, 1, 8, z + 1, C.eye); }
  // a blade like a wisp: it leans one way, then the other
  for (let y = 14; y < 14 + L; y++) { const e = 14 + L - y, w = Math.min(4, Math.ceil(e / 2.4)), o = Math.round(2 * Math.sin((y - 14) / 5)); g.box(o - w, y, -1, o + w + 1, y + 1, 1, x => x >= o + w - 1 || x <= o - w + 1 ? C.light : C.violet); }
  if (grow) for (let y = 16; y < 9 + L; y++) { const o = Math.round(2 * Math.sin((y - 14) / 5)); g.box(o, y, -2, o + 1, y + 1, 2, C.light, true); }
  if (grow > 1) for (const s of [-1, 1]) for (let i = 0; i < 9; i++) { const x = s * (9 + Math.round(3 * Math.sin(i / 2.5))); g.box(x - 1, 10 + i, -1, x + 1, 11 + i, 1, C.light, true); }
} });
for (const [i, n] of ['', ' 5', ' 10'].entries()) { burglar('Burglar' + n, i); ghostly('Shy' + n, i); }
const D = { main: 'Burglar', off: 'Shy' };

/* ---- Little Boo: about a block tall, faces its own +x ---- */
const boo = (name, o = {}) => { sculpt(name, { size: 1 / 32, build(g) {
  g.ball(0, 19, 0, 11, 12, 11, C.pale);
  for (let y = 0; y < 19; y++) for (let x = -13; x <= 13; x++) for (let z = -13; z <= 13; z++) { const r = 11 + (y < 8 ? (8 - y) / 5 : 0), a = Math.atan2(z, x); if (Math.hypot(x, z) <= r && y >= 2 + 2.6 * Math.sin(a * 6)) g.set(x, y, z, y < 4 ? C.violet : C.pale); }
  g.box(-2, 30, -1, 1, 33, 1, C.pale); g.box(-4, 32, -1, -1, 35, 1, C.light); // a wisp of hair
  if (o.hide) for (const s of [-1, 1]) g.ball(11, 18, s * 5, 3, 4, 4, C.light); // hands over its eyes
  else for (const s of [-1, 1]) if (o.wave && s > 0) g.ball(2, 25, 14, 3, 5, 3, C.light); else g.ball(5, 11, s * 13, 4, 3, 3, C.light);
} }); sculpt(name + ' face', { size: 1 / 32, build(g) {
  for (const s of [-1, 1]) { if (!o.hide) { g.box(10, 14, s * 5 - 2, 13, 21, s * 5 + 2, C.eye); g.box(12, 18, s * 5 - 1, 14, 20, s * 5 + 1, '#ffffff'); } g.box(10, 10, s * 7 - 1, 12, 12, s * 7 + 2, C.blush); }
  if (o.loud) g.ball(11, 9, 0, 2, 4, 4, C.eye); else g.box(11, 10, -1, 13, 12, 1, C.eye);
} }); };
boo('Boo'); boo('Boo hiding', { hide: 1 }); boo('Boo waving', { wave: 1 }); boo('Boo loud', { loud: 1 });
// Boo is see-through but keeps its face: the kit's ghost paints one flat colour, so the lit model is made see-through here.
function drawBoo(k, p, { yaw = 0, as = 'Boo', scale = 1, op = .86, arms = false, tilt = 0 } = {}) {
  const n = k.scene.children.length; k.item(as, { at: p, rot: [0, -yaw, tilt], scale });
  if (arms) { const a = yaw * Math.PI / 180, q = (f, r, u) => [p[0] + (f * Math.cos(a) - r * Math.sin(a)) * scale, p[1] + u * scale, p[2] + (f * Math.sin(a) + r * Math.cos(a)) * scale]; for (const s of [.5, -.5]) k.item('Shy', { at: q(.35, s, .4), rot: [0, -yaw, -65], scale: .55 * scale }); }
  const soft = k.scene.children.slice(n); k.item(as + ' face', { at: p, rot: [0, -yaw, tilt], scale });
  if (!k.silhouette) { for (const m of soft) { m.material = m.material.clone(); m.material.transparent = true; m.material.opacity = op; if (m.material.emissive) { m.material.emissive.set(V); m.material.emissiveIntensity = .3; } m.castShadow = false; } k.glow([p[0], p[1] + .5 * scale, p[2]], .95 * scale, V, .55); }
}
const button = (name, face, rim) => sculpt(name, { size: 1 / 32, build(g) { for (let x = -7; x < 7; x++) for (let z = -7; z < 7; z++) { const d = Math.hypot(x + .5, z + .5), hole = [1.5, 2.5].includes(Math.abs(x + .5)) && [1.5, 2.5].includes(Math.abs(z + .5)); if (d < 7 && !hole) g.box(x, 0, z, x + 1, d > 5 ? 4 : 2, z + 1, d > 5 ? rim : face); } } });
button('Button', '#b59ce6', '#d9cdf2'); button('Gold button', GOLD, '#ffe9a8');

/* ---- helpers ---- */
const arr = p => p.isVector3 ? [p.x, p.y, p.z] : p;
// The weapon's own mark: two short cuts that cross, built of gold cubes, always square to the camera.
function cross(k, p, s = .8, { c = GOLD, w = .28, turn = 0, rim = V } = {}) {
  const T = k.THREE, Q = k.camera.quaternion, v = (x, y, z = 0) => new T.Vector3(x, y, z).applyQuaternion(Q), q = new T.Vector3(...arr(p)), L = [], n = 13;
  for (const a of [45, 135]) { const t = (a + turn) * Math.PI / 180, e = new T.Euler().setFromQuaternion(Q.clone().multiply(new T.Quaternion().setFromAxisAngle(new T.Vector3(0, 0, 1), t)));
    for (let i = 0; i < n; i++) { const u = i / (n - 1) * 2 - 1, h = w * (1 - Math.abs(u) ** 1.6 * .85), bow = (1 - u * u) * s * .12, at = q.clone().add(v(Math.cos(t) * u * s - Math.sin(t) * bow, Math.sin(t) * u * s + Math.cos(t) * bow)), len = s * 2 / n * 1.04, rot = [e.x, e.y, e.z];
      if (k.silhouette) L.push({ p: at, s: [len, h, .02], c: INK, glow: true, rot });
      else { L.push({ p: at.clone().add(v(0, 0, -.04)), s: [len * 1.02, h * 1.7, .02], c: rim, glow: true, rot }, { p: at, s: [len, h, .02], c, glow: true, rot }, { p: at.clone().add(v(0, 0, .04)), s: [len, h * .38, .02], c: COL.cream, glow: true, rot }); } } }
  k.cubes(L); if (!k.silhouette) k.glow(q, s * .9, GOLD, .45);
}
// After-images: the kit's ghost, shaded and with depth, so a body reads as one shape and not as a pile of boxes.
function shade(k, op, fn, c = '#a58fdc') { const n = k.scene.children.length, r = fn(); for (const m of k.scene.children.slice(n)) if (m.isMesh) { m.material = new k.THREE.MeshLambertMaterial({ color: c, emissive: c, emissiveIntensity: .35, transparent: true, opacity: op }); } return r; }
const ghosts = (k, list, pose, o = {}) => list.forEach(([x, z, op, yaw = 0, y = 0]) => shade(k, op, () => k.keeper({ ...D, ...pose, at: [x, z], y, yaw, ghost: { color: V, opacity: op }, ...o })));
const coat = (k, x, z, op = .75, o = {}) => shade(k, op, () => k.keeper({ ...P.coat, at: [x, z], ghost: {}, ...o }), '#d9cdf2');
const scatter = (k, x, z, r, n = 16, seed = 3, gold = 0) => { const g = k.rng(seed); for (let i = 0; i < n; i++) { const a = i * 2.4, d = r * Math.sqrt((i + .5) / n); k.item(i < gold ? 'Gold button' : 'Button', { at: [x + d * Math.cos(a), .04, z + d * Math.sin(a)], rot: [0, g() * 90, 0], scale: 1.35 }); } };
const lamp = (k, x = 1.5) => { const l = new k.THREE.DirectionalLight('#ffe9cf', 1.5); l.position.set(x + 4, 6, 9); l.target.position.set(x, 0, 0); k.scene.add(l, l.target); }; // lamplight from the viewer's side, so a night scene stays easy to read
const dizzy = (k, c, n = 4) => { for (let i = 0; i < n; i++) { const a = i / n * 6.28; k.star([c.top.x + .5 * Math.cos(a), c.top.y + .3 + .08 * Math.sin(a * 2), c.top.z + .5 * Math.sin(a)], .15, i % 2 ? GOLD : COL.cream); } };

/* ---- the poses: one shape a skill ---- */
const P = {
  rest: { reachR: [.5, 1.35, .62], aim: [.75, .65, .1], reachL: [.5, 1.35, -.62], aimOff: [.75, .65, -.1], pose: { Lean: 5, HipR: -12, KneeR: 14, HipL: 16, KneeL: 16 } },
  coil: { reachR: [-.35, 1.75, .75], aim: [-.6, .75, .3], reachL: [.7, 1.65, -.15], aimOff: [.3, .9, .3], pose: { Lean: 22, ChestLean: 10, ChestTwist: 22, HipR: -30, KneeR: 40, HipL: 52, KneeL: 66, NeckNod: -14, HeadYaw: -16 } },
  cuts: { reachR: [1.15, 1.75, -.12], aim: [.6, .75, -.5], reachL: [1.15, 1.65, .12], aimOff: [.6, .75, .5], pose: { Lean: 26, ChestLean: 12, HipR: -42, KneeR: 18, HipL: 56, KneeL: 54, NeckNod: -16 } },
  dash: { reachR: [-.35, 1.6, .75], aim: [-1, .1, .15], reachL: [-.35, 1.7, -.75], aimOff: [-1, .15, -.15], pose: { Lean: 58, ChestLean: 14, NeckNod: -22, HeadPitch: 24, HipR: -58, KneeR: 12, HipL: 66, KneeL: 74 } },
  tap: { reachR: [-1.1, 1.75, .55], aim: [-1, .1, .1], reachL: [.75, 1.5, -.5], aimOff: [.8, .6, -.2], pose: { Lean: 12, Twist: 38, ChestTwist: 26, HeadYaw: 62, NeckTwist: 24, HipR: -26, KneeR: 26, HipL: 58, KneeL: 60 } },
  limbo: { reachR: [-.15, 2.15, .75], aim: [.35, 1, .3], reachL: [-.2, 2.1, -.75], aimOff: [-.2, 1, -.3], pose: { Lean: -60, ChestLean: -12, NeckNod: 20, HipR: 40, KneeR: 72, HipL: 66, KneeL: 48, AnkleL: 14, HipOutR: 8, HipOutL: 8 } },
  coat: { reachR: [.15, 1.3, .95], aim: [.8, -.4, .2], reachL: [.15, 1.3, -.95], aimOff: [.8, -.4, -.2], pose: { HipR: 0, KneeR: 0, HipL: 0, KneeL: 0, NeckNod: 22 } },
  call: { reachR: [.2, 2.85, .95], aim: [.15, 1, .35], reachL: [.35, 1.35, -.7], aimOff: [.8, .5, -.2], pose: { Lean: -4, HeadYaw: 24, HipR: -6, KneeR: 6, HipL: 12, KneeL: 10 } },
  point: { reachR: [1.35, 1.95, .5], aim: [1, .08, 0], reachL: [1.3, 1.9, -.45], aimOff: [1, .08, 0], pose: { Lean: 34, ChestLean: 4, NeckNod: -18, HipR: -66, KneeR: 6, AnkleR: 20, HipL: 78, KneeL: 72 } },
  scoop: { reachR: [-.3, 1.1, .85], aim: [-.6, -.5, .4], reachL: [.75, 1.6, -.5], aimOff: [.7, .6, 0], pose: { Lean: 24, Twist: 26, HeadYaw: -26, HipR: -16, KneeR: 40, HipL: 40, KneeL: 50 } },
  fling: { reachR: [1.15, 2.5, .55], aim: [1, .45, .25], reachL: [-.95, 2.1, -.75], aimOff: [-1, .35, -.2], pose: { Lean: 20, Twist: -26, HeadYaw: 20, HipR: 4, KneeR: 10, HipL: -72, KneeL: 28, HipOutL: 10, NeckNod: -10 } },
  hop: { reachR: [.55, 3.05, .75], aim: [.3, 1, .4], reachL: [.55, 3.05, -.75], aimOff: [.3, 1, -.4], pose: { Lean: -8, ChestLean: -8, HipR: -58, KneeR: 62, HipL: 92, KneeL: 84, NeckNod: 10 }, onGround: false },
  bow: { reachR: [.75, 1.3, .1], aim: [.35, -.9, -.4], reachL: [-.55, 2.15, -.75], aimOff: [-.7, .8, -.3], pose: { Lean: 50, ChestLean: 14, NeckNod: 4, HipR: -22, KneeR: 28, HipL: 24, KneeL: 2, AnkleL: 14 } },
};
const cam = { yaw: 62, pitch: 13, dist: 8.2, look: [1.2, 1.35, 0] };
const pal = [['steel', C.steel], ['night cloth', C.night], ['soft violet', V], ['pale light', PALE], ['cut', GOLD]];
const sub = 'Small, quick and polite. The feet never stop, every cut comes in twos, and something violet is always half a second behind.';
const plain = { yaw: 90, pitch: 4, dist: 4.2, look: [0, 1.25, 0] };
const pair = (k, n = '', at = 0, s = 2, lean = 14) => { k.item('Burglar' + n, { at: [at - .62 * s / 2, .95, 0], rot: [0, 0, lean], scale: s }); k.item('Shy' + n, { at: [at + .62 * s / 2, .95, 0], rot: [0, 0, -lean], scale: s }); };

const sil = { silhouette: true, sky: '#e9e2f4', cam: { yaw: 80, pitch: 4, dist: 7.9, look: [.1, 1.7, 0] } };
const shape = (beat, cap, pose, more = {}, extra) => ({ ...sil, beat, cap, ...(more.cam ? { cam: { ...sil.cam, ...more.cam } } : {}), draw(k) { k.block([0, -.05, 0], [60, .1, 60], sil.sky); k.keeper({ ...D, ...pose, ...more.keeper }); extra && extra(k); } });
const four = [[1.6, -1.7], [4, -1.5], [4.6, 1.3], [2, 1.7]], kinds = ['Sproutling', 'Cinderhound', 'Mire Newt', 'Brambleback'];

export const boards = [{
  id: 'twin-daggers', title: 'Twin Daggers', sub: 'One from a burglar who has retired, one from a ghost who is too shy to say hello. ' + sub, palette: pal, cam,
  rows: [
    { title: 'The weapon', line: 'The burglar’s blade is cut like a key. The ghost’s blade hides its eyes.', facts: ['A dagger in each hand', 'Melee', 'Soft violet'], panels: [
      { beat: 'The pair', cap: 'A masked key and a bashful wisp. Same size, never the same shape.', cam: { ...plain, dist: 5.6, look: [0, 1.75, 0] }, sky: '#cfc4e6', draw(k) { k.ground('plank'); pair(k, '', 0, 2.1); } },
      { beat: 'The guards', cap: 'The mask peeps out. The little ghost will not look.', cam: { yaw: 80, pitch: 8, dist: 3.4, look: [0, 1.55, 0] }, sky: '#cfc4e6', draw(k) { k.ground('plank'); pair(k, '', 0, 2.1, 4); } },
      { beat: 'At rest', cap: 'Loose elbows, light heels, points up. Little Boo is hiding already.', cam: { yaw: 48, pitch: 9, dist: 6.2, look: [-.2, 1.5, .2] }, draw(k) { k.ground('grass'); k.keeper({ ...D, ...P.rest }); drawBoo(k, [-1.05, .75, .95], { yaw: 40, as: 'Boo hiding', scale: .9 }); } },
      { beat: 'Quick Cuts', cap: 'Left and right cross at the same spot: two small bops.', cam: { dist: 7, look: [1.2, 1.3, 0] }, draw(k) { k.ground('grass'); k.keeper({ ...D, ...P.cuts }); k.creature('Mire Newt', { at: [3, 0], tip: 8 }); cross(k, [2.15, 1.2, .3], .75); } },
    ] },
    { title: 'It grows with you', line: 'The same two friends, less shy each time.', facts: ['Level 1', 'Level 5', 'Level 10'], cam: { yaw: 76, pitch: 9, dist: 8.6, look: [1.5, 1.55, 0] }, panels: [
      { beat: 'Level 1', cap: 'Plain steel, three key teeth. One neat cross.', draw(k) { k.ground('grass'); pair(k, '', -1.7, 1.8); k.creature('Brambleback', { at: [1.7, 0], y: .2, tip: -10 }); k.keeper({ ...D, ...P.tap, at: [3.9, 0] }); cross(k, [2.7, 1.5, .5], .7); } },
      { beat: 'Level 5', cap: 'Brass lock plates and a line of light. An echo of the cross.', draw(k) { k.ground('grass'); pair(k, ' 5', -1.7, 1.8); k.creature('Brambleback', { at: [1.7, 0], y: .35, tip: -14 }); ghosts(k, [[4.7, -.3, .3]], P.tap); k.keeper({ main: 'Burglar 5', off: 'Shy 5', ...P.tap, at: [3.9, 0] }); cross(k, [2.35, 1.9, .3], .7, { c: '#c9b4f2', turn: 12 }); cross(k, [2.7, 1.5, .5], .95); } },
      { beat: 'Level 10', cap: 'Gold teeth, glowing wisps, and Little Boo joins in.', draw(k) { k.ground('grass'); pair(k, ' 10', -1.7, 1.8); k.glow([-1.7, 2, -.3], 1.5, V, .5); k.creature('Brambleback', { at: [1.7, 0], y: .55, tip: -20 }); ghosts(k, [[4.8, -.4, .42]], P.tap); k.keeper({ main: 'Burglar 10', off: 'Shy 10', ...P.tap, at: [3.9, 0] }); drawBoo(k, [1.5, 2.3, .4], { yaw: 40, as: 'Boo waving', scale: 1.05 }); cross(k, [2.35, 1.95, .2], .9, { c: '#c9b4f2', turn: 12 }); cross(k, [2.7, 1.5, .5], 1.25, { w: .38 }); k.motes({ at: [2.7, 1.6, .5], n: 14, r: 1.6, size: .16, c: [GOLD, PALE] }); } },
    ] },
    { title: 'Tell them apart', line: 'Six hits, six shapes.', cols: 6, height: 300, panels: [
      shape('Quick Cuts', 'A deep step, arms crossed.', P.cuts), shape('Behind You', 'A skid, reaching back.', P.tap), shape('Slip Away', 'Bent over backwards.', P.limbo),
      shape('Little Boo', 'One long line, and a small friend.', P.point, {}, k => drawBoo(k, [-1.15, 2, 0], { yaw: 0, scale: .9, arms: true })), shape('Button Toss', 'One foot, arms flung wide.', P.fling), shape('Burglar’s Dance', 'High in the air, knees up.', P.hop, { keeper: { y: .75 }, cam: { look: [.2, 2.45, 0] } }),
    ] },
  ] }, {
  id: 'twin-daggers-skills-1', title: 'Twin Daggers: skills 1', sub, palette: pal, cam,
  rows: [
    { title: 'Behind You', line: '“Run right through and tap it on the back!”', facts: ['Signature', 'Strip 6 × 2', 'Harm 24', 'Wait 6 s'], cam: { look: [3, 1.35, 0], dist: 8.8 }, panels: [
      { beat: 'Gather', ms: '0–140 ms', cap: 'Down low on the toes, one blade tucked behind.', cam: { look: [2.7, 1.2, 0], dist: 8.6 }, draw(k) { k.ground('grass'); k.strip({ length: 6, width: 2 }); k.keeper({ ...D, ...P.coil }); k.creature('Brambleback', { at: [3.2, 0] }); } },
      { beat: 'Release', ms: '140–260 ms', cap: 'Right through it goes, with fading copies behind.', draw(k) { k.ground('grass'); k.strip({ length: 6, width: 2 }); k.creature('Brambleback', { at: [3, 0] }); k.ribbon([[-.6, 1.5, 0], [2.5, 1.55, 0], [4.6, 1.6, 0]], 1, V, .5); ghosts(k, [[.1, 0, .35], [1.7, 0, .55]], P.dash); k.keeper({ ...D, ...P.dash, at: [4.9, 0] }); } },
      { beat: 'Hit', ms: '260 ms', cap: 'A skid, a look over the shoulder, and a tap from behind.', cam: { look: [3.6, 1.35, 0], dist: 7.6 }, draw(k) { k.ground('grass'); k.strip({ length: 6, width: 2 }); k.creature('Brambleback', { at: [2.7, 0], y: .35, tip: -14 }); k.keeper({ ...D, ...P.tap, at: [5.1, 0] }); cross(k, [3.85, 1.45, .6], 1, { w: .34 }); } },
      { beat: 'Leave', ms: '+1 s', cap: 'It looks round. There is nobody there, only a copy fading.', draw(k) { k.ground('grass'); const c = k.creature('Brambleback', { at: [3, 0], yaw: 0 }); k.label([c.top.x, c.top.y + .5, 0], '?'); ghosts(k, [[5.2, 0, .4]], P.tap); k.keeper({ ...D, ...P.rest, at: [.5, 1], yaw: -10 }); } },
    ] },
    { title: 'Slip Away', line: '“Slip out of your coat and let them hit that!”', facts: ['Level 2', 'Self, slides 4 blocks', 'Coat stands 3 s', 'Wait 10 s'], cam: { look: [.2, 1.45, 0], dist: 8.6 }, panels: [
      { beat: 'Gather', ms: '0–80 ms', cap: 'A big swing is coming. The shoulders drop.', draw(k) { k.ground('cobble'); k.creature('Drowned Gardener', { at: [2.7, 0], motion: 'attack', t: .3 }); k.keeper({ ...D, ...P.coil, at: [0, 0] }); } },
      { beat: 'Release', ms: '80–330 ms', cap: 'Bent over backwards, sliding out from under it.', draw(k) { k.ground('cobble'); k.creature('Drowned Gardener', { at: [2.7, 0], motion: 'attack', t: .5 }); coat(k, .4, 0, .5); k.keeper({ ...D, ...P.limbo, at: [-1.4, .1] }); for (const z of [-.35, .45]) k.ribbon([[1, .12, z], [0, .12, z], [-1, .12, z]], .3, COL.cream, .7); k.puff([.2, .3, .6], .5, COL.cream, .5); } },
      { beat: 'Hit', ms: '330 ms', cap: 'The blow lands on an empty coat of light.', draw(k) { k.ground('cobble'); k.creature('Drowned Gardener', { at: [2.5, 0], motion: 'attack', t: .7 }); coat(k, .3, 0, .85, { pose: { ...P.coat.pose, Lean: -20, Roll: -10 } }); k.keeper({ ...D, ...P.rest, at: [-2.6, .3] }); k.star([.9, 1.9, .5], .6, COL.cream); k.motes({ at: [.8, 1.9, .3], n: 12, r: .9, size: .2, c: [V, PALE], kind: 'cube' }); } },
      { beat: 'Leave', ms: '+3 s', cap: 'The coat droops, shrinks and goes out like a lamp.', draw(k) { k.ground('cobble'); const c = k.creature('Drowned Gardener', { at: [2.5, 0] }); k.label([c.top.x, c.top.y + .3, 0], '?'); coat(k, .1, 0, .6, { scale: .72, pose: { Lean: 26, ChestLean: 24, NeckNod: 24, HeadPitch: -20 }, reachR: undefined, reachL: undefined }); k.motes({ at: [.1, 1.9, 0], n: 12, r: .6, h: 1.8, size: .15, c: [V, PALE], kind: 'cube' }); k.keeper({ ...D, ...P.call, at: [-2.4, .3] }); } },
    ] },
    { title: 'Little Boo', line: '“Your shy friend copies every cut you make!”', facts: ['Level 4', 'Stays 5 s', 'Each copy: half harm, 0.4 s later', 'Wait 14 s'], time: 'night', cam: { look: [1.1, 1.5, .1], dist: 7.6 }, panels: [
      { beat: 'Gather', ms: '0–250 ms', cap: 'A soft whistle. Somebody small peeps out.', cam: { look: [0, 1.75, .1], dist: 7.2 }, draw(k) { k.ground('cobble'); lamp(k); drawBoo(k, [-1.15, .6, .75], { yaw: 30, as: 'Boo hiding', scale: 1.05 }); k.keeper({ ...D, ...P.call, pose: { ...P.call.pose, HeadYaw: 60, HeadPitch: -10 } }); } },
      { beat: 'Release', ms: 'your cut', cap: 'You cut. Little Boo watches how it is done.', draw(k) { k.ground('cobble'); lamp(k); drawBoo(k, [-1, 1.7, .9], { yaw: 15, scale: 1.05 }); k.keeper({ ...D, ...P.cuts }); k.creature('Drowned Gardener', { at: [3, 0] }); cross(k, [2.1, 1.45, .4], .7); } },
      { beat: 'Hit', ms: '+400 ms', cap: 'Then Boo does it too, half a beat late and very proud.', draw(k) { k.ground('cobble'); lamp(k); k.keeper({ ...D, ...P.point, at: [-.5, -.3] }); k.creature('Drowned Gardener', { at: [3.1, 0], tip: 12 }); drawBoo(k, [.35, 2.35, .4], { yaw: 12, scale: 1.15, arms: true, tilt: -12 }); cross(k, [2.35, 2, .7], .9, { c: '#c9b4f2', rim: C.deep }); } },
      { beat: 'Leave', ms: '+5 s', cap: 'A tiny wave, a blush, and Boo fades out.', cam: { look: [.6, 1.5, 0], dist: 6.4 }, draw(k) { k.ground('cobble'); lamp(k); k.keeper({ ...D, ...P.rest, at: [-.5, -.2], pose: { ...P.rest.pose, HeadYaw: 0 } }); drawBoo(k, [1.75, 1.4, .2], { yaw: 72, as: 'Boo waving', scale: 1.1, op: .7 }); k.motes({ at: [1.75, 2.3, .2], n: 10, r: .8, size: .13, c: [V, PALE] }); } },
    ] },
  ] }, {
  id: 'twin-daggers-skills-2', title: 'Twin Daggers: skills 2', sub, palette: pal, cam,
  rows: [
    { title: 'Button Toss', line: '“Throw down your buttons and watch them slip!”', facts: ['Level 6', 'Circle 3, up to 8 away', 'Harm 6, each enemy slips once', '5 s', 'Wait 12 s'], cam: { look: [2.6, 1.2, 0], dist: 9.4 }, panels: [
      { beat: 'Gather', ms: '0–200 ms', cap: 'A deep dig in the coat pocket. So many buttons.', cam: { look: [.3, 1.4, 0], dist: 6 }, draw(k) { k.ground('stone'); const a = k.keeper({ ...D, ...P.scoop }); for (const [i, p] of [[-.2, .35, .3], [.05, .55, .2], [-.4, .6, .1]].entries()) { const h = a.main.point(0); k.item(i ? 'Button' : 'Gold button', { at: [h.x + p[0], h.y + p[1], h.z + p[2]], rot: [50, i * 40, 30], scale: 1.1 }); } } },
      { beat: 'Release', ms: '200–320 ms', cap: 'A spin on one foot, and out they fly.', cam: { look: [3, 1.6, 0], dist: 9.8 }, draw(k) { k.ground('stone'); k.circle({ at: [4.6, 0, 0], r: 3 }); k.creature('Cinderhound', { at: [4.8, -.8] }); k.keeper({ ...D, ...P.fling, at: [-.3, 0] }); const g = k.rng(4); for (let i = 0; i < 14; i++) { const t = .2 + .75 * i / 14, z = (g() - .5) * 2.4 * t + .5 * (1 - t); k.item(i % 5 ? 'Button' : 'Gold button', { at: [.8 + 3.2 * t, 2.3 + 1.6 * Math.sin(t * 3) - 1.2 * t + g() * .4, z], rot: [g() * 180, g() * 180, 0], scale: 1.5 }); } } },
      { beat: 'Hit', ms: '500 ms', cap: 'Paws go everywhere. Down it sits with a bump.', cam: { look: [3.5, 1.2, 0], dist: 9.6 }, draw(k) { k.ground('stone'); k.circle({ at: [4.6, 0, 0], r: 3 }); scatter(k, 4.6, 0, 2.7, 26); const a = k.creature('Cinderhound', { at: [4.9, .7], y: .62, tip: 46 }), b = k.creature('Sproutling', { at: [5.6, -1.2], y: .5, tip: 48 }); k.star([5.7, .4, 1.4], .55); k.star([5.7, .4, -.6], .4); k.keeper({ ...D, ...P.fling, at: [0, 0] }); } },
      { beat: 'Leave', ms: '+5 s', cap: 'Dizzy stars. The buttons roll home to the pocket.', cam: { look: [2.8, 1.2, 0], dist: 8.8 }, draw(k) { k.ground('stone'); const c = k.creature('Cinderhound', { at: [5, .3], yaw: 200 }); dizzy(k, c); k.keeper({ ...D, ...P.rest, at: [0, 0] }); for (let i = 0; i < 7; i++) k.item(i % 3 ? 'Button' : 'Gold button', { at: [1 + i * .5, .25, .5 + (i % 2) * .5], rot: [90, 0, i * 30], scale: 1.4 }); k.arrow([4.2, .7, 1.2], [1.2, .9, .9], { bend: .5 }); } },
    ] },
    { title: 'Burglar’s Dance', line: '“Hop from one to the next, then take a bow!”', facts: ['Level 8', 'Up to 4 enemies within 8', 'Harm 14 each', 'Wait 18 s'], cam: { look: [2.2, 1.7, 0], dist: 10.6, pitch: 20 }, panels: [
      { beat: 'Gather', ms: '0–200 ms', cap: 'Count them: one, two, three, four.', draw(k) { k.ground('grass'); four.forEach(([x, z], i) => { const c = k.creature(kinds[i], { at: [x, z], yaw: 180 }); k.label([c.top.x, c.top.y + .35, c.top.z], String(i + 1)); }); k.keeper({ ...D, ...P.coil, at: [-1, 0] }); } },
      { beat: 'Release', ms: '200–900 ms', cap: 'Hop, tap, hop, tap: a copy is left on every head.', draw(k) { k.ground('grass'); four.forEach(([x, z], i) => k.creature(kinds[i], { at: [x, z] })); k.ribbon([[-1, 1, 0], [.2, 3, -1], [1.6, 2.2, -1.7]], .32, V, .8); k.ribbon([[1.6, 2.2, -1.7], [2.8, 3.5, -1.7], [4, 2.4, -1.5]], .32, V, .8); ghosts(k, [[-1, 0, .35]], P.coil); ghosts(k, [[1.6, -1.7, .55, 0, .9]], P.hop); k.keeper({ ...D, ...P.hop, at: [4, -1.5], y: 1.2, yaw: 20 }); cross(k, [1.7, 1.4, -1], .6); } },
      { beat: 'Hit', ms: '900 ms', cap: 'The last hop is the highest. Four crosses, one for each.', cam: { look: [2.6, 2.3, 0], dist: 10.6, pitch: 13 }, draw(k) { k.ground('grass'); four.forEach(([x, z], i) => { const c = k.creature(kinds[i], { at: [x, z], tip: i % 2 ? 10 : -10, y: .12 }); cross(k, [x + .1, c.mid.y + .3, z + .8], .62); }); k.ribbon([[4.7, 1.4, 1.3], [4.5, 3.4, 1.2], [3.3, 3.2, .6]], .35, V, .8); k.keeper({ ...D, ...P.hop, at: [2.7, .3], y: 1.5, yaw: 10 }); } },
      { beat: 'Leave', ms: '+1 s', cap: 'All four see stars. The burglar takes a deep bow.', cam: { look: [2.4, 1.3, 0], dist: 10.2, pitch: 14 }, draw(k) { k.ground('grass'); four.forEach(([x, z], i) => dizzy(k, k.creature(kinds[i], { at: [x + 1, z], tip: 0 }), 3)); k.keeper({ ...D, ...P.bow, at: [-.7, .6], yaw: -18 }); } },
    ] },
    { title: 'Mastery: The Whole Gang', line: '“Everyone you left behind comes back for the bow!”', facts: ['Level 10', 'Burglar’s Dance made grand', 'All four taps ring once more'], cols: 2, height: 560, time: 'night', panels: [
      { beat: 'Hit', ms: '900 ms', cap: 'The four copies stay and leap together, and Little Boo leaps too.', cam: { yaw: 78, look: [2.7, 2.35, 0], dist: 11.2, pitch: 9 }, draw(k) { k.ground('grass'); lamp(k); [[-1.6, .3], [.5, -1.6], [4.8, -1.6], [6.7, .3]].forEach(([x, z], i) => { const c = k.creature(kinds[i], { at: [x, z], yaw: i < 2 ? 180 : 0, tip: i % 2 ? 8 : -8, y: .1 }); ghosts(k, [[x, z - .5, .66, i < 2 ? 0 : 180, 1.35 + (i % 3 ? .7 : 0)]], P.hop); cross(k, [x, c.mid.y + .25, z + 1], .75, { w: .32 }); }); k.glow([2.8, 2.6, -1], 2.4, V, .6); k.keeper({ main: 'Burglar 10', off: 'Shy 10', ...P.hop, at: [2.8, 1], y: 1.1, yaw: 15 }); drawBoo(k, [1.1, 1, 2], { yaw: 60, as: 'Boo loud', scale: 1, arms: true }); k.motes({ at: [2.8, 3, 0], n: 18, r: 3.4, size: .15, c: [GOLD, PALE] }); } },
      { beat: 'Leave', ms: '+1.2 s', cap: 'Everybody bows, all in a row. Boo peeps to see if you clapped.', cam: { yaw: 90, look: [0, 1.5, 0], dist: 9, pitch: 7 }, draw(k) { k.ground('grass'); lamp(k); ghosts(k, [[-3.7, -.9, .5, 8], [-2, -.5, .66, 8], [1.8, -.5, .66, 8], [3.5, -.9, .5, 8]], P.bow); k.keeper({ main: 'Burglar 10', off: 'Shy 10', ...P.bow, at: [-.2, .3], yaw: 8 }); drawBoo(k, [1.35, .55, 1.6], { yaw: 80, as: 'Boo hiding', scale: 1 }); k.motes({ at: [0, 2.6, 0], n: 26, r: 4, h: 1.8, size: .15, c: [GOLD, PALE] }); } },
    ] },
  ] }, {
  id: 'twin-daggers-twists', title: 'Twin Daggers: Twists', sub: 'At levels 3, 5, 7 and 9 you pick one of two. Each changes what the skill does, and neither is the right one.', palette: pal, cam,
  rows: [
    { title: 'Level 3: Behind You', line: 'Leave a mark for a friend, or run back again.', facts: ['Calling Card', 'or', 'One More Thing'], cam: { look: [2.8, 1.4, 0], dist: 8.4 }, panels: [
      { beat: 'Calling Card', cap: 'Your tap sticks. The cross floats over its head for 4 s.', draw(k) { k.ground('grass'); const c = k.creature('Brambleback', { at: [2.6, 0] }); k.keeper({ ...D, ...P.tap, at: [4.9, 0] }); cross(k, [c.top.x, c.top.y + .75, 0], .55); k.circle({ at: [2.6, 0, 0], r: 1.2 }); } },
      { cap: 'The next friend to hit it sets the cross off: pop!', draw(k) { k.ground('grass'); k.creature('Brambleback', { at: [3.2, 0], y: .5, tip: 16 }); k.keeper({ model: 'Ironbound', main: 'Arming sword', at: [.5, 0], reachR: [1.1, 1.6, .2], aim: [1, .05, 0], pose: { Lean: 24, HipR: -34, KneeR: 14, HipL: 48, KneeL: 46 } }); cross(k, [2.9, 1.7, .7], 1.25, { w: .4 }); k.motes({ at: [2.9, 1.7, .7], n: 12, r: 1.4, size: .2, c: [GOLD, PALE], kind: 'cube' }); k.keeper({ ...D, ...P.rest, at: [5.7, -.6], yaw: 180 }); } },
      { beat: 'One More Thing', cap: 'Press it again within 2 s and you run back through.', draw(k) { k.ground('grass'); k.creature('Brambleback', { at: [2.9, 0] }); ghosts(k, [[5.6, 0, .4, 180], [4.2, 0, .55, 180]], P.dash); k.keeper({ ...D, ...P.dash, at: [.7, 0], yaw: 180 }); k.ribbon([[5.8, 1.5, 0], [3.5, 1.5, 0], [1.2, 1.5, 0]], .9, V, .5); k.arrow([5, 3, 0], [1, 3, 0], { bend: .5 }); } },
      { cap: 'Two taps, one each side. It has no idea where to look.', draw(k) { k.ground('grass'); const c = k.creature('Brambleback', { at: [3, 0], y: .3 }); ghosts(k, [[5.2, 0, .55]], P.tap); k.keeper({ ...D, ...P.tap, at: [.7, 0], yaw: 180 }); cross(k, [1.95, 1.4, .5], .7); cross(k, [4.05, 1.4, .5], .7, { c: '#c9b4f2' }); k.label([c.top.x, c.top.y + .5, 0], '??'); } },
    ] },
    { title: 'Level 5: Slip Away', line: 'A coat full of moths, or a coat to come back to.', facts: ['Moth Coat', 'or', 'Forgot My Hat'], cam: { look: [.7, 1.55, 0], dist: 9 }, panels: [
      { beat: 'Moth Coat', cap: 'Hit the empty coat, and out fly the moths.', draw(k) { k.ground('cobble'); k.creature('Drowned Gardener', { at: [2.6, 0], motion: 'attack', t: .7 }); coat(k, .4, 0, .7, { pose: { ...P.coat.pose, Lean: -14 } }); moths(k, [.8, 2, .3], 9, 1.1); k.keeper({ ...D, ...P.rest, at: [-2.5, .3] }); } },
      { cap: 'A cloud of soft light. Enemies near it cannot aim for 2 s.', draw(k) { k.ground('cobble'); k.circle({ at: [2, 0, 0], r: 2.5 }); k.creature('Drowned Gardener', { at: [2.6, 0], yaw: 120, tip: -8 }); moths(k, [2.3, 1.8, .4], 22, 2); k.keeper({ ...D, ...P.point, at: [-2, .3] }); } },
      { beat: 'Forgot My Hat', cap: 'The coat waits where you left it. Press again...', draw(k) { k.ground('cobble'); coat(k, -1.8, 0, .72); k.creature('Mire Newt', { at: [4.6, 0], yaw: 180 }); k.keeper({ ...D, ...P.cuts, at: [1.9, 0] }); k.circle({ at: [-1.8, 0, 0], r: .9 }); k.arrow([1.4, 3.1, 0], [-1.6, 3.3, 0], { bend: .8 }); } },
      { cap: '...and you are back inside it, hat and all.', draw(k) { k.ground('cobble'); k.creature('Mire Newt', { at: [4.6, 0], yaw: 180, motion: 'attack', t: .5 }); ghosts(k, [[1.9, 0, .35]], P.cuts); k.ribbon([[1.9, 1.6, 0], [.3, 2.2, 0], [-1.4, 1.7, 0]], .6, V, .6); k.glow([-1.8, 1.7, -.4], 1.7, V, .9); k.keeper({ ...D, ...P.hop, at: [-1.8, 0], y: .2 }); k.motes({ at: [-1.8, 1.8, .3], n: 12, r: 1.4, size: .18, c: [V, PALE], kind: 'cube' }); } },
    ] },
    { title: 'Level 7: Little Boo', line: 'Brave for one second, or a helper for a friend.', facts: ['Boo!', 'or', 'Hold My Hand'], time: 'night', cam: { look: [1.7, 1.6, 0], dist: 8.6 }, panels: [
      { beat: 'Boo!', cap: 'Before it goes, Little Boo takes a very deep breath...', draw(k) { k.ground('cobble'); lamp(k); k.keeper({ ...D, ...P.rest, at: [-.8, -.3] }); drawBoo(k, [1.3, 1, .5], { yaw: 20, as: 'Boo hiding', scale: 1.4 }); k.creature('Drowned Gardener', { at: [3.7, 0] }); } },
      { cap: '...“Boo!” Enemies close by hop round and run for 2 s.', draw(k) { k.ground('cobble'); lamp(k); k.circle({ at: [1.3, 0, .2], r: 3 }); k.keeper({ ...D, ...P.rest, at: [-1, -.5] }); drawBoo(k, [1.3, 1.1, .5], { yaw: 35, as: 'Boo loud', scale: 1.9 }); k.creature('Drowned Gardener', { at: [3.9, -.4], yaw: 10, y: .45, tip: -14 }); k.label([2.4, 3.6, .5], 'Boo!'); for (const a of [-50, -20, 10]) { const r = a * Math.PI / 180; k.ribbon([[2.4, 1.9 + a / 60, .4], [3.3, 1.9 + a / 28, .4 + r * .2]], .16, PALE, .95, { core: false }); } } },
      { beat: 'Hold My Hand', cap: 'Point at a friend, and Boo goes to them instead.', draw(k) { k.ground('cobble'); lamp(k); k.keeper({ ...D, ...P.point, at: [-1.4, -.4] }); drawBoo(k, [1.2, 1.4, .3], { yaw: 0, scale: 1.1 }); k.ribbon([[-.2, 2.2, 0], [.4, 2.4, .2], [1, 2, .3]], .3, V, .7); k.keeper({ model: 'Ironbound', main: 'Arming sword', off: 'Keep shield', at: [3.6, 0], yaw: 180, reachR: [.6, 1.4, .6], aim: [.6, .8, .1] }); } },
      { cap: 'Now it copies them: a big friend with a tiny echo.', draw(k) { k.ground('cobble'); lamp(k); k.keeper({ model: 'Ironbound', main: 'Arming sword', at: [.2, -.4], reachR: [1.1, 1.6, .2], aim: [1, .05, 0], pose: { Lean: 24, HipR: -34, KneeR: 14, HipL: 48, KneeL: 46 } }); drawBoo(k, [.5, 2.75, .2], { yaw: 12, scale: 1, arms: true, tilt: -12 }); k.creature('Drowned Gardener', { at: [3.4, 0], y: .3, tip: 12 }); cross(k, [2.6, 1.9, .8], .85, { c: '#c9b4f2', rim: C.deep }); } },
    ] },
    { title: 'Level 9: Button Toss', line: 'Sew the enemies together, or treat your friends.', facts: ['Needle and Thread', 'or', 'Lucky Button'], cam: { look: [2.5, 1.2, 0], dist: 9.6, pitch: 18 }, panels: [
      { beat: 'Needle and Thread', cap: 'A bright thread runs from button to button...', draw(k) { k.ground('stone'); k.circle({ at: [3.6, 0, 0], r: 3 }); scatter(k, 3.6, 0, 2.6, 14); k.creature('Mire Newt', { at: [4.9, -1.3] }); k.creature('Sproutling', { at: [4.7, 1.4] }); thread(k, 1); k.keeper({ ...D, ...P.fling, at: [-.9, 0] }); } },
      { cap: '...then pulls tight, and sews them up for 2 s.', draw(k) { k.ground('stone'); k.circle({ at: [3.6, 0, 0], r: 3 }); const a = k.creature('Mire Newt', { at: [3.9, -.5], yaw: 200, tip: 8 }); k.creature('Sproutling', { at: [3.2, .5], tip: -8 }); for (const [y, r] of [[.35, 1.15], [.7, 1.2], [1.05, 1.1]]) hoop(k, [3.5, y, 0], r); k.item('Gold button', { at: [3.95, 1, 1.15], rot: [90, 0, 0], scale: 2 }); const q = k.keeper({ ...D, at: [-.6, 0], reachR: [-.3, 1.95, .8], aim: [-.6, .7, 0], reachL: [-.15, 1.7, -.6], aimOff: [-.4, .9, 0], pose: { Lean: -20, HipR: -4, KneeR: 40, HipL: 46, KneeL: 20 } }); const h = q.main.point(0); k.ribbon([h, [1.1, 1.35, .6], [2.5, .8, .4]], .1, GOLD, 1, { taper: false }); } },
      { beat: 'Lucky Button', cap: 'Four of the buttons are gold, and enemies never notice them.', draw(k) { k.ground('stone'); k.circle({ at: [3.6, 0, 0], r: 3 }); scatter(k, 3.6, 0, 2.6, 16, 3, 0); for (const [x, z] of [[2.2, 1.3], [3.7, 1.8], [2.4, -1], [4.9, .6]]) { k.item('Gold button', { at: [x, .5, z], rot: [70, 0, 20], scale: 2.4 }); k.glow([x, .55, z], .55, GOLD, .8); } k.creature('Mire Newt', { at: [4.9, -1.2], y: .5, tip: -40 }); k.keeper({ ...D, ...P.fling, at: [-.7, 0] }); } },
      { cap: 'A friend who picks one up gets quick feet for 3 s.', draw(k) { k.ground('stone'); scatter(k, 4.2, 0, 2, 9); k.keeper({ model: 'Emberforged', at: [2.4, .3], reachR: [1.15, 2.2, .3], pose: { Lean: 24, HipR: -52, KneeR: 40, HipL: 60, KneeL: 56, NeckNod: -8 }, reachL: [-.5, 1.6, -.8] }); k.item('Gold button', { at: [3.85, 2.3, .6], rot: [80, 0, 10], scale: 1.8 }); k.glow([3.85, 2.3, .4], .8, GOLD, .9); for (const [y, z] of [[1, .6], [1.7, .2], [2.4, .5]]) k.ribbon([[-1, y, z], [.5, y + .05, z], [1.8, y, z]], .26, GOLD, .85); k.keeper({ ...D, ...P.call, at: [-1.6, -1] }); } },
    ] },
  ] }];

function moths(k, p, n, r) { const g = k.rng(9), L = []; for (let i = 0; i < n; i++) { const a = g() * 6.28, d = r * Math.sqrt(g()), x = p[0] + d * Math.cos(a), y = p[1] + (g() - .4) * r * 1.3, z = p[2] + d * Math.sin(a) * .7, s = .16 + g() * .12, f = .5 + g() * .4; for (const q of [1, -1]) L.push({ p: [x + q * s * .55, y + s * .3, z], s: [s, s * 1.2, .03], c: i % 3 ? PALE : GOLD, glow: true, rot: [0, q * f, q * .4] }); L.push({ p: [x, y, z], s: [.05, s, .05], c: C.deep }); } k.cubes(L); k.glow(p, r * .9, V, .5); }
function thread(k) { const Z = [[1.2, .9], [2.4, -1.6], [3.3, 1.9], [4.6, -2], [5.2, 1.7], [6, -.4]]; for (let i = 1; i < Z.length; i++) k.beam([Z[i - 1][0], .22, Z[i - 1][1]], [Z[i][0], .22, Z[i][1]], .16, GOLD, 1); }
function hoop(k, p, r) { k.ribbon([...Array(17)].map((_, i) => { const a = i / 16 * 6.283; return [p[0] + r * Math.cos(a), p[1] + .08 * Math.sin(a * 3), p[2] + r * Math.sin(a)]; }), .16, GOLD, 1, { taper: false }); }
