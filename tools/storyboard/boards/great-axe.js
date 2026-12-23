// The Great Axe: the Smith's third spoon, which came out sharp at both ends.
import { sculpt, COL } from '../kit.js';
const C = { iron: '#9aa3ab', dark: '#5c646c', edge: '#e4ebf0', haft: '#784E2C', wrap: '#4b3222', brass: '#C49E48' };
// Two spoon bowls back to back, hammered flat and sharp.
sculpt('Great axe', { size: 1 / 32, build(g) {
  g.box(-1, -20, -1, 2, 52, 2, C.haft); for (let y = -8; y < 12; y += 3) g.box(-2, y, -2, 3, y + 2, 3, C.wrap);
  g.box(-2, -23, -2, 3, -19, 3, C.brass); g.box(-2, 33, -2, 3, 37, 3, C.brass); g.box(-2, 52, -2, 3, 55, 3, C.brass);
  for (const s of [1, -1]) for (let x = 2; x <= 17; x++) { const h = Math.round(4 + 11 * Math.sin(Math.min(1, x / 13) * Math.PI / 2)); for (let y = -h; y <= h; y++) { const rim = x > 14 || Math.abs(y) > h - 2, hollow = ((x - 9) / 6) ** 2 + (y / 8) ** 2 < 1; for (let z = -1; z <= 1; z++) { if (hollow && z === 1) continue; if (rim && z !== 0) continue; g.set(s * x, 44 + y, z, rim ? C.edge : hollow ? C.dark : C.iron); } } }
} });
const axe = { main: 'Great axe' };
export const boards = [{
  id: 'great-axe-skills-1', title: 'Great Axe', sub: 'Weight you can see. The axe leads and the keeper follows: every swing starts slow, ends fast and moves the ground.',
  palette: [['iron', C.iron], ['edge light', C.edge], ['brass', C.brass], ['swing', COL.gold]], cam: { yaw: 238, pitch: 17, dist: 9.6, look: [1.6, 1.5, 0] },
  rows: [{ title: 'Big Chop', line: '“Lift it high and bring it down!”', facts: ['Signature', 'Strip 5 × 2.5', 'Harm 30', 'Wait 7 s'],
    panels: [
      { beat: 'Gather', ms: '0–300 ms', cap: 'The axe goes up and pulls the heels off the ground.', draw(k) { k.ground('grass'); k.strip({ at: [.4, 0, 0], length: 5, width: 2.5 }); k.creature('Brambleback', { at: [4.4, 0] }); const a = k.keeper({ ...axe, gripL: -.45, reachR: [-.25, 3.05, .1], aim: [-1, .55, 0], pose: { Lean: -12, ChestLean: -10, HipR: -26, KneeR: 10, HipL: 24, KneeL: 16, AnkleR: -20, NeckNod: 8 } }); k.glow(a.main.tip, .5, COL.gold, .5); k.arrow([-1.2, 1.2, .9], [-1.25, 2.9, .9], { bend: 0 }); } },
      { beat: 'Release', ms: '300–420 ms', cap: 'It falls faster than the arms. The trail is thick at the head.', draw(k) { k.ground('grass'); k.creature('Brambleback', { at: [4.4, 0] }); const a = k.keeper({ ...axe, gripL: -.45, reachR: [.75, 2.6, .1], aim: [.9, .7, 0], pose: { Lean: 14, ChestLean: 8, HipR: -30, KneeR: 22, HipL: 40, KneeL: 34 } }); const t = a.main.tip; k.ribbon([[-1.5, 3.1, .1], [-.6, 4.2, .1], [.8, 4.35, .1], t], .9, COL.gold, .75); } },
      { beat: 'Hit', ms: '420 ms', cap: 'A wave of ground cubes runs down the strip, in the ground’s own colours.', draw(k) { k.ground('grass'); k.strip({ at: [.4, 0, 0], length: 5, width: 2.5 }); const a = k.keeper({ ...axe, gripL: -.45, reachR: [1.15, 1.05, .1], aim: [1, -.52, 0], pose: { Lean: 34, ChestLean: 16, HipR: -34, KneeR: 36, HipL: 58, KneeL: 62, NeckNod: -20 } }); const t = a.main.tip; k.cracks({ at: [t.x + .2, 0, 0], r: 1.6 }); for (let i = 0; i < 4; i++) k.groundwave({ at: [t.x - 1 + i * .75, 0, 0], r: 1.3, arc: 62, height: .25 + .17 * i, wide: 2 }); k.debris({ at: [t.x + .3, 0, 0], n: 60, r1: 2.2, up: 2, arc: 150 }); k.glow([t.x + .2, .3, 0], 1.3, COL.gold, .8); k.star([t.x + .1, .4, .2], .5); k.creature('Brambleback', { at: [5.3, 0], y: .45, tip: 18 }); } },
      { beat: 'Leave', ms: '+1 s', cap: 'The cubes settle back. The keeper has to pull the axe free.', draw(k) { k.ground('grass'); const a = k.keeper({ ...axe, gripL: -.45, reachR: [.85, 1.35, .1], aim: [1, -.62, 0], pose: { Lean: 4, HipR: -6, KneeR: 26, HipL: 40, KneeL: 40 } }); const t = a.main.tip; k.cracks({ at: [t.x + .2, 0, 0], r: 1.6 }); k.debris({ at: [t.x + .6, 0, 0], n: 34, r1: 2.3, up: .1, arc: 170, seed: 5 }); k.puff([t.x + .4, .4, .3], .7, COL.cream, .4); k.creature('Brambleback', { at: [5.6, .2], yaw: 160 }); } },
    ] }] }];
