#!/usr/bin/env -S uv run --locked --script
# /// script
# requires-python = "==3.12.*"
# dependencies = [
#   "mlx-audio==0.6.13", "mlx==0.33.0", "transformers==5.27.1", "misaki[en]==0.9.4",
#   "numpy==2.5.5", "scipy==1.18.1", "soundfile==0.14.0", "num2words==0.5.14",
#   "resemblyzer==0.1.4", "webrtcvad==2.0.10", "torch==2.16.0", "librosa==1.0.1", "setuptools==80.10.2",
# ]
# ///
"""Makes the spoken lines of Emberkeep. See docs/speech.md.

  speech.py check                          no model: text, files and manifest agree
  speech.py render [--only ID] [--force]   make the lines that are new or changed
                   [--who NAME ...] [--minutes 9 | --turns] [--retry]
  speech.py list [--who NAME]              every line with its id, and whether it is recorded
  speech.py size                           how large the recordings are, and will be
  speech.py reproduce [--renew]            make the test lines again and compare them
  speech.py design NAME [--takes 4]        try voices for a new character of cast.json
  speech.py adopt NAME TAKE                keep one take as that character's voice
"""
import argparse, hashlib, json, os, re, subprocess, sys, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OUT = ROOT / "data" / "speech"            # finished lines: OUT/<character>/<id>.mp3
TRY = ROOT / "bin" / "speech"             # drafts, not in git
QUESTS = ROOT / "data" / "quests"         # most lines are the bubbles of the quests' talks
JOKES = ROOT / "data" / "jokes" / "pip.json"   # and what Pip says by himself
LOST = TRY / "failed.json"                # lines with no good take, so that the next turn does not try them again
MODELS = {                                # name: (repository, exact revision)
    "copy": ("mlx-community/Qwen3-TTS-12Hz-1.7B-Base-8bit", "e7dd0585652209fa0d7783659aad4e8a324de11c"),
    "design": ("mlx-community/Qwen3-TTS-12Hz-1.7B-VoiceDesign-8bit", "f90d617701d9f7f4ca499291e0b57f2b3c2fd2ee"),
    "hear": ("mlx-community/whisper-large-v3-turbo-asr-fp16", "624c19c9af5603fa73b83bce14d4aeea96156d18"),
}
SEED, TRIES, MAX_TOKENS = 7, 6, 300
ALIKE = 0.75       # a line must be at least this like its character's voice
APART = 0.75       # two characters should be less alike than this
MAX_CHARS = 160
MORE = 76           # the exit code of a render whose time was up
READERS = ("hero",)               # who reads the answers of a talk aloud: quest.Readers in the game
NAME = re.compile(r"[a-z0-9_]+(-[a-z0-9_]+)*\Z")


def sha(b):
    return hashlib.sha256(b).hexdigest()


def fail(msg):
    sys.exit("speech: " + msg)


def load_json(p):
    try:
        return json.loads(p.read_text())
    except (OSError, ValueError) as e:
        fail(f"{p}: {e}")


def save_json(p, v):
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(json.dumps(v, indent=2, ensure_ascii=False, sort_keys=True) + "\n")


def cast():
    return load_json(HERE / "cast.json")["characters"]


def quest_lines(folder=None):
    """The lines of the quests, in the order they are read. The game works out the same ids (internal/quest/speech.go):
    <quest>-<talk>-<line, from 1>, for Pip's hints <quest>-<step>-nudge and -show, and for an answer <reader>-<quest>-<talk>-<answer>. No quest id has a "-".
    The words of a line or a hint for a Home world ("home") have the id of the line with "-home" after it."""
    for f in sorted((folder or QUESTS).glob("*.json")):
        q = load_json(f)
        if f.name == "cast.json":
            continue
        for t in q["talks"]:
            for n, l in enumerate(t["lines"], 1):
                if l["who"] != "you":
                    i = l.get("speech") or f"{q['id']}-{t['id']}-{n}"
                    yield {"id": i, "who": l["who"], "text": l["text"]}
                    if l.get("home"):
                        yield {"id": f"{i}-home", "who": l["who"], "text": l["home"]}
            for c in t.get("choices", []):
                for r in READERS:
                    yield {"id": f"{r}-{q['id']}-{t['id']}-{c['id']}", "who": r, "text": c["text"]}
        for s in q["steps"]:
            for k in ("nudge", "show"):
                if s.get("hints", {}).get(k):
                    yield {"id": f"{q['id']}-{s['id']}-{k}", "who": "pip", "text": s["hints"][k], "hint": True}
                if s.get("home", {}).get(k):
                    yield {"id": f"{q['id']}-{s['id']}-{k}-home", "who": "pip", "text": s["home"][k], "hint": True}


def joke_lines(path=None):
    """Pip's jokes (docs/pip.md): joke-<id>-1, and joke-<id>-2 for an answer, as internal/jokebook has them."""
    for g in load_json(path or JOKES)["groups"]:
        for j in g["jokes"]:
            for n, t in enumerate(filter(None, (j["text"], j.get("answer"))), 1):
                yield {"id": f"joke-{j['id']}-{n}", "who": "pip", "text": t}


def lines(folder=None, quests=None, spoken=None):
    """Every line, id -> line. An id is unique over all the files, the quests and the jokes. spoken.json adds how a line is said."""
    out = {}
    def add(l, where, test=False):
        if l["id"] in out:
            fail(f"{where}: line {l['id']!r} is there twice")
        out[l["id"]] = {**l, "test": test}
    for f in sorted((folder or HERE / "lines").glob("*.json")):
        d = load_json(f)
        for l in d["lines"]:
            add(l, f.name, d.get("test", False))
    for l in quest_lines(quests):
        add(l, "data/quests")
    if not quests:
        for l in joke_lines():
            add(l, "data/jokes")
    book = spoken or HERE / "spoken.json"
    for i, o in (load_json(book)["lines"] if book.exists() else {}).items():
        if i not in out:
            fail(f"{book.name}: {i!r} is no line")
        if o.get("text") != out[i]["text"]:
            fail(f"{book.name}: {i}: the text is now {out[i]['text']!r}; look at how it is said again")
        out[i].update({k: o[k] for k in ("say", "heard", "seed", "alike") if k in o})
    return out


def ready(who, l):
    """Whether the line's speaker has a voice that was approved. A test voice speaks only test lines."""
    c = who.get(l["who"], {})
    return bool(c.get("ref_sha256")) and (l.get("test", False) or not c.get("test"))


def waiting(who, all_lines):
    """Who still has no approved voice, and how many lines that leaves silent."""
    out = {}
    for l in all_lines.values():
        if not ready(who, l):
            out[l["who"]] = out.get(l["who"], 0) + 1
    return out


def said(l):
    """What the model is given: the text, or how it is said when that is not the same."""
    return l.get("say", l["text"])


def problems(who, all_lines):
    """What is wrong with the cast and the text, before any model runs."""
    bad = []
    for n, c in who.items():
        if not NAME.match(n):
            bad.append(f"character {n!r}: use small letters, digits and -")
        ref = HERE / "voices" / f"{n}.wav"
        if c.get("ref_sha256") and (not ref.exists() or sha(ref.read_bytes()) != c["ref_sha256"]):
            bad.append(f"character {n}: voices/{n}.wav is missing or changed; adopt a take again")
        if not 0.5 <= c.get("speed", 1) <= 1.5:
            bad.append(f"character {n}: speed must be 0.5 to 1.5")
    for i, l in all_lines.items():
        t = said(l)
        if not NAME.match(i):
            bad.append(f"line {i!r}: use small letters, digits and -")
        if l.get("test") and not ready(who, l):
            bad.append(f"line {i}: {l['who']!r} has no voice yet")
        if re.search(r"[0-9]", t):
            bad.append(f"line {i}: write numbers as words")
        if re.search(r"[{}<>%\[\]*_#|\\]", t):
            bad.append(f"line {i}: no names to fill in, marks or codes in spoken text")
        if len(t) > MAX_CHARS:
            bad.append(f"line {i}: {len(t)} characters, at most {MAX_CHARS}; split it")
        if not re.search(r"[.!?][\"”]?\Z", t):
            bad.append(f"line {i}: end with . ! or ?")
    return bad


def recipe(l, c):
    """What was asked for: a change makes the recording stale. Package versions,
    default seeds and the checks' limits are left out on purpose: a new version
    of a tool must not throw away a line somebody has listened to and approved."""
    return sha(json.dumps([said(l), l["who"], l.get("seed"), c["ref_sha256"], c["ref_text"], c.get("speed", 1),
                           MODELS["copy"], MAX_TOKENS, FINISH, ENCODE], sort_keys=True).encode())


# ---- sound ----

# Speed moves pitch and pace together: under 1 is larger and slower.
FINISH = "aresample=48000,asetrate={rate},aresample=48000,loudnorm=I=-16:TP=-2,aresample=48000"
# The model speaks at 24000 samples a second: more in the MP3 would only be larger.
ENCODE = ["-ac", "1", "-ar", "24000", "-b:a", "40k"]


def finish(wav, mp3, speed):
    mp3.parent.mkdir(parents=True, exist_ok=True)
    part = mp3.with_name(mp3.stem + ".part.mp3")
    subprocess.run(["ffmpeg", "-v", "error", "-nostdin", "-y", "-i", str(wav), "-af", FINISH.format(rate=round(48000 * speed)),
                    *ENCODE, "-map_metadata", "-1", str(part)], check=True)
    part.replace(mp3)


# What the listener writes in another way, though it is the same word spoken.
SAME = {"mr": "mister", "ok": "okay", "color": "colour", "gray": "grey", "favorite": "favourite", "neighbor": "neighbour",
        "neighbors": "neighbours", "honor": "honour", "alright": "all right", "favor": "favour", "practice": "practise", "practiced": "practised", "practicing": "practising",
        "pajamas": "pyjamas", "armor": "armour", "plow": "plough", "ax": "axe", "whiskey": "whisky", "mom": "mum",
        "meter": "metre", "meters": "metres", "hmm": "hm", "neighborhood": "neighbourhood", "theater": "theatre",
        "wooly": "woolly", "ah": "aah"}

# "I am" and "I'm" are the same words, however they are written down.
SHORT = [(r"\bi'm\b", "i am"), (r"\b(you|we|they)'re\b", r"\1 are"), (r"\b(i|you|we|they)'ve\b", r"\1 have"),
         (r"\b(i|you|he|she|it|we|they)'ll\b", r"\1 will"), (r"\b(there|that|it|he|she|what|who|here|where)'s\b", r"\1 is"),
         (r"\b(do|does|did|is|are|was|were|has|have|had|would|could|should)n't\b", r"\1 not")]


def words(s):
    from num2words import num2words
    s = re.sub(r"\d[\d,]*", lambda m: " " + num2words(int(m[0].replace(",", ""))) + " ", s.lower().replace("’", "'"))
    for a, b in SHORT:
        s = re.sub(a, b, s)
    s = re.sub(r"[a-z]+", lambda m: SAME.get(m[0], m[0]), s)
    return re.findall(r"[a-z]+(?:'[a-z]+)*", s.replace("-", " "))


class Studio:
    def __init__(self, kind):
        os.environ["TORCH_FORCE_NO_WEIGHTS_ONLY_LOAD"] = "1"  # resemblyzer's own file is in the old format
        import torch
        torch.backends.mkldnn.enabled = False                 # it fails on Apple computers
        from huggingface_hub import snapshot_download
        from mlx_audio.stt.utils import load as load_stt
        from mlx_audio.tts.utils import load as load_tts
        from resemblyzer import VoiceEncoder
        get = lambda k: Path(snapshot_download(MODELS[k][0], revision=MODELS[k][1]))
        self.tts, self.stt, self.enc = load_tts(get(kind)), load_stt(get("hear")), VoiceEncoder("cpu", verbose=False)
        self.prints = {}

    def _save(self, parts, path):
        import numpy as np, soundfile as sf
        r = list(parts)
        path.parent.mkdir(parents=True, exist_ok=True)
        sf.write(str(path), np.concatenate([np.array(x.audio).reshape(-1) for x in r]), r[0].sample_rate)

    def copy(self, text, ref, ref_text, seed, path):
        import mlx.core as mx
        mx.random.seed(seed)
        self._save(self.tts.generate(text=text, ref_audio=str(ref), ref_text=ref_text, lang_code="english", max_tokens=MAX_TOKENS), path)

    def design(self, text, about, seed, path):
        import mlx.core as mx
        mx.random.seed(seed)
        self._save(self.tts.generate_voice_design(text=text, instruct=about, language="english", max_tokens=400), path)

    def hear(self, path):
        return self.stt.generate(str(path)).text.strip()

    def alike(self, a, b):
        from resemblyzer import preprocess_wav
        v = []
        for p in (a, b):
            k = sha(Path(p).read_bytes())
            if k not in self.prints:
                self.prints[k] = self.enc.embed_utterance(preprocess_wav(str(p)))
            v.append(self.prints[k])
        return float(v[0] @ v[1])


def same(a, b):
    """Whether two texts are the same words. Where one is cut in two is spelling: night-light, nightlight."""
    return "".join(words(a)) == "".join(words(b))


def make(st, l, c, raw):
    """Tries seeds until the words are right and the voice is the character's."""
    ref = HERE / "voices" / f"{l['who']}.wav"
    seeds = [l["seed"]] if "seed" in l else range(SEED, SEED + TRIES)
    for seed in seeds:
        st.copy(said(l), ref, c["ref_text"], seed, raw)
        heard, like = st.hear(raw), st.alike(raw, ref)
        ok = any(same(heard, w) for w in [said(l), *l.get("heard", [])]) and like >= l.get("alike", ALIKE)
        print(f"{l['id']} seed {seed}: {'ok ' if ok else 'BAD'} likeness {like:.2f} heard {heard!r}", flush=True)
        if ok:
            return {"seed": seed, "likeness": round(like, 2), "raw_sha256": sha(raw.read_bytes())}
    return None


# ---- commands ----

def cmd_check(a):
    who, ls = cast(), lines()
    bad = problems(who, ls)
    if not bad:
        man = load_json(OUT / "manifest.json") if (OUT / "manifest.json").exists() else {}
        real = {i: l for i, l in ls.items() if not l["test"] and ready(who, l)}
        for i, l in real.items():
            m, f = man.get(i), OUT / l["who"] / f"{i}.mp3"
            if not m:
                bad.append(f"line {i}: it is not recorded; run speech.py render")
            elif m["recipe"] != recipe(l, who[l["who"]]):
                bad.append(f"line {i}: the text or voice changed; run speech.py render")
            elif not f.exists() or sha(f.read_bytes()) != m["mp3_sha256"]:
                bad.append(f"line {i}: {f.relative_to(ROOT)} is missing or changed")
        want = {OUT / l["who"] / f"{i}.mp3" for i, l in real.items()}
        bad += [f"{f.relative_to(ROOT)}: no line uses it; delete it" for f in sorted(OUT.glob("**/*.mp3")) if f not in want]
        bad += [f"manifest: {i} is not a line" for i in man if i not in real]
    if bad:
        fail("\n  ".join([f"{len(bad)} problems"] + bad[:40] + ["..."] * (len(bad) > 40)))
    for n, k in sorted(waiting(who, ls).items()):
        print(f"speech: {n} has no voice yet; {k} lines are silent")
    print(f"speech: {sum(ready(who, l) for l in ls.values())} of {len(ls)} lines are good")


def locked():
    """What to put before a heavy command on a computer that shares its work."""
    tool = Path.home() / "bin" / "agentflow"
    return [str(tool), "lock", "run", "--name", "mac-heavy", "--wait", "3h", "--"] if tool.exists() else []


def turns(args, minutes=9):
    """Runs this tool's command again and again, a turn of some minutes each, until nothing is left. On a computer that shares
    its heavy work each turn waits for the lock, and others get theirs between two turns."""
    code = MORE
    while code == MORE:
        code = subprocess.run([*locked(), sys.executable, str(HERE / "speech.py"), *args, "--minutes", str(minutes)]).returncode
    return code


def cmd_render(a):
    if a.turns:
        sys.exit(turns(["render", *(["--who", *a.who] if a.who else []), *(["--retry"] if a.retry else [])]))
    began, who, ls = time.monotonic(), cast(), lines()
    if bad := problems(who, ls):
        fail("\n  ".join(bad))
    real = {i: l for i, l in ls.items() if not l["test"] and ready(who, l)}
    if a.only and a.only not in real:
        fail(f"no line {a.only!r} of a character with a voice")
    if none := set(a.who or []) - {l["who"] for l in real.values()}:
        fail(f"no line of {', '.join(sorted(none))}, or no approved voice")
    path = OUT / "manifest.json"
    was = load_json(path) if path.exists() else {}
    have = {}                       # recipe -> the bytes of a good MP3: a line that moved, or is said twice, is not made again
    for i, m in was.items():
        for f in OUT.glob(f"*/{i}.mp3"):
            if sha(b := f.read_bytes()) == m["mp3_sha256"]:
                have.setdefault(m["recipe"], (m, b))
    # Do this before loading a model: even a failed or interrupted repair must
    # not leave the manifest claiming an MP3 that is not present.
    man = {i: m for i, m in was.items() if i in real and (OUT / real[i]["who"] / f"{i}.mp3").is_file()}
    if path.exists():
        save_json(path, man)
    def stale(i, l):
        f, m = OUT / l["who"] / f"{i}.mp3", man.get(i)
        return a.force or not m or m["recipe"] != recipe(l, who[l["who"]]) or not f.exists() or sha(f.read_bytes()) != m["mp3_sha256"]
    todo = [(i, l) for i, l in real.items() if (not a.only or i == a.only) and (not a.who or l["who"] in a.who) and stale(i, l)]
    todo.sort(key=lambda x: x[1].get("hint", False))    # the talks first
    failed = load_json(LOST) if LOST.exists() else {}
    if a.retry or a.only or a.force:
        failed = {i: r for i, r in failed.items() if i not in dict(todo)}
    print(f"{len(todo)} lines to make")
    lost, left, st = [], 0, None
    for i, l in todo:
        c, raw = who[l["who"]], TRY / "raw" / f"{i}.wav"
        mp3, want = OUT / l["who"] / f"{i}.mp3", recipe(l, c)
        if want in have and not a.force:
            m, b = have[want]
            mp3.parent.mkdir(parents=True, exist_ok=True)
            mp3.write_bytes(b)
            man[i] = {**m, "text": l["text"]}
            save_json(path, man)
            continue
        if failed.get(i) == want:
            lost.append(i)
            continue
        if a.minutes and time.monotonic() - began > 60 * a.minutes:
            left += 1
            continue
        st = st or Studio("copy")
        got = make(st, l, c, raw)
        if not got:
            lost.append(i)
            failed[i] = want
            save_json(LOST, failed)
            continue
        finish(raw, mp3, c.get("speed", 1))
        man[i] = {**got, "recipe": want, "mp3_sha256": sha(mp3.read_bytes()), "text": l["text"]}
        have[want] = man[i], mp3.read_bytes()
        save_json(path, man)
    if not a.only and not a.who:
        want = {OUT / real[i]["who"] / f"{i}.mp3" for i in real}
        for f in OUT.glob("**/*.mp3"):
            if f not in want:                            # its line is gone
                f.unlink()
    if real or path.exists():
        save_json(path, man)
    if lost:
        print("no good take, give a seed or how it is said in spoken.json, or listen to bin/speech/raw:\n  " +
              "\n  ".join(f"{i}: {said(ls[i])}" for i in lost))
    if left:
        print(f"time is up: {left} lines are left; run it again")
        sys.exit(MORE)
    if lost:
        sys.exit(1)


def cmd_list(a):
    who, ls = cast(), lines()
    man = load_json(OUT / "manifest.json") if (OUT / "manifest.json").exists() else {}
    for i, l in ls.items():
        if not l["test"] and (not a.who or l["who"] == a.who):
            how = "recorded" if i in man and man[i]["recipe"] == recipe(l, who[l["who"]]) else "no voice" if not ready(who, l) else "to make"
            print(f"{how:9} {l['who']:20} {i}: {l['text']}" + (f"  [said: {l['say']}]" if "say" in l else ""))


def cmd_size(a):
    """The rest is worked out from its letters: every voice speaks about as many a second as those recorded."""
    ls = {i: l for i, l in lines().items() if not l["test"]}
    files = {f.stem: f.stat().st_size for f in OUT.glob("*/*.mp3") if f.stem in ls}
    if not files:
        fail("nothing is recorded yet")
    per = sum(files.values()) / sum(len(ls[i]["text"]) for i in files)
    for name, some in [("lines of the talks", {i: l for i, l in ls.items() if not l.get("hint")}), ("hints", {i: l for i, l in ls.items() if l.get("hint")}), ("all", ls)]:
        done = [i for i in some if i in files]
        rest = sum(len(l["text"]) for i, l in some.items() if i not in files) * per
        now = sum(files[i] for i in done)
        print(f"{name}: {len(done)} of {len(some)} recorded, {now / 1e6:.1f} MB; about {(now + rest) / 1e6:.1f} MB with all of them")


def cmd_reproduce(a):
    who, ls = cast(), {i: l for i, l in lines().items() if l["test"]}
    if bad := problems(who, ls):
        fail("\n  ".join(bad))
    st, off, new = Studio("copy"), [], {}
    for i, l in ls.items():
        if a.who and l["who"] not in a.who:
            continue
        if a.renew:                                      # the voice is a new one: its old seed says nothing
            l = {k: v for k, v in l.items() if k != "seed"}
        raw = TRY / "test" / f"{i}.wav"
        got = make(st, l, who[l["who"]], raw)
        finish(raw, raw.with_suffix(".mp3"), who[l["who"]].get("speed", 1))
        if not got:
            off.append(f"{i}: words or voice")
        elif a.renew:
            new[i] = got
        elif got["raw_sha256"] != l["raw_sha256"]:
            off.append(f"{i}: good, but not the same samples")
    if new:
        path = HERE / "lines" / "test.json"
        d = load_json(path)
        for l in d["lines"]:
            if l["id"] in new:
                l.update({k: new[l["id"]][k] for k in ("seed", "raw_sha256")})
        path.write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
    if off:
        fail("\n  ".join(["not reproduced"] + off))
    print(f"speech: {len(new)} test lines are renewed" if a.renew else f"speech: all {len(ls)} test lines came out the same, sample for sample")


def cmd_design(a):
    who = cast()
    c = who.get(a.name) or fail(f"add {a.name!r} to cast.json first, with about and ref_text")
    st = Studio("design")
    for k in range(a.takes):
        raw = TRY / "design" / f"{a.name}-{k}.wav"
        st.design(c["ref_text"], c["about"], a.seed + k, raw)
        finish(raw, raw.with_suffix(".mp3"), c.get("speed", 1))
        near = sorted(((st.alike(raw, HERE / "voices" / f"{n}.wav"), n) for n, o in who.items() if n != a.name and o.get("ref_sha256")), reverse=True)[:1]
        ok = words(st.hear(raw)) == words(c["ref_text"])
        note = f"nearest {near[0][1]} {near[0][0]:.2f}{' TOO ALIKE' if near[0][0] >= APART else ''}" if near else ""
        print(f"take {k}: words {'ok' if ok else 'BAD'} {note}  {raw.with_suffix('.mp3').relative_to(ROOT)}")
        save_json(raw.with_suffix(".json"), {"seed": a.seed + k, "about": c["about"], "ref_text": c["ref_text"],
                                             "words_ok": ok, "raw_sha256": sha(raw.read_bytes())})


def cmd_adopt(a):
    d = load_json(HERE / "cast.json")
    c = d["characters"].get(a.name) or fail(f"no character {a.name!r}")
    raw = TRY / "design" / f"{a.name}-{a.take}.wav"
    was = load_json(raw.with_suffix(".json"))
    if (was["about"], was["ref_text"]) != (c["about"], c["ref_text"]):
        fail("cast.json changed after this take was made; design again")
    if not was.get("words_ok"):
        fail("this take did not say the reference words; choose a take whose words are ok")
    b = raw.read_bytes()
    if sha(b) != was.get("raw_sha256"):
        fail("this take changed after it was checked; design again")
    (HERE / "voices" / f"{a.name}.wav").write_bytes(b)
    c.update(ref_sha256=sha(b), design_seed=was["seed"])
    c.pop("test", None)
    c.pop("todo", None)
    (HERE / "cast.json").write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
    print(f"{a.name} speaks with take {a.take}; its lines need render again")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    s = p.add_subparsers(dest="cmd", required=True)
    s.add_parser("check")
    s.add_parser("size")
    q = s.add_parser("list"); q.add_argument("--who")
    q = s.add_parser("reproduce"); q.add_argument("--renew", action="store_true"); q.add_argument("--who", nargs="*")
    q = s.add_parser("render"); q.add_argument("--only"); q.add_argument("--who", nargs="*"); q.add_argument("--force", action="store_true")
    q.add_argument("--minutes", type=float); q.add_argument("--retry", action="store_true")
    q.add_argument("--turns", action="store_true")
    q = s.add_parser("design"); q.add_argument("name"); q.add_argument("--takes", type=int, default=4); q.add_argument("--seed", type=int, default=100)
    q = s.add_parser("adopt"); q.add_argument("name"); q.add_argument("take", type=int)
    a = p.parse_args()
    globals()["cmd_" + a.cmd](a)


if __name__ == "__main__":
    main()
