"""Regression for the arm64 callback-frame crash seen on a physical iPhone."""
import importlib.util
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("cgo_align", HERE / "cgo-align.py")
alignment = importlib.util.module_from_spec(spec)
spec.loader.exec_module(alignment)


class CallbackAlignmentTest(unittest.TestCase):
    def test_generated_frame_keeps_offsets_and_gains_pointer_alignment(self):
        go = os.environ.get("OPENBOX_GO_BINARY", shutil.which("go"))
        cc = shutil.which("cc")
        if not go or not cc:
            self.skipTest("Go and a C compiler are required")
        with tempfile.TemporaryDirectory() as folder:
            work = Path(folder)
            source = work / "callback.go"
            source.write_text('''package callback
/*
#include <stdint.h>
typedef struct { void *ptr; int len; } nstring;
*/
import "C"
//export RouteResult
func RouteResult(ref C.int32_t, input C.nstring) (C.nstring, C.int32_t) { return input, ref }
''')
            subprocess.run([go, "tool", "cgo", "-objdir", str(work), str(source)], check=True, cwd=work)
            generated = work / "_cgo_export.c"
            original = generated.read_text()
            assertion = '_Static_assert(_Alignof(_cgo_argtype) >= _Alignof(void *), "unaligned callback frame");'
            marker = "_cgo_argtype _cgo_a = _cgo_zero;"
            self.assertIn(marker, original)
            # The same layout emitted by the pinned cgo compiler fails this
            # real compiler check before the fix and passes after it.
            generated.write_text(original.replace(marker, marker + assertion))
            command = [cc, "-c", str(generated), "-o", str(work / "callback.o")]
            before = subprocess.run(command, capture_output=True, text=True)
            self.assertNotEqual(0, before.returncode)
            self.assertIn("unaligned callback frame", before.stderr)
            aligned = alignment.align_export_frames(original)
            self.assertNotEqual(original, aligned)
            self.assertEqual(aligned, alignment.align_export_frames(aligned))
            generated.write_text(aligned.replace(marker, marker + assertion))
            subprocess.run(command, check=True, capture_output=True)
            # Padding and the Go frame size passed to crosscall2 stay intact.
            self.assertEqual(original.split("crosscall2(")[-1], aligned.split("crosscall2(")[-1])

    def test_wrapper_cache_identity_and_output(self):
        with tempfile.TemporaryDirectory() as folder:
            work = Path(folder)
            tool = work / "cgo"
            tool.write_text('''#!/usr/bin/env python3
import pathlib, sys
if sys.argv[1:] == ["-V=full"]:
    print("cgo version go1.25.5")
else:
    pathlib.Path(sys.argv[2], "_cgo_export.c").write_text("} __attribute__((__packed__)) _cgo_argtype;")
''')
            tool.chmod(0o755)
            wrapper = HERE / "cgo-align.py"
            version = subprocess.check_output([str(wrapper), str(tool), "-V=full"], text=True)
            self.assertIn("openbox-align=", version)
            subprocess.run([str(wrapper), str(tool), "-objdir", str(work)], check=True)
            self.assertIn("__aligned__(sizeof(void *))", (work / "_cgo_export.c").read_text())


if __name__ == "__main__":
    unittest.main()
