// The storyboard kit: draws the game's own keepers, held things and creatures in poses written with the
// game's joint names, with effects made as the game makes them (cubes, soft sprites, ribbons, ground shapes).
// Units are blocks (0.5 m). A body faces +X, up is +Y, its right is +Z, as in internal/rig.
import * as THREE from 'three';
export { THREE };
export const COL = { gold:'#E6B84C', cream:'#FFF4DC', deepgold:'#D9A441', sky:'#58C4FF', ember:'#FF8A24', vine:'#6FB84A', violet:'#9A86C8',
  steel:'#DDE6EE', ice:'#E8F4F2', frost:'#BFD8D4', storm:'#E9DDFF', stone:'#8C8A86', wood:'#784E2C', wooddark:'#583820', brass:'#C49E48', ink:'#14110F' };
const lin = h => new THREE.Color(h);
const rad = d => d * Math.PI / 180;
export const rng = (seed = 1) => () => { seed |= 0; seed = seed + 0x6D2B79F5 | 0; let t = Math.imul(seed ^ seed >>> 15, 1 | seed); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; };
const hash = (x, y, s = 0) => { let n = (Math.imul(x | 0, 374761393) + Math.imul(y | 0, 668265263) + Math.imul(s | 0, 2246822519)) | 0; n = Math.imul(n ^ (n >>> 13), 1274126177); n ^= n >>> 16; return (n & 0xffffff) / 16777216; };
const V = p => p.isVector3 ? p.clone() : new THREE.Vector3(...p);

/* ---- assets ---- */
let A, CLIPS;
const b64 = (s, T) => { const r = atob(s), u = new Uint8Array(r.length); for (let i = 0; i < r.length; i++) u[i] = r.charCodeAt(i); return T === Uint8Array ? u : new T(u.buffer); };
const litMat = new THREE.MeshLambertMaterial({ vertexColors: true }), glowMat = new THREE.MeshBasicMaterial({ vertexColors: true });
function geoms(part) { // a lit and a glowing geometry
  if (part.geo) return part.geo;
  const pos = b64(part.pos, Float32Array), nrm = b64(part.nrm, Float32Array), col = b64(part.col, Uint8Array), out = [[], []];
  const c = new THREE.Color();
  for (let i = 0; i < pos.length / 3; i++) out[col[i * 4 + 3] === 0 ? 1 : 0].push(i);
  return part.geo = out.map(ix => { if (!ix.length) return null; const g = new THREE.BufferGeometry(), P = new Float32Array(ix.length * 3), N = P.slice(), C = P.slice();
    ix.forEach((i, j) => { for (let k = 0; k < 3; k++) { P[j * 3 + k] = pos[i * 3 + k]; N[j * 3 + k] = nrm[i * 3 + k]; } c.setRGB(col[i * 4] / 255, col[i * 4 + 1] / 255, col[i * 4 + 2] / 255, THREE.SRGBColorSpace); C[j * 3] = c.r; C[j * 3 + 1] = c.g; C[j * 3 + 2] = c.b; });
    g.setAttribute('position', new THREE.BufferAttribute(P, 3)); g.setAttribute('normal', new THREE.BufferAttribute(N, 3)); g.setAttribute('color', new THREE.BufferAttribute(C, 3)); return g; });
}
export async function load() { A = await (await fetch('assets.json')).json(); CLIPS = await (await fetch('clips.json')).json(); }
const named = (list, name) => { const t = list.find(x => x.name.toLowerCase() === name.toLowerCase()); if (!t) throw new Error(`no "${name}"; there are: ${list.map(x => x.name).join(', ')}`); return t; };

/* ---- the rig, as internal/rig and internal/pose/bones.go ---- */
const M4 = a => new THREE.Matrix4().set(a[0], a[1], a[2], a[9], a[3], a[4], a[5], a[10], a[6], a[7], a[8], a[11], 0, 0, 0, 1);
const turn = (ax, a) => { const s = Math.sin(a), c = Math.cos(a); return M4(ax === 'P' ? [c, -s, 0, s, c, 0, 0, 0, 1, 0, 0, 0] : ax === 'T' ? [1, 0, 0, 0, c, -s, 0, s, c, 0, 0, 0] : [c, 0, -s, 0, 1, 0, s, 0, c, 0, 0, 0]); };
const JOINTS = 'Twist Lean Roll ChestTwist ChestLean ChestRoll HipTwist NeckTwist NeckNod HeadYaw HeadPitch ShoulderUpR ShoulderFwdR ArmR ArmOutR ElbowR ForearmRoll WristBend WristSide WristRoll Wrist GripTwistR BladeEdgeR AutoBendOff ShoulderUpL ShoulderFwdL ArmL ArmOutL ElbowL ForearmRollL WristBendL WristSideL WristRollL GripL GripTwistL HipR HipOutR KneeR AnkleR ToeR HipL HipOutL KneeL AnkleL ToeL Tumble Hips'.split(' ');
function stance(j) {
  const d = n => rad(j[n] || 0), s = {};
  s.pelvis = [['Y', d('HipTwist')]]; s.torso = [['P', -d('Lean')], ['T', d('Roll')], ['Y', d('Twist')]];
  s.chest = [['P', -d('ChestLean')], ['T', d('ChestRoll')], ['Y', d('ChestTwist')]];
  s.neck = [['Y', d('NeckTwist')], ['P', -d('NeckNod')]]; s.head = [['Y', d('HeadYaw')], ['P', d('HeadPitch')]];
  for (const [S, l, q] of [['R', '_r', 1], ['L', '_l', -1]]) { const fr = S === 'R' ? '' : 'L';
    s['thigh' + l] = [['T', -q * d('HipOut' + S)], ['P', d('Hip' + S)]]; s['shin' + l] = [['P', -d('Knee' + S)]];
    s['shoulder' + l] = [['T', -q * d('ShoulderUp' + S)], ['Y', -q * d('ShoulderFwd' + S)]]; s['upper_arm' + l] = [['T', -q * d('ArmOut' + S)], ['P', d('Arm' + S)]];
    s['forearm' + l] = [['P', d('Elbow' + S)], ['Y', q * d('ForearmRoll' + fr)]]; s['hand' + l] = [['Y', q * d('WristRoll' + fr)], ['P', d('WristBend' + fr)], ['T', -q * d('WristSide' + fr)]];
    s['foot' + l] = [['P', d('Ankle' + S)]]; s['toe' + l] = [['P', d('Toe' + S)]]; }
  const give = .8 * Math.max(0, d('ElbowR') - .35) * (1 - Math.min(1, Math.max(0, j.AutoBendOff || 0)));
  s.grip_r = [['P', d('Wrist') - give], ['Y', d('GripTwistR')]]; s.grip_l = [['P', d('GripL')], ['Y', -d('GripTwistL')]];
  return s;
}
export function clipPose(name, ms) { // the joints of a built-in clip at a time, on top of nothing
  const c = CLIPS[name]; if (!c) throw new Error(`no clip "${name}"; there are: ${Object.keys(CLIPS).join(', ')}`);
  const K = c.keys; let i = 0; while (i < K.length - 2 && K[i + 1].ms <= ms) i++; const a = K[i], b = K[Math.min(i + 1, K.length - 1)];
  const t = b.ms === a.ms ? 0 : Math.min(1, Math.max(0, (ms - a.ms) / (b.ms - a.ms))), out = {};
  return { a: a.joints, b: b.joints, t };
}
const lay = (base, clip) => { const o = { ...base }; if (!clip) return o; const { a, b, t } = clip;
  for (const n of new Set([...Object.keys(a), ...Object.keys(b)])) { const u = base[n] || 0, x = n in a ? a[n] : u, y = n in b ? b[n] : u; o[n] = x + (y - x) * t; } return o; };

/* ---- sculpting ---- */
const shapes = new Map();
export function sculpt(name, o) { // o: {size (blocks a voxel, 1/16 or 1/32), slot:'main hand'|'off hand', alone, hold:'weapon'|'shield', build(g)}
  // In build, coordinates are voxels from the grip: x forwards, y up the weapon, z to the right. Boxes are inclusive of a and exclusive of b.
  const cells = new Map(), key = (x, y, z) => x + ',' + y + ',' + z, r = rng(7);
  const g = { set: (x, y, z, c, glow) => c ? cells.set(key(x | 0, y | 0, z | 0), [x | 0, y | 0, z | 0, c, glow]) : cells.delete(key(x | 0, y | 0, z | 0)),
    box: (x0, y0, z0, x1, y1, z1, c, glow) => { for (let x = Math.round(x0); x < Math.round(x1); x++) for (let y = Math.round(y0); y < Math.round(y1); y++) for (let z = Math.round(z0); z < Math.round(z1); z++) g.set(x, y, z, typeof c === 'function' ? c(x, y, z) : c, glow); },
    ball: (cx, cy, cz, rx, ry, rz, c, glow) => { for (let x = Math.floor(cx - rx); x <= cx + rx; x++) for (let y = Math.floor(cy - ry); y <= cy + ry; y++) for (let z = Math.floor(cz - rz); z <= cz + rz; z++) if (((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 + ((z - cz) / rz) ** 2 <= 1) g.set(x, y, z, typeof c === 'function' ? c(x, y, z) : c, glow); },
    has: (x, y, z) => cells.has(key(x, y, z)) };
  o.build(g);
  const s = o.size || 1 / 16, P = [[], []], N = [[], []], C = [[], []], col = new THREE.Color(), solid = (x, y, z) => cells.has(key(x, y, z)) ? 1 : 0;
  const F = [[1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1]], lo = [1e9, 1e9, 1e9], hi = [-1e9, -1e9, -1e9];
  for (const [x, y, z, c, glow] of cells.values()) { [x, y, z].forEach((v, i) => { lo[i] = Math.min(lo[i], v * s); hi[i] = Math.max(hi[i], (v + 1) * s); });
    const tone = .93 + .12 * hash(x * 7 + z * 13, y * 5 + z, 3);
    for (const f of F) { if (solid(x + f[0], y + f[1], z + f[2])) continue; const ax = f.findIndex(v => v), u = (ax + 1) % 3, w = (ax + 2) % 3, q = glow ? 1 : 0;
      const cs = [[0, 0], [1, 0], [1, 1], [0, 1]]; if (f[ax] < 0) cs.reverse();
      const vs = cs.map(([a, b]) => { const p = [x, y, z]; p[ax] += f[ax] > 0 ? 1 : 0; p[u] += a; p[w] += b;
        const at = [x + f[0], y + f[1], z + f[2]], e = at.slice(), h = at.slice(), i = at.slice(); e[u] += a * 2 - 1; h[w] += b * 2 - 1; i[u] += a * 2 - 1; i[w] += b * 2 - 1;
        const n1 = solid(...e), n2 = solid(...h), ao = n1 && n2 ? 3 : n1 + n2 + solid(...i); return [p.map(v => v * s), glow ? 1 : tone * [1, .85, .72, .6][ao]]; });
      for (const i of [0, 1, 2, 0, 2, 3]) { P[q].push(...vs[i][0]); N[q].push(...f); col.set(c).multiplyScalar(vs[i][1]); C[q].push(col.r, col.g, col.b); } } }
  const geo = P.map((p, q) => { if (!p.length) return null; const b = new THREE.BufferGeometry(); b.setAttribute('position', new THREE.Float32BufferAttribute(p, 3)); b.setAttribute('normal', new THREE.Float32BufferAttribute(N[q], 3)); b.setAttribute('color', new THREE.Float32BufferAttribute(C[q], 3)); return b; });
  const thing = { name, slot: o.slot || 'main hand', lo, hi, parts: [{ bone: 0, geo }], at: o.hold === 'shield' ? [1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 3 / 16, -3.5 / 16] : [0, 1, 0, -1, 0, 0, 0, 0, 1, 0, 0, 0] };
  shapes.set(name.toLowerCase(), thing); return name;
}
const itemOf = n => shapes.get(n.toLowerCase()) || named(A.items, n);

/* ---- sprites and ground pictures ---- */
const cv = (w, h, f) => { const c = document.createElement('canvas'); c.width = w; c.height = h; f(c.getContext('2d'), w, h); const t = new THREE.CanvasTexture(c); t.colorSpace = THREE.SRGBColorSpace; return t; };
const T = {};
const sprite = n => T[n] || (T[n] = cv(64, 64, g => {
  if (n === 'soft') { const r = g.createRadialGradient(32, 32, 0, 32, 32, 32); r.addColorStop(0, 'rgba(255,255,255,1)'); r.addColorStop(.35, 'rgba(255,255,255,.45)'); r.addColorStop(1, 'rgba(255,255,255,0)'); g.fillStyle = r; g.fillRect(0, 0, 64, 64); }
  if (n === 'puff') { for (let i = 0; i < 9; i++) { const x = 18 + 28 * hash(i, 1), y = 18 + 28 * hash(i, 2), r = g.createRadialGradient(x, y, 0, x, y, 17); r.addColorStop(0, 'rgba(255,255,255,.55)'); r.addColorStop(1, 'rgba(255,255,255,0)'); g.fillStyle = r; g.fillRect(0, 0, 64, 64); } }
  if (n === 'spark') { g.fillStyle = '#fff'; g.beginPath(); for (let i = 0; i < 8; i++) { const r = i % 2 ? 6 : 31, a = i * Math.PI / 4; g.lineTo(32 + r * Math.cos(a), 32 + r * Math.sin(a)); } g.fill(); }
  if (n === 'flame') { const r = g.createLinearGradient(0, 64, 0, 0); r.addColorStop(0, 'rgba(255,255,255,1)'); r.addColorStop(.6, 'rgba(255,255,255,.85)'); r.addColorStop(1, 'rgba(255,255,255,.1)'); g.fillStyle = r; g.beginPath(); g.moveTo(32, 0); g.bezierCurveTo(38, 20, 56, 32, 50, 50); g.bezierCurveTo(46, 62, 18, 62, 14, 50); g.bezierCurveTo(8, 32, 28, 24, 32, 0); g.fill(); }
  if (n === 'plus') { g.fillStyle = '#fff'; g.fillRect(24, 6, 16, 52); g.fillRect(6, 24, 52, 16); }
}));
const GROUND = { grass: ['#5c9a40', '#528d38', '#68a94a'], stone: ['#6e6c69', '#62605e', '#7a7874'], sand: ['#d6bf83', '#c9b176', '#e0ca90'], dirt: ['#6b4a2e', '#5f4128', '#785535'], snow: ['#e6ecef', '#d8e2e7', '#f2f6f7'], plank: ['#8a6238', '#7c5730', '#976d41'], ice: ['#cfe3e4', '#bfd8da', '#dceded'], water: ['#3d7fa6', '#37769c', '#4789b0'], mud: ['#5a4632', '#4f3d2b', '#66503a'], cobble: ['#8b867d', '#7b766e', '#98938a'] };
const groundTex = n => T['g' + n] || (T['g' + n] = (() => { const t = cv(128, 128, g => { const c = GROUND[n]; for (let y = 0; y < 32; y++) for (let x = 0; x < 32; x++) { let k = hash(x, y, 5); let q = k < .3 ? c[1] : k > .75 ? c[2] : c[0];
  if (n === 'stone' || n === 'cobble') { const r = y >> 3, off = (r % 2) * 4, cell = ((x + off) >> 3); q = (y % 8 === 0 || (x + off) % 8 === 0) ? '#4b4947' : c[Math.floor(hash(cell, r, 9) * 3)]; } if (n === 'plank') q = y % 8 === 7 ? '#50361c' : c[Math.floor(hash(x >> 1, y >> 3, 4) * 3)];
  g.fillStyle = q; g.fillRect(x * 4, y * 4, 4, 4); } }); t.wrapS = t.wrapT = THREE.RepeatWrapping; t.magFilter = THREE.NearestFilter; t.anisotropy = 8; return t; })());
export const materials = GROUND;

/* ---- one panel ---- */
export function panel(o = {}) {
  const sc = new THREE.Scene(), night = o.time === 'night', dusk = o.time === 'dusk', cave = o.time === 'cave', labels = [];
  const sky = o.sky || (night ? '#1c2740' : dusk ? '#e2a27c' : cave ? '#1b1a1e' : '#8fc3ee');
  sc.background = lin(sky); sc.fog = new THREE.Fog(lin(sky), 26, 70);
  const hemi = new THREE.HemisphereLight(night ? 0x7d93c8 : cave ? 0x8a87a0 : dusk ? 0xffd9bd : 0xe8f3ff, night ? 0x2a3040 : cave ? 0x2e2b30 : 0x8a7a5c, night ? 1.15 : cave ? 1.3 : 1.75); sc.add(hemi);
  const sun = new THREE.DirectionalLight(night ? 0xa9c0ff : dusk ? 0xffb27a : cave ? 0xb9b4d8 : 0xfff2d8, night ? .7 : cave ? .8 : 2.1); sun.position.set(-9, 16, 11); sun.castShadow = true; sun.shadow.mapSize.set(2048, 2048); sun.shadow.bias = -.0004; sun.shadow.normalBias = .02; sun.shadow.radius = 2;
  Object.assign(sun.shadow.camera, { left: -16, right: 16, top: 16, bottom: -16, near: 1, far: 60 }); sc.add(sun, sun.target);
  const add = m => { sc.add(m); return m; };
  const k = { scene: sc, THREE, COL, rng, labels, poses: [], time: o.time || 'day' };
  const boxGeo = new THREE.BoxGeometry(1, 1, 1);

  k.ground = (kind = 'grass', { cover = kind === 'grass', y = 0, size = 90 } = {}) => { const t = groundTex(kind).clone(); t.repeat.set(size / 2, size / 2); t.needsUpdate = true;
    const m = add(new THREE.Mesh(new THREE.PlaneGeometry(size, size), new THREE.MeshLambertMaterial({ map: t }))); m.rotation.x = -Math.PI / 2; m.position.y = y; m.receiveShadow = true;
    if (cover) { const r = rng(11), n = 700, im = new THREE.InstancedMesh(boxGeo, new THREE.MeshLambertMaterial(), n), d = new THREE.Object3D(), c = new THREE.Color(), pal = ['#5da33c', '#71b648', '#4c8d31', '#71b648', '#5da33c', '#f2d25a', '#f4f1e6'];
      for (let i = 0; i < n; i++) { const p = pal[Math.floor(r() * pal.length)], h = .1 + r() * .22; d.position.set((r() - .5) * 40, y + h / 2, (r() - .5) * 40); d.scale.set(.0625, h, .0625); d.updateMatrix(); im.setMatrixAt(i, d.matrix); im.setColorAt(i, c.set(p)); } im.castShadow = false; im.receiveShadow = true; add(im); } return m; };
  // A block of any size. kind is a ground kind or a hex colour.
  k.block = (p, s, kind = 'stone', { rot = 0, opacity = 1, glow = false } = {}) => { let mat; if (kind[0] === '#') mat = glow ? new THREE.MeshBasicMaterial({ color: kind }) : new THREE.MeshLambertMaterial({ color: kind }); else { const t = groundTex(kind).clone(); t.repeat.set(Math.max(.25, Math.max(s[0], s[2]) / 2), Math.max(.25, s[1] / 2)); t.needsUpdate = true; mat = new THREE.MeshLambertMaterial({ map: t }); }
    if (opacity < 1) { mat.transparent = true; mat.opacity = opacity; } const m = add(new THREE.Mesh(boxGeo, mat)); m.position.set(...p); m.scale.set(...s); m.rotation.y = rad(rot); m.castShadow = opacity === 1; m.receiveShadow = true; return m; };
  k.tree = (x, z, h = 7, seed = 1) => { const r = rng(seed); k.block([x, h / 2, z], [1, h, 1], '#5d4128'); for (let i = 0; i < 16; i++) k.block([x + (r() - .5) * 4, h + (r() - .3) * 3, z + (r() - .5) * 4], [2, 1.5, 2], ['#2f7a2a', '#3b8a31', '#276b24'][i % 3]); };
  k.wall = (x0, z0, x1, z1, h = 6, kind = 'stone') => { const L = Math.hypot(x1 - x0, z1 - z0); return k.block([(x0 + x1) / 2, h / 2, (z0 + z1) / 2], [L, h, 1], kind, { rot: -Math.atan2(z1 - z0, x1 - x0) * 180 / Math.PI }); };

  const meshes = (geo, ghost) => geo.map((g, i) => { if (!g) return null; let m = i ? glowMat : litMat; if (ghost) m = new THREE.MeshBasicMaterial({ color: ghost.color || COL.cream, transparent: true, opacity: ghost.opacity ?? .28, depthWrite: false }); if (k.silhouette) m = new THREE.MeshBasicMaterial({ color: '#0c0a09' }); const x = new THREE.Mesh(g, m); x.castShadow = !ghost; x.receiveShadow = !ghost; x.matrixAutoUpdate = false; return x; }).filter(Boolean);
  const put = (geo, mat, ghost) => meshes(geo, ghost).forEach(m => { m.matrix.copy(mat); add(m); });
  // Draw a thing on its own. rot is [x, y, z] in degrees. Its +y is up the weapon. Returns point(along up the weapon, forwards, right).
  k.item = (name, { at = [0, 0, 0], rot = [0, 0, 0], scale = 1, ghost } = {}) => { const it = itemOf(name), m = new THREE.Matrix4().compose(V(at), new THREE.Quaternion().setFromEuler(new THREE.Euler(...rot.map(rad))), new THREE.Vector3(scale, scale, scale)); put(it.parts.length ? (it.parts[0].geo || geoms(it.parts[0])) : [], m, ghost); return { point: (y = 0, x = 0, z = 0) => new THREE.Vector3(x, y, z).applyMatrix4(m), lo: it.lo, hi: it.hi }; };
  // A keeper. model: Wayfarer (hat, red coat) | Ironbound (plate) | Emberforged. at [x, z]; y feet height; yaw degrees, 0 faces +X, + turns to its right (+Z).
  // reachR / reachL [x, y, z]: put the fist there, from the feet, body frame (ahead, up, right). aim / aimOff [x, y, z]: the way the held thing's +y points, body frame.
  // gripL: the left fist holds the main thing this far up from its grip (blocks), for two-handed weapons.
  // base: 'ready' (sword stance) | 'none' | another clip's first key; clip: [name, ms]; pose: joints in degrees laid over both; main / off: things held.
  k.keeper = ({ model = 'Wayfarer', at = [0, 0], y = 0, yaw = 0, base = 'ready', clip, pose = {}, main, off, ghost, scale = 1, legs = true, onGround = true, reachR, reachL, gripL, aim, aimOff } = {}) => {
    const K = named(A.keepers, model); for (const n of Object.keys(pose)) if (!JOINTS.includes(n)) throw new Error(`no joint "${n}"; there are: ${JOINTS.join(' ')}`);
    let j = legs ? { HipR: -8, KneeR: 10, HipL: 12, KneeL: 10, HipOutR: 5, HipOutL: 5 } : {}; if (base && base !== 'none') j = lay(j, clipPose(base, 0)); if (clip) j = lay(j, clipPose(...clip)); j = { ...j, ...pose };
    const order = K.bones; let placed = {};
    const body = new THREE.Matrix4().makeTranslation(at[0], 0, at[1]).multiply(turn('Y', rad(yaw))).multiply(new THREE.Matrix4().makeScale(scale, scale, scale));
    const place = () => { const st = stance(j), root = body.clone(); if (j.Tumble) root.multiply(new THREE.Matrix4().makeTranslation(0, .375, 0)).multiply(turn('P', -rad(j.Tumble))).multiply(new THREE.Matrix4().makeTranslation(0, -.375, 0));
      const run = R => order.forEach(b => { const m = (b.Parent < 0 ? R : placed[order[b.Parent].Name]).clone().multiply(new THREE.Matrix4().makeTranslation(...b.At)); (st[b.Name] || []).forEach(([a, r]) => { if (r) m.multiply(turn(a, r)); }); placed[b.Name] = m; });
      run(root); let low = 1e9; // stand the lowest sole on y
      for (const s of ['_r', '_l']) for (const p of [[.3, 0, 0], [-.1, -.125, 0], [.1, -.125, 0]]) low = Math.min(low, new THREE.Vector3(...p).applyMatrix4(placed[p[0] === .3 ? 'toe' + s : 'foot' + s]).y);
      if (j.Tumble || !onGround) low = -1.4375 * scale; const up = new THREE.Matrix4().makeTranslation(0, y - low, 0); for (const n in placed) placed[n] = up.clone().multiply(placed[n]); };
    // Search a few joints for the least of a cost: how the hands and what they hold are put where the board asks.
    const solve = (dims, cost) => { place(); let best = cost(); for (let step = 40; step > .8; step *= .62) for (let it = 0; it < 3; it++) for (const [n, lo, hi] of dims) for (const d of [step, -step]) { const was = j[n] || 0; j[n] = Math.max(lo, Math.min(hi, was + d)); place(); const c = cost(); if (c < best - 1e-6) best = c; else j[n] = was; } place(); for (const [n] of dims) j[n] = Math.round((j[n] || 0) * 10) / 10; };
    const local = v => V(v).applyMatrix4(new THREE.Matrix4().makeTranslation(0, y, 0).multiply(body)), dirOf = v => V(v).normalize().transformDirection(body);
    const itemMat = (hand) => placed[hand === 'main' ? 'grip_r' : 'grip_l'].clone().multiply(M4(itemOf(hand === 'main' ? main : off).at));
    const arm = (S, more = []) => { const f = S === 'R' ? '' : 'L'; return [['Arm' + S, -60, 180], ['ArmOut' + S, -75, 120], ['Elbow' + S, 0, 150], ['ShoulderFwd' + S, -15, 25], ...more]; };
    const pos = n => new THREE.Vector3().setFromMatrixPosition(placed[n]);
    const reachTo = (S, target) => solve(arm(S), () => pos(S === 'R' ? 'grip_r' : 'grip_l').distanceTo(target()) + .0004 * (Math.abs(j['ArmOut' + S] || 0)));
    const pointIt = (hand, v) => { const want = dirOf(v), R = hand === 'main'; if (R) j.AutoBendOff = 1; solve(R ? [['Wrist', -170, 170], ['WristRoll', -90, 90], ['WristSide', -25, 25], ['WristBend', -50, 50]] : [['GripL', -90, 90], ['WristRollL', -90, 90], ['WristBendL', -70, 70], ['WristSideL', -25, 25], ['GripTwistL', -90, 90]], () => 1 - new THREE.Vector3(0, 1, 0).transformDirection(itemMat(hand)).dot(want)); };
    for (let i = 0; i < 2; i++) { if (reachR) reachTo('R', () => local(reachR)); if (aim && main) pointIt('main', aim); if (gripL !== undefined && main) reachTo('L', () => new THREE.Vector3(0, gripL, 0).applyMatrix4(itemMat('main'))); else if (reachL) reachTo('L', () => local(reachL)); if (aimOff && off) pointIt('off', aimOff); }
    place(); if (!ghost) k.poses.push({ model, joints: Object.fromEntries(Object.entries(j).filter(([, v]) => v).map(([n, v]) => [n, Math.round(v * 10) / 10])) });
    K.parts.forEach(p => put(geoms(p), placed[K.bones[p.bone].Name], ghost));
    const h = { joints: j, bone: n => new THREE.Vector3().setFromMatrixPosition(placed[n]), at: V([at[0], y, at[1]]), yaw,
      ahead: (d, right = 0, up = 0) => { const a = rad(yaw); return new THREE.Vector3(at[0] + d * Math.cos(a) - right * Math.sin(a), y + up, at[1] + d * Math.sin(a) + right * Math.cos(a)); } };
    for (const [hand, thing, grip, edge] of [['main', main, 'grip_r', j.BladeEdgeR], ['off', off, 'grip_l', 0]]) if (thing) { const it = itemOf(thing), m = placed[grip].clone().multiply(M4(it.at)); if (edge) m.multiply(turn('Y', rad(edge))); put(it.parts[0].geo || geoms(it.parts[0]), m, ghost);
      h[hand] = { point: (u = 0, x = 0, z = 0) => new THREE.Vector3(x, u, z).applyMatrix4(m), tip: new THREE.Vector3(0, it.hi[1], 0).applyMatrix4(m), butt: new THREE.Vector3(0, it.lo[1], 0).applyMatrix4(m) }; }
    return h; };
  // A creature: Sproutling, Seedling, Cinderhound, Mire Newt, Bloom Spitter, Brambleback, Old Rootmother, Drowned Gardener, Bloomwarden, Nature Elemental. motion stand|run|attack, t seconds into the attack.
  k.creature = (name, { at = [0, 0], y = 0, yaw = 180, motion = 'stand', t = 0, scale = 1, ghost, tip = 0 } = {}) => { const K = named(A.creatures, name), f = K.frames.filter(f => f.motion === motion).reduce((a, b) => Math.abs(b.at - t) < Math.abs(a.at - t) ? b : a), R = new THREE.Matrix4().makeTranslation(at[0], y, at[1]).multiply(turn('Y', rad(yaw))).multiply(turn('P', rad(tip))).multiply(new THREE.Matrix4().makeScale(scale, scale, scale));
    const box = new THREE.Box3(); K.parts.forEach(p => { const m = R.clone().multiply(M4(f.mats[p.bone])), g = geoms(p); put(g, m, ghost); g.forEach(q => { if (q) { q.computeBoundingBox(); box.union(q.boundingBox.clone().applyMatrix4(m)); } }); }); const c = box.getCenter(new THREE.Vector3()); return { at: V([at[0], y, at[1]]), mid: c, top: new THREE.Vector3(c.x, box.max.y, c.z), box }; };

  /* effects */
  const spr = (p, s, c, op, kind, add2) => { const m = new THREE.Sprite(new THREE.SpriteMaterial({ map: sprite(kind), color: c, transparent: true, opacity: op, depthWrite: false, blending: add2 ? THREE.AdditiveBlending : THREE.NormalBlending, fog: false })); m.position.copy(V(p)); if (Array.isArray(s)) m.scale.set(s[0], s[1], 1); else m.scale.set(s, s, 1); return add(m); };
  k.glow = (p, r = 1, c = COL.gold, op = .7) => { spr(p, r * 2, lin(c).lerp(lin(COL.cream), .35), op * .75, 'soft'); return spr(p, r * .9, COL.cream, op * .8, 'soft'); }; // a soft halo: see-through, so gold stays gold over grass
  k.puff = (p, r = .5, c = COL.cream, op = .6) => spr(p, r * 2, c, op, 'puff'); // smoke or dust
  k.star = (p, r = .2, c = COL.cream, op = 1) => spr(p, r * 2, c, op, 'spark');
  k.plus = (p, r = .18, c = COL.sky, op = 1) => spr(p, r * 2, c, op, 'plus'); // healing only
  k.flame = (p, h = .8, c = COL.gold, op = .9) => { const q = V(p); spr([q.x, q.y + h * .5, q.z], [h * .62, h], c, op, 'flame'); spr([q.x, q.y + h * .3, q.z], [h * .34, h * .58], COL.cream, op, 'flame'); };
  k.light = (p, c = COL.gold, power = 12, reach = 9) => { const l = new THREE.PointLight(c, power, reach, 1.6); l.position.copy(V(p)); return add(l); };
  // Loose cubes. list of {p, s (side), c, glow, rot}
  k.cubes = list => { for (const glow of [false, true]) { const L = list.filter(q => !!q.glow === glow); if (!L.length) continue; const im = new THREE.InstancedMesh(boxGeo, glow ? new THREE.MeshBasicMaterial() : new THREE.MeshLambertMaterial(), L.length), d = new THREE.Object3D(), c = new THREE.Color(); L.forEach((q, i) => { d.position.copy(V(q.p)); const s = Array.isArray(q.s) ? q.s : [q.s, q.s, q.s]; d.scale.set(...s); d.rotation.set(...(q.rot || [0, 0, 0])); d.updateMatrix(); im.setMatrixAt(i, d.matrix); im.setColorAt(i, c.set(q.c)); }); im.castShadow = !glow; im.receiveShadow = !glow; add(im); } };
  // Cubes thrown from the ground, in the ground's own colours. ring: from this distance out; arc in degrees about yaw.
  k.debris = ({ at = [0, 0, 0], n = 40, r0 = .3, r1 = 2, up = 1.2, size = [.0625, .1875], kind = 'grass', yaw = 0, arc = 360, seed = 1 } = {}) => { const r = rng(seed), c = GROUND[kind] || [kind], p = V(at); k.cubes([...Array(n)].map(() => { const a = rad(yaw + (r() - .5) * arc), d = r0 + (r1 - r0) * r(), q = (d - r0) / Math.max(.01, r1 - r0), s = size[0] + (size[1] - size[0]) * r() * r(); return { p: [p.x + d * Math.cos(a), p.y + s / 2 + up * r() * Math.sin(Math.PI * Math.min(1, .25 + q * .7)), p.z + d * Math.sin(a)], s, c: c[Math.floor(r() * c.length)], rot: [r() * 3, r() * 3, r() * 3] }; })); };
  // A wave of ground cubes standing up along a ring or part of one: the ground itself moves.
  k.groundwave = ({ at = [0, 0, 0], r = 2, height = .5, wide = 2, kind = 'grass', yaw = 0, arc = 360, seed = 3, cube = .25 } = {}) => { const p = V(at), g = rng(seed), c = GROUND[kind], L = []; for (let w = 0; w < wide; w++) { const R = r + w * cube, n = Math.ceil(rad(arc) * R / cube); for (let i = 0; i < n; i++) { const a = rad(yaw - arc / 2 + arc * (i + .5) / n), h = height * (w === 0 ? 1 : .55) * (.65 + .5 * g()); L.push({ p: [p.x + R * Math.cos(a), p.y + h / 2, p.z + R * Math.sin(a)], s: [cube, h, cube], c: c[Math.floor(g() * c.length)], rot: [0, -a, 0] }); } } k.cubes(L); };
  // Motes scattered in a ball, ring or column. kind 'spark'|'soft'|'cube'|'plus'|'puff'.
  k.motes = ({ at = [0, 1, 0], n = 20, r = 1, h, size = .12, c = [COL.gold, COL.cream], kind = 'spark', op = .95, seed = 1, ring = 0 } = {}) => { const g = rng(seed), p = V(at), C = [].concat(c), L = []; for (let i = 0; i < n; i++) { const a = g() * 6.283, d = ring ? ring * (1 + (g() - .5) * .16) : r * Math.sqrt(g()), y = h === undefined ? (g() - .5) * 2 * r : g() * h, q = [p.x + d * Math.cos(a), p.y + y, p.z + d * Math.sin(a)], s = size * (.5 + g()), col = C[Math.floor(g() * C.length)]; if (kind === 'cube') L.push({ p: q, s, c: col, glow: true, rot: [g() * 3, g() * 3, 0] }); else spr(q, s * 2, col, op * (.6 + .4 * g()), kind); } if (L.length) k.cubes(L); };
  // A ribbon through points, facing the camera loosely: a blade's or shot's trail. It fades from tail to head.
  k.ribbon = (pts, width = .25, c = COL.gold, op = .85, { taper = true, upright = false, core = true } = {}) => { const P = new THREE.CatmullRomCurve3(pts.map(V)).getPoints(Math.max(24, pts.length * 8)); const build = (w, col, o2) => { const pos = [], cl = [], ix = [], n = P.length, cc = new THREE.Color(col); P.forEach((p, i) => { const t = P[Math.min(n - 1, i + 1)].clone().sub(P[Math.max(0, i - 1)]).normalize(), s = (upright ? new THREE.Vector3(0, 1, 0) : t.clone().cross(k.camera.position.clone().sub(p)).normalize()).multiplyScalar(w * (taper ? Math.sin(Math.PI * Math.min(1, .08 + i / n * .62)) : 1) / 2), f = taper ? Math.pow(i / (n - 1), .8) : 1; pos.push(...p.clone().add(s), ...p.clone().sub(s)); cl.push(cc.r, cc.g, cc.b, f, cc.r, cc.g, cc.b, f); if (i) { const b = i * 2; ix.push(b - 2, b - 1, b, b - 1, b + 1, b); } }); const g = new THREE.BufferGeometry(); g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3)); g.setAttribute('color', new THREE.Float32BufferAttribute(cl, 4)); g.setIndex(ix); add(new THREE.Mesh(g, new THREE.MeshBasicMaterial({ vertexColors: true, transparent: true, opacity: o2, side: THREE.DoubleSide, depthWrite: false, fog: false }))); }; build(width, c, op); if (core) build(width * .4, COL.cream, op); };
  // A sweep round a point, flat or tilted: a swung blade's trail. from/to in degrees (0 = +X, + to +Z).
  k.sweep = ({ at = [0, 1.2, 0], r = 2, from = -65, to = 65, rise = 0, width = .5, c = COL.gold, op = .8 } = {}) => { const p = V(at); k.ribbon([...Array(13)].map((_, i) => { const t = i / 12, a = rad(from + (to - from) * t); return [p.x + r * Math.cos(a), p.y + rise * (t - .5), p.z + r * Math.sin(a)]; }), width, c, op); };
  k.beam = (a, b, w = .2, c = COL.cream, op = .9) => k.ribbon([V(a), V(a).lerp(V(b), .5), V(b)], w, c, op, { taper: false });
  // A crackling line between two points.
  k.bolt = (a, b, { w = .12, c = COL.storm, jag = .35, seed = 1, n = 9 } = {}) => { const r = rng(seed), A2 = V(a), B = V(b), P = [...Array(n)].map((_, i) => { const q = A2.clone().lerp(B, i / (n - 1)); if (i && i < n - 1) q.add(new THREE.Vector3((r() - .5) * jag, (r() - .5) * jag, (r() - .5) * jag)); return q; }); for (let i = 1; i < n; i++) { const d = P[i].clone().sub(P[i - 1]), L = d.length(), q = new THREE.Quaternion().setFromUnitVectors(new THREE.Vector3(0, 1, 0), d.normalize()); for (const [s, col, o2] of [[w * 2.4, c, .45], [w, '#ffffff', 1]]) { const m = add(new THREE.Mesh(boxGeo, new THREE.MeshBasicMaterial({ color: col, transparent: o2 < 1, opacity: o2, depthWrite: o2 === 1, fog: false }))); m.position.copy(P[i].clone().add(P[i - 1]).multiplyScalar(.5)); m.quaternion.copy(q); m.scale.set(s, L + w * .5, s); } } };

  /* the game's ground shapes: friend 'gold' (solid), 'heal' (sky, dashed, plus), 'enemy' (ember, spikes and stripes) */
  const decal = (w, d, draw, { at, yaw = 0, y = .03 }) => { const px = 96, W = Math.ceil(w * px), H = Math.ceil(d * px), q = Math.min(1, 2048 / Math.max(W, H)), t = cv(W * q, H * q, g => { g.scale(q * px, q * px); draw(g); }); t.anisotropy = 8; const m = add(new THREE.Mesh(new THREE.PlaneGeometry(w, d), new THREE.MeshBasicMaterial({ map: t, transparent: true, depthWrite: false, fog: false, polygonOffset: true, polygonOffsetFactor: -2 }))); m.rotation.order = 'YXZ'; m.rotation.set(-Math.PI / 2, -rad(yaw), 0); const p = V(at); m.position.set(p.x, p.y + y, p.z); return m; };
  const paint = (g, path, side, fill) => { const c = side === 'heal' ? COL.sky : side === 'enemy' ? COL.ember : COL.deepgold; g.beginPath(); path(g); g.globalAlpha = side === 'enemy' ? Math.max(fill, .5) : fill; g.fillStyle = c; g.fill('evenodd'); g.globalAlpha = 1; if (side === 'enemy') { g.save(); g.clip('evenodd'); g.globalAlpha = .7; g.lineWidth = .16; g.strokeStyle = '#E2531B'; for (let i = -40; i < 80; i++) { g.beginPath(); g.moveTo(i * .6, 0); g.lineTo(i * .6 - 24, 24); g.stroke(); } g.restore(); g.globalAlpha = 1; } g.beginPath(); path(g); g.setLineDash([]); g.lineWidth = .17; g.strokeStyle = COL.ink; g.globalAlpha = .75; g.stroke(); g.globalAlpha = 1; if (side === 'heal') g.setLineDash([.4, .24]); g.beginPath(); path(g); g.lineWidth = .1; g.strokeStyle = side === 'enemy' ? '#FFF4DC' : c; g.stroke(); g.setLineDash([]); if (side === 'enemy') { g.beginPath(); path(g); g.lineWidth = .08; g.strokeStyle = '#E2531B'; g.stroke(); } };
  k.circle = ({ at = [0, 0, 0], r = 3, side = 'gold', fill = .16 } = {}) => decal(r * 2 + .6, r * 2 + .6, g => { const c = r + .3; paint(g, q => q.arc(c, c, r, 0, 7), side, fill); if (side === 'heal') { g.fillStyle = COL.sky; g.globalAlpha = .8; g.fillRect(c - .1, c - .4, .2, .8); g.fillRect(c - .4, c - .1, .8, .2); } }, { at });
  k.ring = ({ at = [0, 0, 0], r0 = 1, r = 3, side = 'gold', fill = .16 } = {}) => decal(r * 2 + .6, r * 2 + .6, g => { const c = r + .3; paint(g, q => { q.arc(c, c, r, 0, 6.2832); q.closePath(); q.moveTo(c + r0, c); q.arc(c, c, r0, 0, 6.2832, true); }, side, fill); }, { at });
  k.sector = ({ at = [0, 0, 0], r = 4.5, arc = 130, yaw = 0, side = 'gold', fill = .16 } = {}) => decal(r * 2 + .6, r * 2 + .6, g => { const c = r + .3; paint(g, q => { q.moveTo(c, c); q.arc(c, c, r, -rad(arc / 2), rad(arc / 2)); q.closePath(); }, side, fill); }, { at, yaw });
  k.strip = ({ at = [0, 0, 0], length = 6, width = 3, yaw = 0, side = 'gold', fill = .16 } = {}) => { const a = rad(yaw), p = V(at); return decal(length + .6, width + .6, g => paint(g, q => q.rect(.3, .3, length, width), side, fill), { at: [p.x + length / 2 * Math.cos(a), p.y, p.z + length / 2 * Math.sin(a)], yaw }); };
  k.cracks = ({ at = [0, 0, 0], r = 2, seed = 2, c = '#2a241e' } = {}) => decal(r * 2, r * 2, g => { const q = rng(seed); g.strokeStyle = c; g.lineCap = 'butt'; for (let i = 0; i < 11; i++) { let a = i / 11 * 6.28 + q() * .3, x = r, y = r; g.beginPath(); g.moveTo(x, y); const L = r * (.55 + .4 * q()); for (let s = 0; s < 4; s++) { a += (q() - .5) * .7; x += L / 4 * Math.cos(a); y += L / 4 * Math.sin(a); g.lineTo(x, y); } g.lineWidth = .09; g.globalAlpha = .75; g.stroke(); } }, { at, y: .025 });

  /* notes on the drawing: arrows that show motion, and short words */
  k.arrow = (a, b, { c = '#ffffff', bend = 0, w = .07 } = {}) => { const A2 = V(a), B = V(b), mid = A2.clone().lerp(B, .5); mid.y += bend; const P = new THREE.QuadraticBezierCurve3(A2, mid, B).getPoints(20), mat = new THREE.MeshBasicMaterial({ color: c, fog: false, depthTest: false, transparent: true }), q = new THREE.Quaternion(), up = new THREE.Vector3(0, 1, 0); const seg = (p0, p1, m) => { const d = p1.clone().sub(p0), L = d.length(); m.position.copy(p0.clone().add(p1).multiplyScalar(.5)); m.quaternion.copy(q.setFromUnitVectors(up, d.normalize())); m.renderOrder = 9; add(m); return L; }; for (let i = 0; i < 17; i += 2) { const m = new THREE.Mesh(boxGeo, mat); const L = seg(P[i], P[i + 1], m); m.scale.set(w, L, w); } const h = new THREE.Mesh(new THREE.ConeGeometry(w * 2.6, w * 6, 4), mat); seg(P[17], P[20], h); };
  k.label = (p, text) => labels.push({ p: V(p), text });
  const cam = o.cam || {}; k.camera = new THREE.PerspectiveCamera(cam.fov || 38, 1, .05, 200);
  { const t = V(cam.look || [0, 1.2, 0]), y = rad(cam.yaw ?? 215), e = rad(cam.pitch ?? 18), d = cam.dist || 9; k.camera.position.set(t.x + d * Math.cos(e) * Math.cos(y), t.y + d * Math.sin(e), t.z + d * Math.cos(e) * Math.sin(y)); k.camera.lookAt(t); sun.position.add(new THREE.Vector3(t.x, 0, t.z)); sun.target.position.set(t.x, 0, t.z); }
  return k;
}
