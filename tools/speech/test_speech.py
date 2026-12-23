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
            args = SimpleNamespace(only=None, force=False)
            with (mock.patch.object(speech, "OUT", out),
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

    def test_words_do_not_collapse_contractions(self):
        num2words = types.ModuleType("num2words")
        num2words.num2words = str
        with mock.patch.dict(sys.modules, {"num2words": num2words}):
            self.assertNotEqual(speech.words("We'll go."), speech.words("Well go."))
            self.assertEqual(speech.words("We'll go."), speech.words("We’ll go!"))
            self.assertEqual(speech.words("She said 'go'."), speech.words("She said go."))


if __name__ == "__main__":
    unittest.main()
