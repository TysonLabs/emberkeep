# Creature Workshop: design notes

Design exploration for a workshop where kids create, sculpt, save and keep their own creatures on their hex land. Requested by Tyson on 18 December 2026, after his daughter asked for a way to make her own mobs.

- `mob_workshop_proposal.md`: the first proposal, written on 18 December 2026. It describes a limited first version (preset spots, two base bodies, stepped stretch, extra tail segments only, mirror always on, a small palette). Tyson found it too limiting.
- `go_wild_prerequisites.md`: what it would take to open the workshop up, with the prerequisites in order and a staged path.
- `workshop_concept_1920x1080.png`: a rough concept layout of the workshop screen. Its piece tiles and base bodies are stand-ins made from playground renders of the Cinderhound and Sproutling. Its orange buttons and smooth sliders are not final.

## Direction from Tyson (18 December 2026)

> This is a major feature and it deserves an epic with sub issues tied to it so that everything is organized. I think it should allow complete freedom to do whatever they want, use their imaginations and create wild things! Option to sculpt and placing/shaping pieces as well.

So the target is the open workshop: kids can place and shape pieces freely, and sculpt voxel by voxel, including making their own pieces. The limited first version in the proposal is not the goal. Limits are performance budgets and safety, not creative limits. It stays kid-friendly for ages 6+: simple mode by default, advanced freedom available, undo, and everything a kid makes still moves and stands on the ground.

Timing: Tyson said on 16 December 2026 that the current focus is combat and effects. HearthKeeper suggests treating the workshop as a later "living world" feature on the player's own land, so it does not compete with Sparring or the spring combat work.

Later on 18 December 2026, Tyson added that it should be a full-freedom creation tool, and that what creatures do on the land can come later, after creation is fleshed out. So the full creative range is available from the start, and living on the land is parked.

The engineering epic is [#247](https://github.com/TysonLabs/emberkeep/issues/247), with sub-issues #248 to #259; see `design/engineering_issues_index.md`.
