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
  speech.py reproduce                      make the test lines again and compare them
  speech.py design NAME [--takes 4]        try voices for a new character of cast.json
  speech.py adopt NAME TAKE                keep one take as that character's voice
"""
import argparse, hashlib, json, os, re, subprocess, sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OUT = ROOT / "data" / "speech"            # finished lines: OUT/<character>/<id>.mp3
TRY = ROOT / "bin" / "speech"             # drafts, not in git
MODELS = {                                # name: (repository, exact revision)
    "copy": ("mlx-community/Qwen3-TTS-12Hz-1.7B-Base-8bit", "e7dd0585652209fa0d7783659aad4e8a324de11c"),
    "design": ("mlx-community/Qwen3-TTS-12Hz-1.7B-VoiceDesign-8bit", "f90d617701d9f7f4ca499291e0b57f2b3c2fd2ee"),
    "hear": ("mlx-community/whisper-large-v3-turbo-asr-fp16", "624c19c9af5603fa73b83bce14d4aeea96156d18"),
}
SEED, TRIES, MAX_TOKENS = 7, 6, 300
ALIKE = 0.75       # a line must be at least this like its character's voice
APART = 0.75       # two characters should be less alike than this
MAX_CHARS = 160
NAME = re.compile(r"[a-z0-9]+(-[a-z0-9]+)*\Z")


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


def lines(folder=HERE / "lines"):
    """Every line, id -> line. An id is unique over all the files."""
    out = {}
    for f in sorted(folder.glob("*.json")):
        d = load_json(f)
        for l in d["lines"]:
            if l["id"] in out:
                fail(f"{f.name}: line {l['id']!r} is there twice")
            out[l["id"]] = {**l, "test": d.get("test", False)}
    return out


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
        t = l["text"]
        if not NAME.match(i):
            bad.append(f"line {i!r}: use small letters, digits and -")
        if l["who"] not in who or not who[l["who"]].get("ref_sha256"):
            bad.append(f"line {i}: {l['who']!r} has no voice yet")
        if re.search(r"[0-9]", t):
            bad.append(f"line {i}: write numbers as words")
        if re.search(r"[{}<>%\[\]*_#|\\]", t):
            bad.append(f"line {i}: no names to fill in, marks or codes in spoken text")
        if len(t) > MAX_CHARS:
            bad.append(f"line {i}: {len(t)} characters, at most {MAX_CHARS}; split it")
        if not re.search(r"[.!?]\Z", t):
            bad.append(f"line {i}: end with . ! or ?")
    return bad


def recipe(l, c):
    """What was asked for: a change makes the recording stale. Package versions,
    default seeds and the checks' limits are left out on purpose: a new version
    of a tool must not throw away a line somebody has listened to and approved."""
    return sha(json.dumps([l["text"], l["who"], l.get("seed"), c["ref_sha256"], c["ref_text"], c.get("speed", 1),
                           MODELS["copy"], MAX_TOKENS, FINISH], sort_keys=True).encode())


# ---- sound ----

# Speed moves pitch and pace together: under 1 is larger and slower.
FINISH = "aresample=48000,asetrate={rate},aresample=48000,loudnorm=I=-16:TP=-2,aresample=48000"


def finish(wav, mp3, speed):
    mp3.parent.mkdir(parents=True, exist_ok=True)
    part = mp3.with_name(mp3.stem + ".part.mp3")
    subprocess.run(["ffmpeg", "-v", "error", "-nostdin", "-y", "-i", str(wav), "-af", FINISH.format(rate=round(48000 * speed)),
                    "-ac", "1", "-b:a", "64k", "-map_metadata", "-1", str(part)], check=True)
    part.replace(mp3)


def words(s):
    from num2words import num2words
    s = re.sub(r"\d[\d,]*", lambda m: " " + num2words(int(m[0].replace(",", ""))) + " ", s.lower().replace("’", "'"))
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


def make(st, l, c, raw):
    """Tries seeds until the words are right and the voice is the character's."""
    ref = HERE / "voices" / f"{l['who']}.wav"
    seeds = [l["seed"]] if "seed" in l else range(SEED, SEED + TRIES)
    for seed in seeds:
        st.copy(l["text"], ref, c["ref_text"], seed, raw)
        heard, like = st.hear(raw), st.alike(raw, ref)
        ok = words(heard) == words(l["text"]) and like >= ALIKE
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
        real = {i: l for i, l in ls.items() if not l["test"]}
        for i, l in real.items():
            m, f = man.get(i), OUT / l["who"] / f"{i}.mp3"
            if not m or m["recipe"] != recipe(l, who[l["who"]]):
                bad.append(f"line {i}: the text or voice changed; run speech.py render")
            elif not f.exists() or sha(f.read_bytes()) != m["mp3_sha256"]:
                bad.append(f"line {i}: {f.relative_to(ROOT)} is missing or changed")
        want = {OUT / l["who"] / f"{i}.mp3" for i, l in real.items()}
        bad += [f"{f.relative_to(ROOT)}: no line uses it; delete it" for f in sorted(OUT.glob("**/*.mp3")) if f not in want]
        bad += [f"manifest: {i} is not a line" for i in man if i not in real]
    if bad:
        fail("\n  ".join([f"{len(bad)} problems"] + bad))
    print(f"speech: {len(who)} characters and {len(ls)} lines are good")


def cmd_render(a):
    who, ls = cast(), lines()
    if bad := problems(who, ls):
        fail("\n  ".join(bad))
    if a.only and a.only not in ls:
        fail(f"no line {a.only!r}")
    real = {i: l for i, l in ls.items() if not l["test"]}
    path = OUT / "manifest.json"
    man = {i: m for i, m in (load_json(path) if path.exists() else {}).items() if i in real}
    # Do this before loading a model: even a failed or interrupted repair must
    # not leave the manifest claiming an MP3 that is not present.
    man = {i: m for i, m in man.items() if (OUT / real[i]["who"] / f"{i}.mp3").is_file()}
    if path.exists():
        save_json(path, man)
    def stale(i, l):
        f, m = OUT / l["who"] / f"{i}.mp3", man.get(i)
        return a.force or not m or m["recipe"] != recipe(l, who[l["who"]]) or not f.exists() or sha(f.read_bytes()) != m["mp3_sha256"]
    todo = [(i, l) for i, l in real.items() if (not a.only or i == a.only) and stale(i, l)]
    print(f"{len(todo)} lines to make")
    lost, st = [], Studio("copy") if todo else None
    for i, l in todo:
        c, raw = who[l["who"]], TRY / "raw" / f"{i}.wav"
        got, mp3 = make(st, l, c, raw), OUT / l["who"] / f"{i}.mp3"
        if not got:
            lost.append(i)
            continue
        finish(raw, mp3, c.get("speed", 1))
        man[i] = {**got, "recipe": recipe(l, c), "mp3_sha256": sha(mp3.read_bytes()), "text": l["text"]}
        save_json(path, man)
    if real or path.exists():
        save_json(path, man)
    if lost:
        fail("no good take, change the words or listen to bin/speech/raw: " + ", ".join(lost))


def cmd_reproduce(a):
    who, ls = cast(), {i: l for i, l in lines().items() if l["test"]}
    if bad := problems(who, ls):
        fail("\n  ".join(bad))
    st, off = Studio("copy"), []
    for i, l in ls.items():
        raw = TRY / "test" / f"{i}.wav"
        got = make(st, l, who[l["who"]], raw)
        finish(raw, raw.with_suffix(".mp3"), who[l["who"]].get("speed", 1))
        if not got:
            off.append(f"{i}: words or voice")
        elif got["raw_sha256"] != l["raw_sha256"]:
            off.append(f"{i}: good, but not the same samples")
    if off:
        fail("\n  ".join(["not reproduced"] + off))
    print(f"speech: all {len(ls)} test lines came out the same, sample for sample")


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
    (HERE / "cast.json").write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n")
    print(f"{a.name} speaks with take {a.take}; its lines need render again")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    s = p.add_subparsers(dest="cmd", required=True)
    s.add_parser("check")
    s.add_parser("reproduce")
    q = s.add_parser("render"); q.add_argument("--only"); q.add_argument("--force", action="store_true")
    q = s.add_parser("design"); q.add_argument("name"); q.add_argument("--takes", type=int, default=4); q.add_argument("--seed", type=int, default=100)
    q = s.add_parser("adopt"); q.add_argument("name"); q.add_argument("take", type=int)
    a = p.parse_args()
    globals()["cmd_" + a.cmd](a)


if __name__ == "__main__":
    main()
