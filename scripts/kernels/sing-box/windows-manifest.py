#!/usr/bin/env python3
"""BUILD-INFO.json for the Windows desktop client kernel (build-windows.sh): openbox-core.exe = the router's cmd/sing-box
entry from the same patched tree, plus the `openbox` subcommands (clients/core/_entry + clients/core/obclient).
Same structure as darwin-manifest.py (kept as its own file so either can change without invalidating the other's builds).

Kept apart from manifest.py on purpose: manifest.py's own hash is part of every router / libbox build record, so
changing it would fail `manifest.py verify` for kernels that are already built. kernel_inputs here is computed exactly
like manifest.py does, so `manifest.py compare <router bundle> <this bundle>` proves both are the same kernel.

  windows-manifest.py create <bundle> <amd64> <version> <go>
  windows-manifest.py verify <bundle> <amd64> <version>
"""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
# 和 manifest.py 一致:决定内核代码的是补丁、新增的 .go、versions.sh、prepare-source.sh
KERNEL_FILES = ('versions.sh', 'prepare-source.sh')
SING_REPLACE = './third_party/sing-patched'
WIREGUARD_REPLACE = './third_party/wireguard-patched'
CLIENT_DIR = ROOT / 'clients/core/obclient'
ENTRY = ROOT / 'clients/core/_entry/cmd_openbox.go'
# PE 文件头里的机器类型(x64)
PE_MACHINES = {'amd64': 0x8664}


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def kernel_inputs():
    return {p.name: sha(p) for p in sorted(HERE.iterdir())
            if p.is_file() and (p.suffix in ('.patch', '.go') or p.name in KERNEL_FILES)}


def builder_inputs():
    return {name: sha(HERE / name) for name in ('build-windows.sh', 'windows-manifest.py')}


def client_inputs():
    return {p.name: sha(p) for p in sorted(CLIENT_DIR.glob('*.go')) if not p.name.endswith('_test.go')} | {
        str(p.relative_to(ROOT)): sha(p) for p in sorted((ROOT / 'core/engine').rglob('*'))
        if p.is_file() and 'cmd' not in p.parts and (p.suffix in ('.go','.json') and not p.name.endswith('_test.go') or p.name in ('go.mod','go.sum'))
    } | {'integrate-client-engine.py': sha(HERE / 'integrate-client-engine.py')}


def pinned_go():
    match = re.search(r'^SINGBOX_GO_VERSION="([^"]+)"', (HERE / 'versions.sh').read_text(), re.M)
    assert match, 'versions.sh has no SINGBOX_GO_VERSION'
    return match.group(1)


def go_release(text):
    match = re.search(r'\bgo(\d+\.\d+(?:\.\d+)?)\b', text)
    return match.group(1) if match else ''


def tags():
    return os.environ['SINGBOX_BUILD_TAGS'].split(',')


def check_pe(path, arch):
    data = Path(path).read_bytes()[:4096]
    assert data[:2] == b'MZ', 'Expected a Windows PE executable'
    offset = int.from_bytes(data[0x3C:0x40], 'little')
    assert data[offset:offset + 4] == b'PE\0\0', 'Expected a Windows PE executable'
    assert int.from_bytes(data[offset + 4:offset + 6], 'little') == PE_MACHINES[arch], 'Wrong kernel architecture'


def main(mode, args):
    bundle_arg, arch, version = args[:3]
    assert arch in PE_MACHINES, f'Unknown architecture: {arch}'
    bundle = Path(bundle_arg)
    binary = bundle / 'openbox-core.exe'
    check_pe(binary, arch)
    if mode == 'create':
        go = args[3]
        build = subprocess.check_output([go, 'version', '-m', str(binary)], text=True)
        for item in (f"-tags={os.environ['SINGBOX_BUILD_TAGS']}", 'CGO_ENABLED=0', 'GOOS=windows', f'GOARCH={arch}',
                     '-trimpath=true'):
            assert item in build, f'Missing build feature: {item}'
        assert f'=>\t{SING_REPLACE}\t' in build, f'sing dependency is not the in-tree {SING_REPLACE}; build via prepare-source.sh'
        assert f'=>\t{WIREGUARD_REPLACE}\t' in build, f'WireGuard dependency is not the in-tree {WIREGUARD_REPLACE}; build via prepare-source.sh'
        assert version.encode() in binary.read_bytes(), f'Binary does not carry version {version}'
        manifest = {
            'version': version,
            'upstream_source_sha256': os.environ['SINGBOX_SOURCE_SHA256'],
            'kernel_inputs': kernel_inputs(),
            'builder': builder_inputs(),
            'openbox_commit': subprocess.check_output(['git', '-C', str(ROOT), 'rev-parse', 'HEAD'], text=True).strip(),
            'go_version': subprocess.check_output([go, 'version'], text=True).strip(),
            'build_tags': tags(),
            'target': f'windows-{arch}',
            'arch': arch,
            'binary_sha256': sha(binary),
            'cgo_enabled': False,
            'client_dir': os.path.relpath(CLIENT_DIR, ROOT),
            'client_inputs': client_inputs(),
            'entry_sha256': sha(ENTRY),
            'go_build_information': build,
        }
        (bundle / 'BUILD-INFO.json').write_text(json.dumps(manifest, indent=2) + '\n')
        return
    manifest = json.loads((bundle / 'BUILD-INFO.json').read_text())
    assert manifest.get('version') == version, 'Kernel version mismatch'
    assert manifest['kernel_inputs'] == kernel_inputs(), \
        'Kernel inputs (patches / versions.sh / prepare-source.sh) differ from this checkout; rebuild the kernel'
    assert manifest['builder'] == builder_inputs(), 'build-windows.sh or windows-manifest.py changed since this build; rebuild'
    assert manifest['upstream_source_sha256'] == os.environ['SINGBOX_SOURCE_SHA256'], 'Upstream source mismatch'
    assert manifest['build_tags'] == tags(), 'Kernel feature set differs from versions.sh; rebuild the kernel'
    assert go_release(manifest['go_version']) == pinned_go(), 'Kernel was built with a different Go than versions.sh pins'
    assert manifest['arch'] == arch, 'Kernel architecture mismatch'
    assert manifest['binary_sha256'] == sha(binary), 'Kernel binary checksum mismatch'
    assert manifest['client_inputs'] == client_inputs(), 'Client Go sources changed since this build; rebuild'
    assert manifest['entry_sha256'] == sha(ENTRY), 'openbox subcommand entry changed since this build; rebuild'
    assert (bundle / 'LICENSE').is_file(), 'Missing kernel license'
    print(f'Verified locally built desktop kernel: {version} windows-{arch} {manifest["binary_sha256"]}')


if __name__ == '__main__':
    if len(sys.argv) < 2 or sys.argv[1] not in ('create', 'verify'):
        raise SystemExit(__doc__)
    main(sys.argv[1], sys.argv[2:])
