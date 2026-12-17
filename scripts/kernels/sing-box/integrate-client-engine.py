#!/usr/bin/env python3
"""Stage the shared compiler beside the patched kernel (no generated JS)."""
from pathlib import Path
import shutil,sys,subprocess
root=Path(__file__).resolve().parents[2]
dest=Path.cwd()/'third_party/openbox-engine'
if dest.exists():shutil.rmtree(dest)
shutil.copytree(root/'core/engine',dest,ignore=shutil.ignore_patterns('*_test.go','cmd'))
subprocess.run([sys.argv[1],'mod','edit','-require=openbox/engine@v0.0.0','-replace=openbox/engine=./third_party/openbox-engine'],check=True)
subprocess.run([sys.argv[1],'mod','download','gopkg.in/yaml.v3'],check=True)
