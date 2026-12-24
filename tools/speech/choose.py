"""Gives the characters the voices that were kept on an audition page, and makes all their lines. See docs/speech.md.

  python3 tools/speech/choose.py FILE       FILE is the text of the page's box ("The Captain: A", a line each); - reads it here
      [--book BOOK.json ...]                the designs of the page (default: every auditions*.json in auditions/)
      [--voices-only]                       no lines yet

It may be stopped and run again: a voice that is there is not made again, and a line that is there neither. Heavy work is done in turns
under the computer's lock (speech.turns). It ends with what failed, and fails when something did.
"""
import argparse, json, re, subprocess, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
sys.path.insert(0, str(HERE))
import speech  # noqa: E402

CAST = HERE / "cast.json"


def books(files):
    """Every character on the pages: the name on the page -> (their name in cast.json, ref_text, options)."""
    out = {}
    for f in files:
        d = speech.load_json(Path(f))
        if "designs" in d:                              # Pip's page: its clips are beside it, in voices/
            o = {k: {"wav": str(Path(f).resolve().parent / "voices" / f"pip-{k}.wav"), "about": v.get("about", v["note"]), **v} for k, v in d["designs"].items()}
            d = {"characters": {"pip": {"name": "Pip", "ref_text": d["ref_text"], "options": o}}}
        for n, c in d["characters"].items():
            if c["name"] in out:
                speech.fail(f"{c['name']} is in two books")
            out[c["name"]] = (n.replace("-", "_"), c["ref_text"], c["options"])
    return out


def read(text, book):
    """The choices, character -> (ref_text, option). "not chosen" is left as it is."""
    out = {}
    for line in filter(None, (l.strip() for l in text.splitlines())):
        m = re.fullmatch(r"(.+): *(\w+|not chosen)", line)
        if not m or m[1] not in book:
            speech.fail(f"I do not know {line!r}; each line is a name of the page and a letter")
        if m[2] == "not chosen":
            continue
        name, ref_text, options = book[m[1]]
        if m[2].lower() not in options:
            speech.fail(f"{m[1]} has no option {m[2]}")
        o = options[m[2].lower()]
        out[name] = o.get("ref_text", ref_text), o
    return out


def missing(chosen):
    cast = speech.cast()
    def same(n, ref_text, o):
        c, wav = cast.get(n, {}), HERE / "voices" / f"{n}.wav"
        if c.get("test") or any(c.get(k) != v for k, v in entry(ref_text, o).items()) or not wav.exists():
            return False
        want = speech.sha(Path(o["wav"]).read_bytes()) if "wav" in o else o["ref_sha256"]
        return c.get("ref_sha256") == want == speech.sha(wav.read_bytes())
    return {n: v for n, v in chosen.items() if not same(n, *v)}


def entry(ref_text, o):
    return {"about": o["about"], "ref_text": ref_text, "speed": o["speed"]}


def voices(todo):
    """Makes the kept clips again from their seeds, and adopts them. This part runs under the lock."""
    st = speech.Studio("design")
    for n, (ref_text, o) in todo.items():
        raw = speech.TRY / "design" / f"{n}-0.wav"
        if "wav" in o:
            raw.parent.mkdir(parents=True, exist_ok=True)
            raw.write_bytes(Path(o["wav"]).read_bytes())
        else:
            st.design(ref_text, o["about"], o["design_seed"], raw)
        # A clip from the page was heard there, giggles and all; one that is made again is checked.
        ok, sha = "wav" in o or speech.same(st.hear(raw), ref_text), speech.sha(raw.read_bytes())
        if o.get("ref_sha256") not in (None, sha):
            print(f"{n}: not the same samples as on the page; compare it by ear")
        d = speech.load_json(CAST)
        d["characters"][n] = entry(ref_text, o)          # a test voice of that name goes
        CAST.write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
        speech.save_json(raw.with_suffix(".json"), {"seed": o.get("design_seed"), "about": o["about"], "ref_text": ref_text, "words_ok": ok, "raw_sha256": sha})
        speech.cmd_adopt(argparse.Namespace(name=n, take=0))


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("file")
    p.add_argument("--book", nargs="*")
    p.add_argument("--voices-only", action="store_true")
    p.add_argument("--here", action="store_true", help=argparse.SUPPRESS)       # the part under the lock
    a = p.parse_args()
    files = a.book or sorted((HERE / "auditions").glob("auditions*.json"))
    if a.here:
        return voices(missing(json.loads(sys.stdin.read())))
    text = sys.stdin.read() if a.file == "-" else Path(a.file).read_text()
    chosen = read(text, books(files))
    if not chosen:
        speech.fail("nobody is chosen")
    if todo := missing(chosen):
        print("voices to make: " + ", ".join(todo), flush=True)
        subprocess.run([*speech.locked(), sys.executable, __file__, "-", "--here"], input=json.dumps(chosen), text=True, check=True)
        tests = {l["who"] for l in speech.lines().values() if l["test"]} & set(todo)
        if tests:                                        # the test lines are spoken by the new voices now
            subprocess.run([*speech.locked(), sys.executable, str(HERE / "speech.py"), "reproduce", "--renew", "--who", *sorted(tests)], check=True)
    if a.voices_only:
        return
    if speech.turns(["render", "--who", *chosen]):
        speech.fail("some lines have no good take: they are named above")
    print(f"speech: {len(chosen)} characters speak. Run speech.py check, and commit cast.json, voices/, data/speech/ and lines/")


if __name__ == "__main__":
    main()
