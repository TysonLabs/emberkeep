"""Voice auditions: two designs for each character, for the owner to choose between. See README.md here.

  audition.py search [NAME-a ...] [--takes 6]   try seeds for these designs (default: all without tries)
  audition.py pick                              choose the takes that are least like each other; writes auditions.json
  audition.py make OUT                          make every voice, clip and the listening page again from auditions.json

Give --book auditions2.json first for the second page. It uses the models, checks and finish of ../speech.py and changes none of its files. Run it with speech.py's own packages.
"""
import argparse, itertools, json, random, shutil, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
sys.path.insert(0, str(HERE.parent))
import speech  # noqa: E402

BOOK = HERE / "auditions.json"
TRY = speech.TRY / "auditions"
SHIPPED = HERE.parent / "voices"


def designs(book):
    """Every design, "smith-a" -> its settings with the character's name."""
    return {f"{n}-{o}": {**c["options"][o], "who": n, "ref_text": c["ref_text"]}
            for n, c in book["characters"].items() for o in ("a", "b")}


def problems(book):
    """The rules of docs/speech.md that need no model."""
    ds = {k: {**d, "ref_sha256": None} for k, d in designs(book).items()}
    ls = {f"{n}-{i}": {"who": n, "text": t} for n, c in book["characters"].items() for i, t in enumerate(c["lines"], 1)}
    bad = speech.problems(ds, ls)
    return [b for b in bad if "has no voice yet" not in b]  # an audition never has a shipped voice


def rivals(name):
    """Shipped voices this design must not be like: everybody's but the character's own, which an audition would replace."""
    who = name.rsplit("-", 1)[0].replace("-", "_")
    return [f for f in sorted(SHIPPED.glob("*.wav")) if f.stem != who]


def wide(raw, speed):
    """Both forms of a voice: as the model made it, and as it is heard after `speed`."""
    mp3 = raw.with_suffix(".mp3")
    if not mp3.exists():
        speech.finish(raw, mp3, speed)
    return raw, mp3


def pitch(mp3):
    """The middle pitch of a voice as it is heard, in Hz; 0 for a whisper."""
    import librosa, numpy as np
    y, sr = librosa.load(str(mp3), sr=16000)
    hz, voiced, _ = librosa.pyin(y, fmin=45, fmax=700, sr=sr)
    return float(np.median(hz[voiced])) if voiced.mean() > .15 else 0.0


def in_band(d, mp3):
    """The model sometimes makes a bass squeak. "pitch" is the band that fits the description."""
    lo, hi = d.get("pitch", (0, 9999))
    return lo <= pitch(mp3) <= hi


def likeness(st, a, b):
    return max(st.alike(x, y) for x, y in zip(a, b))


def shipped(st):
    cast, out = speech.cast(), {}
    for f in sorted(SHIPPED.glob("*.wav")):
        raw = TRY / "shipped" / f.name
        raw.parent.mkdir(parents=True, exist_ok=True)
        if not raw.exists() or raw.read_bytes() != f.read_bytes():
            shutil.copyfile(f, raw)
            raw.with_suffix(".mp3").unlink(missing_ok=True)
        out[f.stem] = wide(raw, cast[f.stem].get("speed", 1))
    return out


def design(st, name, d, seed, raw):
    raw.with_suffix(".mp3").unlink(missing_ok=True)
    st.design(d["ref_text"], d["about"], seed, raw)
    return speech.words(st.hear(raw)) == speech.words(d["ref_text"])


def cmd_search(a, book):
    ds = designs(book)
    names = a.names or [n for n in ds if not list(TRY.glob(f"{n}.*.json"))]
    if unknown := set(names) - set(ds):
        speech.fail(f"no design {sorted(unknown)}")
    st = speech.Studio("design")
    old = shipped(st)
    for n in names:
        for f in TRY.glob(f"{n}.*"):
            f.unlink()
        for seed in range(a.seed, a.seed + a.takes):
            raw = TRY / f"{n}.{seed}.wav"
            ok = design(st, n, ds[n], seed, raw)
            v = wide(raw, ds[n]["speed"])
            near = max((likeness(st, v, old[r.stem]), r.stem) for r in rivals(n))
            print(f"{n} seed {seed}: words {'ok ' if ok else 'BAD'} nearest shipped {near[1]} {near[0]:.2f}", flush=True)
            speech.save_json(raw.with_suffix(".json"), {"ok": ok, "about": ds[n]["about"],
                                                        "ref_text": ds[n]["ref_text"], "speed": ds[n]["speed"]})


def cmd_pick(a, book):
    ds, takes = designs(book), {}
    for n, d in ds.items():
        takes[n] = [f.with_suffix(".wav") for f in sorted(TRY.glob(f"{n}.*.json"))
                    if (j := speech.load_json(f))["ok"] and all(j[k] == d[k] for k in ("about", "ref_text", "speed"))]
        if not takes[n]:
            speech.fail(f"{n}: no good take; change its words and search again")
    st = speech.Studio("design")
    old, sim = shipped(st), {}
    for n in ds:
        takes[n] = [t for t in takes[n] if in_band(ds[n], t.with_suffix(".mp3")) and max(likeness(st, wide(t, ds[n]["speed"]), old[r.stem]) for r in rivals(n)) < speech.APART]
        print(f"{n}: {len(takes[n])} takes to choose from")
    if none := [n for n in ds if not takes[n]]:
        speech.fail("too like a shipped voice or the wrong pitch, change the words and search again: " + ", ".join(none))
    every = [(n, t, wide(t, ds[n]["speed"])) for n in ds for t in takes[n]]
    for (n, t, v), (m, u, w) in itertools.combinations(every, 2):
        if n != m:
            sim[t, u] = sim[u, t] = likeness(st, v, w)

    def cost(p):
        s = [sim[x, y] for x, y in itertools.combinations(p.values(), 2)]
        return sum(max(0, x - speech.APART + .01) for x in s), max(s)

    rng, best = random.Random(1), None
    for _ in range(300):                                 # hill climbing from many starts
        p = {n: rng.choice(t) for n, t in takes.items()}
        c, moved = cost(p), True
        while moved:
            moved = False
            for n in ds:
                for t in takes[n]:
                    q = {**p, n: t}
                    if (k := cost(q)) < c:
                        p, c, moved = q, k, True
        if best is None or c < best[0]:
            best = c, p
    (over, top), p = best
    pairs = sorted(((sim[p[x], p[y]], x, y) for x, y in itertools.combinations(ds, 2)), reverse=True)
    print(f"most alike {top:.2f}")
    for s, x, y in pairs[:12]:
        print(f"  {s:.2f} {x} {y}{' TOO ALIKE' if s >= speech.APART else ''}")
    for n, t in p.items():
        who, o = n.rsplit("-", 1)
        book["characters"][who]["options"][o].update(design_seed=int(t.stem.split(".")[1]), ref_sha256=speech.sha(t.read_bytes()))
    BOOK.write_text(json.dumps(book, indent=2, ensure_ascii=False) + "\n")
    if pairs[0][0] >= speech.APART:
        speech.fail("some voices are too alike")


def cmd_make(a, book):
    out, ds, lost, report = Path(a.out).resolve(), designs(book), [], {}
    if missing := [n for n, d in ds.items() if "design_seed" not in d]:
        speech.fail("search and pick first: " + ", ".join(missing))
    st = speech.Studio("design")
    old, forms = shipped(st), {}                         # before HERE moves: it reads the real cast.json
    speech.HERE = TRY / "make"                           # speech.make reads a voice from HERE/voices/<name>.wav
    voice = lambda n: speech.HERE / "voices" / f"{n}.wav"
    for n, d in ds.items():
        ok = design(st, n, d, d["design_seed"], voice(n))
        same = speech.sha(voice(n).read_bytes()) == d["ref_sha256"]
        if not ok:
            lost.append(f"{n}: wrong words in the voice clip")
        if not same:
            print(f"{n}: not the same samples as the voice that was picked; compare it by ear")
        forms[n] = wide(voice(n), d["speed"])
        report[n] = {"design_seed": d["design_seed"], "same_samples": same, "lines": []}
    for n in ds:                                         # every voice against every other, and the shipped ones
        others = {**{m: v for m, v in forms.items() if m != n}, **{r.stem: old[r.stem] for r in rivals(n)}}
        near = max((likeness(st, forms[n], v), m) for m, v in others.items())
        report[n].update(nearest=near[1], nearest_likeness=round(near[0], 2), pip_likeness=round(likeness(st, forms[n], old["pip"]), 2))
        if near[0] >= speech.APART:
            lost.append(f"{n}: too like {near[1]} ({near[0]:.2f})")
    st = speech.Studio("copy")
    for n, d in ds.items():
        seeds = d.get("line_seeds", {})
        for i, text in enumerate(book["characters"][d["who"]]["lines"], 1):
            line = {"id": f"{n}-{i}", "who": n, "text": text, **({"seed": seeds[str(i)]} if str(i) in seeds else {})}
            raw = speech.HERE / "raw" / f"{n}-{i}.wav"
            got = speech.make(st, line, d, raw)
            if not got:
                lost.append(f"{n}-{i}: words or voice")
                continue
            clip = out / "clips" / f"{n}-{i}.mp3"
            speech.finish(raw, clip, d["speed"])
            pip = st.alike(clip, old["pip"][1])          # Pip is beside the keeper on every quest
            if pip >= speech.APART:
                lost.append(f"{n}-{i}: as heard, too like Pip ({pip:.2f})")
            report[n]["lines"].append({"text": text, **got, "pip_likeness": round(pip, 2)})
        (out / "voices").mkdir(parents=True, exist_ok=True)
        shutil.copyfile(voice(n), out / "voices" / f"{n}.wav")
    speech.save_json(out / "report.json", report)
    page = [{"id": n, "name": c["name"], "part": c["part"], "lines": c["lines"], "note": {o: c["options"][o]["note"] for o in ("a", "b")}}
            for n, c in book["characters"].items()]
    data = json.dumps(page, ensure_ascii=False).replace("<", "\\u003c")
    (out / "index.html").write_text((HERE / "page.html").read_text().replace("/*CHARACTERS*/[]", data).replace("emberkeep-voice-auditions-1", book["page"]))
    if lost:
        speech.fail("\n  ".join([f"{len(lost)} problems"] + lost))
    print(f"auditions: {len(ds)} voices and {sum(len(r['lines']) for r in report.values())} clips are good: {out / 'index.html'}")


def main():
    global BOOK
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--book", default="auditions.json")
    s = p.add_subparsers(dest="cmd", required=True)
    q = s.add_parser("search"); q.add_argument("names", nargs="*"); q.add_argument("--takes", type=int, default=6); q.add_argument("--seed", type=int, default=1000)
    s.add_parser("pick")
    q = s.add_parser("make"); q.add_argument("out")
    a = p.parse_args()
    BOOK = HERE / a.book
    book = speech.load_json(BOOK)
    if bad := problems(book):
        speech.fail("\n  ".join(bad))
    globals()["cmd_" + a.cmd](a, book)


if __name__ == "__main__":
    main()
