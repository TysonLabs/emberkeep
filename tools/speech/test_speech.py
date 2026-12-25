import importlib.util
import json
import sys
import tempfile
import types
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock


SPEC = importlib.util.spec_from_file_location("speech_tool", Path(__file__).with_name("speech.py"))
speech = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(speech)


class SpeechTests(unittest.TestCase):
    def test_only_what_was_asked_for_makes_a_line_stale(self):
        line = {"id": "hello", "who": "pip", "text": "Hello."}
        character = {"ref_sha256": "voice", "ref_text": "Hello there.", "speed": 1}
        was = speech.recipe(line, character)
        for l, c in [({**line, "text": "Hi."}, character), ({**line, "seed": 9}, character),
                     (line, {**character, "ref_sha256": "new"}), (line, {**character, "speed": 0.9})]:
            self.assertNotEqual(was, speech.recipe(l, c))
        with mock.patch.object(speech, "MODELS", {**speech.MODELS, "copy": ("other", "1")}):
            self.assertNotEqual(was, speech.recipe(line, character))
        # Tool versions and limits may move without losing approved lines.
        with mock.patch.object(speech, "HERE", Path("/none")), mock.patch.object(speech, "ALIKE", 0.8):
            self.assertEqual(was, speech.recipe(line, character))

    def test_failed_render_drops_manifest_entry_for_missing_mp3(self):
        line = {"id": "hello", "who": "pip", "text": "Hello.", "test": False}
        character = {"ref_sha256": "voice", "ref_text": "Hello there.", "speed": 1}
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory) / "data" / "speech"
            out.mkdir(parents=True)
            manifest = out / "manifest.json"
            manifest.write_text(json.dumps({"hello": {
                "recipe": speech.recipe(line, character), "mp3_sha256": "missing"
            }}))
            args = SimpleNamespace(only=None, who=None, force=False, retry=False, minutes=None, turns=False)
            with (mock.patch.object(speech, "OUT", out),
                  mock.patch.object(speech, "LOST", Path(directory) / "failed.json"),
                  mock.patch.object(speech, "cast", return_value={"pip": character}),
                  mock.patch.object(speech, "lines", return_value={"hello": line}),
                  mock.patch.object(speech, "problems", return_value=[]),
                  mock.patch.object(speech, "Studio", return_value=object()),
                  mock.patch.object(speech, "make", return_value=None)):
                with self.assertRaises(SystemExit):
                    speech.cmd_render(args)
            self.assertEqual({}, json.loads(manifest.read_text()))

    def test_adopt_rejects_bad_or_changed_take(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            here = root / "tools" / "speech"
            design = root / "bin" / "speech" / "design"
            (here / "voices").mkdir(parents=True)
            design.mkdir(parents=True)
            cast = {"characters": {"pip": {"about": "bright", "ref_text": "Hello."}}}
            (here / "cast.json").write_text(json.dumps(cast))
            raw = design / "pip-0.wav"
            raw.write_bytes(b"bad take")
            raw.with_suffix(".json").write_text(json.dumps({
                "seed": 1, "about": "bright", "ref_text": "Hello.",
                "words_ok": False, "raw_sha256": speech.sha(raw.read_bytes()),
            }))
            with mock.patch.object(speech, "HERE", here), mock.patch.object(speech, "TRY", root / "bin" / "speech"):
                with self.assertRaises(SystemExit):
                    speech.cmd_adopt(SimpleNamespace(name="pip", take=0))
                raw.with_suffix(".json").write_text(json.dumps({
                    "seed": 1, "about": "bright", "ref_text": "Hello.",
                    "words_ok": True, "raw_sha256": speech.sha(b"different take"),
                }))
                with self.assertRaises(SystemExit):
                    speech.cmd_adopt(SimpleNamespace(name="pip", take=0))
            self.assertFalse((here / "voices" / "pip.wav").exists())

    def test_quests_give_the_lines_and_their_ids(self):
        with tempfile.TemporaryDirectory() as directory:
            d = Path(directory)
            quests, own, spoken = d / "quests", d / "lines", d / "spoken.json"
            quests.mkdir(), own.mkdir()
            (quests / "cast.json").write_text("{}")
            (quests / "tea.json").write_text(json.dumps({"id": "tea", "talks": [{"id": "two_cups", "lines": [
                {"who": "pip", "text": "Tea!"}, {"who": "you", "text": "Yes."}, {"who": "smith", "text": "AAAH!"}],
                "choices": [{"id": "milk", "text": "Milk?"}]}],
                "steps": [{"id": "pour", "hints": {"nudge": "Pour it.", "show": "Pour it here."}}]}))
            spoken.write_text(json.dumps({"lines": {"tea-two_cups-3": {"text": "AAAH!", "say": "Ah!"}}}))
            ls = speech.lines(own, quests, spoken)
            self.assertEqual(["tea-two_cups-1", "tea-two_cups-3", "hero-tea-two_cups-milk", "tea-pour-nudge", "tea-pour-show"], list(ls))
            self.assertEqual("Ah!", speech.said(ls["tea-two_cups-3"]))
            who = {"pip": {"ref_sha256": "x"}, "smith": {"ref_sha256": "y", "test": True}}
            self.assertEqual({"smith": 1, "hero": 1}, speech.waiting(who, ls))   # a test voice is no approved one
            self.assertEqual([], [b for b in speech.problems({}, ls)])
            # How a line is said was written for its words: other words need another look.
            spoken.write_text(json.dumps({"lines": {"tea-two_cups-3": {"text": "OH!", "say": "Ah!"}}}))
            with self.assertRaises(SystemExit):
                speech.lines(own, quests, spoken)

    def test_the_words_for_a_home_world_are_lines_of_their_own(self):
        with tempfile.TemporaryDirectory() as directory:
            d = Path(directory)
            (d / "tea.json").write_text(json.dumps({"id": "tea", "talks": [{"id": "cup", "lines": [
                {"who": "smith", "text": "By the well!", "home": "By the wall!"}, {"who": "pip", "text": "Mine.", "speech": "own", "home": "Ours."}]}],
                "steps": [{"id": "pour", "hints": {"nudge": "Pour it.", "show": "Up the stair."}, "home": {"objective": "Pour.", "show": "Past the wall."}}]}))
            got = [(l["id"], l["who"], l["text"]) for l in speech.quest_lines(d)]
            self.assertEqual([("tea-cup-1", "smith", "By the well!"), ("tea-cup-1-home", "smith", "By the wall!"), ("own", "pip", "Mine."), ("own-home", "pip", "Ours."),
                              ("tea-pour-nudge", "pip", "Pour it."), ("tea-pour-show", "pip", "Up the stair."), ("tea-pour-show-home", "pip", "Past the wall.")], got)

    def check(self, line, text, made=True):
        """What `check` says of one recorded line whose text is now another."""
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory) / "data" / "speech"
            (out / "pip").mkdir(parents=True)
            character = {"ref_sha256": "voice", "ref_text": "Hello there."}
            if made:
                (out / "pip" / "a-b-1.mp3").write_bytes(b"sound")
                (out / "manifest.json").write_text(json.dumps({"a-b-1": {"recipe": speech.recipe(line, character), "mp3_sha256": speech.sha(b"sound")}}))
            now = {"a-b-1": {**line, "text": text}, "a-b-2": {"id": "a-b-2", "who": "onion", "text": "Hello.", "test": False}}
            with (mock.patch.object(speech, "OUT", out), mock.patch.object(speech, "ROOT", Path(directory)),
                  mock.patch.object(speech, "cast", return_value={"pip": character}),
                  mock.patch.object(speech, "lines", return_value=now),
                  mock.patch.object(speech, "problems", return_value=[])):
                speech.cmd_check(None)

    def test_check_fails_when_text_and_recording_differ(self):
        line = {"id": "a-b-1", "who": "pip", "text": "Hello.", "test": False}
        self.check(line, "Hello.")                       # and the onion, who has no voice, fails nothing
        with self.assertRaises(SystemExit):
            self.check(line, "Hello you.")
        with self.assertRaises(SystemExit):
            self.check(line, "Hello.", made=False)

    def test_the_text_of_the_page_gives_the_choices(self):
        spec = importlib.util.spec_from_file_location("choose", Path(__file__).with_name("choose.py"))
        choose = importlib.util.module_from_spec(spec)
        with mock.patch.dict(sys.modules, {"speech": speech}):
            spec.loader.exec_module(choose)
        book = choose.books(sorted(Path(__file__).parent.glob("auditions/auditions*.json")))
        got = choose.read("The Captain: A\nThe Gate Guardian (with the scarf): B\nThe Ghost: not chosen\n", book)
        self.assertEqual({"captain", "gate_guardian"}, set(got))
        self.assertIn("woman", choose.read("The Captain: B", book)["captain"][1]["about"])
        for bad in ("The Captain: C", "The Baker: A"):
            with self.assertRaises(SystemExit):
                choose.read(bad, book)

    def test_words_do_not_collapse_contractions(self):
        num2words = types.ModuleType("num2words")
        num2words.num2words = str
        with mock.patch.dict(sys.modules, {"num2words": num2words}):
            self.assertNotEqual(speech.words("We'll go."), speech.words("Well go."))
            self.assertEqual(speech.words("We'll go."), speech.words("We’ll go!"))
            self.assertEqual(speech.words("She said 'go'."), speech.words("She said go."))


if __name__ == "__main__":
    unittest.main()
