# Playtesting

How playtesters report what they see, and what to try in the current build.

## Reporting

- Open a new issue on GitHub and choose **Playtest report**. The form asks
  for the version (at the bottom of the launcher), the kind of thing, the
  camera view, the computer and whether Reduced motion is on.
- One thing per report. A picture or a short video helps most; a phone
  photo of the screen is fine.
- When the game stopped or misbehaved, attach the log too: see "Where the logs
  are" in [Logs](logs.md).
- Reports get the `playtest` label. Engineering and design sort them, and
  ask on the issue if they need more.

## What to try in 0.3.1

- **First person.** Settings, Camera view, First person; or press V. Check
  that the arms, the sword and the shield look right standing still,
  walking, running and sprinting, and that nothing covers the middle of
  the screen or the fighting bar.
- **The four sword and shield moves**, in both views: the slash, the chop,
  the thrust and the shield slam, on the training dummy. Does each one
  read clearly, and does the hit land where it looks like it should?
- **Hits.** The flying bits, dust, flash, shake and cracks, on different
  ground: grass, dirt, stone, sand, planks and brick.
- **Reduced motion.** With it on: no shake, no pause on a hit, no sway in
  first person and only a small bob.
- **The view is kept.** Quit in one view and start again: the game should
  start in the view you used last.
- **The action bar.** Swing, Shield slam and Dodge at the bottom, with
  health beside them on the left. Check the key caps, the names, the
  cooldown sweep and the seconds left, and that a press of a waiting skill
  shakes its slot (with Reduced motion: its edge flashes red instead).
- **The flash on release.** When a swing or a Shield slam fires, its gold
  outline on the ground flashes once. Aiming and then cancelling (right
  click or Esc) gives no flash.
