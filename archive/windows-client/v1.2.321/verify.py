"""Preserve the published invocation for the personal-client source snapshot."""
from pathlib import Path
import runpy
import sys

here = Path(__file__).resolve().parent
sys.argv += ["--index", str(here)]
runpy.run_path(str(here.parents[1] / "verify.py"), run_name="__main__")
