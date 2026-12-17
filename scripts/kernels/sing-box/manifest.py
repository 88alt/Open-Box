#!/usr/bin/env python3
"""Record and verify what a kernel artifact was built from.

Every Open-Box kernel — the router binary (build.sh) and the client library (build-libbox.sh) — is built from the
same patched source tree (prepare-source.sh). BUILD-INFO.json next to each artifact records:
  kernel_inputs  hashes of what decides the kernel code: the patches, the added .go files, versions.sh and
                 prepare-source.sh. Adding or changing a client build script does not touch these.
  builder        hashes of this target's own build script and of this file.
`compare A B` checks that two artifacts are the same kernel (docs/superpowers/specs/2026-09-27-client-kernel-sync.md).

  manifest.py create        <bundle> <amd64|arm64> <version> <source> <go>   router binary (build.sh)
  manifest.py verify        <bundle> <amd64|arm64> <version>
  manifest.py create-libbox <bundle> <target> <version> <go> [client-dir]  client library (build-libbox.sh)
  manifest.py verify-libbox <bundle> <target> <version>
  manifest.py compare       <BUILD-INFO.json | bundle> <BUILD-INFO.json | bundle>
"""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import zipfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
KERNEL_FILES = ('versions.sh', 'prepare-source.sh')
# 两个产物是不是同一个内核,就看这几项(外加 Go 版本号)
SAME_KERNEL_KEYS = ('version', 'upstream_source_sha256', 'kernel_inputs', 'build_tags')
# prepare-source.sh 把 sing 依赖补丁放在源码树里的固定位置;构建信息里不是它,就不是按共用源码树编的
SING_REPLACE = './third_party/sing-patched'
WIREGUARD_REPLACE = './third_party/wireguard-patched'
# 客户端库的目标 → aar 里的 .so、ELF 机器号、GOOS / GOARCH
LIBBOX_TARGETS = {'android-arm64': ('jni/arm64-v8a/libbox.so', 183, 'android', 'arm64')}
# iOS:gomobile 出的是静态框架(c-archive),go version -m 读不到构建信息;按真机那片的库文件和整个
# xcframework 的文件摘要记,另核对库里带着版本号(-X 注入)。多出来的标签(with_low_memory)单独记在 extra_tags,
# build_tags 仍是 versions.sh 那组,compare 时和路由器内核比的是同一组
IOS_LIBRARY = 'ios-arm64/Libbox.framework/Versions/A/Libbox'


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def kernel_inputs():
    return {p.name: sha(p) for p in sorted(HERE.iterdir())
            if p.is_file() and (p.suffix in ('.patch', '.go') or p.name in KERNEL_FILES)}


def builder_inputs(script):
    names = [script, 'manifest.py']
    if script == 'build-libbox.sh':
        names.append('cgo-align.py')
    return {name: sha(HERE / name) for name in names}


def filter_inputs():
    base = ROOT / 'clients/filter'
    quickjs_dir = base / 'quickjs'
    quickjs_files = {str(p.relative_to(ROOT)): sha(p) for p in sorted(quickjs_dir.glob('*'))
                     if p.is_file()} if quickjs_dir.is_dir() else {}
    return {str(p.relative_to(ROOT)): sha(p) for p in sorted(base.glob('*'))
            if p.is_file() and (p.suffix == '.go' and not p.name.endswith('_test.go') or p.name in ('go.mod','go.sum'))} | quickjs_files | {
        'scripts/singbox-tcp-dns-hotfix/integrate-content-filter.py': sha(HERE / 'integrate-content-filter.py')}


def client_inputs(client_dir):
    if not client_dir:
        return {}
    base = Path(client_dir)
    return {p.name: sha(p) for p in sorted(base.glob('*.go')) if not p.name.endswith('_test.go')} | {
        str(p.relative_to(ROOT)): sha(p) for p in sorted((ROOT / 'core/engine').rglob('*'))
        if p.is_file() and 'cmd' not in p.parts and (p.suffix in ('.go', '.json') and not p.name.endswith('_test.go') or p.name in ('go.mod','go.sum'))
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


def check_elf(path, machine):
    header = Path(path).read_bytes()[:20]
    assert header[:6] == b'\x7fELF\x02\x01', 'Expected a 64-bit little-endian ELF'
    assert int.from_bytes(header[18:20], 'little') == machine, 'Wrong kernel architecture'


def check_build(build, required):
    for item in required:
        assert item in build, f'Missing build feature: {item}'
    assert f'=>\t{SING_REPLACE}\t' in build, f'sing dependency is not the in-tree {SING_REPLACE}; build via prepare-source.sh'
    assert f'=>\t{WIREGUARD_REPLACE}\t' in build, f'WireGuard dependency is not the in-tree {WIREGUARD_REPLACE}; build via prepare-source.sh'


def new_manifest(version, go, build, script, extra):
    return {
        'version': version,
        'upstream_source_sha256': os.environ['SINGBOX_SOURCE_SHA256'],
        'kernel_inputs': kernel_inputs(),
        'builder': builder_inputs(script),
        'openbox_commit': subprocess.check_output(['git', '-C', str(ROOT), 'rev-parse', 'HEAD'], text=True).strip(),
        'go_version': subprocess.check_output([go, 'version'], text=True).strip(),
        'build_tags': tags(),
        **extra,
        'go_build_information': build,
    }


def verify_common(manifest, version, script):
    assert manifest.get('version') == version, 'Kernel version mismatch'
    assert 'kernel_inputs' in manifest, 'BUILD-INFO.json predates prepare-source.sh; rebuild the kernel'
    assert manifest['kernel_inputs'] == kernel_inputs(), \
        'Kernel inputs (patches / versions.sh / prepare-source.sh) differ from this checkout; rebuild the kernel'
    assert manifest['builder'] == builder_inputs(script), f'{script} or manifest.py changed since this build; rebuild'
    assert manifest['upstream_source_sha256'] == os.environ['SINGBOX_SOURCE_SHA256'], 'Upstream source mismatch'
    assert manifest['build_tags'] == tags(), 'Kernel feature set differs from versions.sh; rebuild the kernel'
    assert go_release(manifest['go_version']) == pinned_go(), 'Kernel was built with a different Go than versions.sh pins'


def load(path):
    path = Path(path)
    return json.loads((path / 'BUILD-INFO.json' if path.is_dir() else path).read_text())


def router(mode, args):
    bundle_arg, arch, version = args[:3]
    bundle = Path(bundle_arg)
    binary = bundle / 'sing-box'
    check_elf(binary, {'amd64': 62, 'arm64': 183}[arch])
    subprocess.run([sys.executable, str(HERE.parent / 'dt-needed.py'), '--assert-static', str(binary)], check=True)
    if mode == 'create':
        go = args[4]
        build = subprocess.check_output([go, 'version', '-m', str(binary)], text=True)
        check_build(build, (f"-tags={os.environ['SINGBOX_BUILD_TAGS']}", 'CGO_ENABLED=0', 'GOOS=linux', f'GOARCH={arch}',
                            '-trimpath=true'))
        manifest = new_manifest(version, go, build, 'build.sh', {
            'target': f'linux-{arch}', 'arch': arch, 'binary_sha256': sha(binary), 'cgo_enabled': False, 'static': True,
        })
        (bundle / 'BUILD-INFO.json').write_text(json.dumps(manifest, indent=2) + '\n')
        return
    manifest = load(bundle)
    verify_common(manifest, version, 'build.sh')
    assert manifest['arch'] == arch, 'Kernel architecture mismatch'
    assert manifest['binary_sha256'] == sha(binary), 'Kernel binary checksum mismatch'
    assert manifest['cgo_enabled'] is False and manifest['static'] is True, 'Expected the pure-Go static build'
    assert (bundle / 'LICENSE').is_file(), 'Missing kernel license'
    print(f'Verified locally built kernel: {version} {arch} {manifest["binary_sha256"]}')


def xcframework_files(framework):
    return {str(p.relative_to(framework)): sha(p) for p in sorted(framework.rglob('*'))
            if p.is_file() and not p.is_symlink()}


def libbox_ios(mode, args):
    bundle_arg, target, version = args[:3]
    bundle = Path(bundle_arg)
    framework = bundle / 'Libbox.xcframework'
    library = framework / IOS_LIBRARY
    # 真机那片是只有 arm64 一种架构的通用二进制(cafebabe),里面是静态归档
    head = library.read_bytes()[:8]
    assert head[:4] == b'\xca\xfe\xba\xbe' or head == b'!<arch>\n', 'Expected the static iOS framework library'
    if mode == 'create':
        go = args[3]
        client_dir = args[4] if len(args) > 4 else ''
        assert version.encode() in library.read_bytes(), f'Library does not carry version {version}'
        extra = [t for t in os.environ.get('OPENBOX_LIBBOX_EXTRA_TAGS', '').split(',') if t]
        manifest = new_manifest(version, go, '', 'build-libbox.sh', {
            'target': target, 'library_sha256': sha(library), 'xcframework_files': xcframework_files(framework),
            'cgo_enabled': True, 'extra_tags': extra,
            'client_dir': os.path.relpath(client_dir, ROOT) if client_dir else '',
            'client_inputs': client_inputs(client_dir),
            'content_filter_inputs': filter_inputs(),
        })
        (bundle / 'BUILD-INFO.json').write_text(json.dumps(manifest, indent=2) + '\n')
        return
    manifest = load(bundle)
    verify_common(manifest, version, 'build-libbox.sh')
    assert manifest['target'] == target, 'Library target mismatch'
    assert manifest['library_sha256'] == sha(library), 'Native library checksum mismatch'
    assert manifest['xcframework_files'] == xcframework_files(framework), 'Framework files changed since this build'
    assert manifest.get('content_filter_inputs') == filter_inputs(), 'Content filter sources changed; rebuild the iOS library'
    client_dir = manifest['client_dir']
    assert manifest['client_inputs'] == client_inputs(ROOT / client_dir if client_dir else ''), \
        'Client Go sources changed since this build; rebuild the library'
    assert (bundle / 'LICENSE').is_file(), 'Missing kernel license'
    print(f'Verified locally built client kernel: {version} {target} {manifest["library_sha256"]} '
          f'(extra tags: {",".join(manifest.get("extra_tags", [])) or "none"})')


def libbox(mode, args):
    bundle_arg, target, version = args[:3]
    if target == 'ios-arm64':
        return libbox_ios(mode, args)
    assert target in LIBBOX_TARGETS, f'Unknown libbox target: {target}'
    member, machine, goos, goarch = LIBBOX_TARGETS[target]
    bundle = Path(bundle_arg)
    aar = bundle / 'libbox.aar'
    with tempfile.TemporaryDirectory() as tmp, zipfile.ZipFile(aar) as archive:
        library = Path(archive.extract(member, tmp))
        check_elf(library, machine)
        if mode == 'create':
            go = args[3]
            client_dir = args[4] if len(args) > 4 else ''
            build = subprocess.check_output([go, 'version', '-m', str(library)], text=True)
            check_build(build, (f"-tags={os.environ['SINGBOX_BUILD_TAGS']}", 'CGO_ENABLED=1', f'GOOS={goos}',
                                f'GOARCH={goarch}', '-trimpath=true'))
            # gomobile 编的库不在构建信息里记 -ldflags;版本号是 -X 注入的,直接在库里找
            assert version.encode() in library.read_bytes(), f'Library does not carry version {version}'
            manifest = new_manifest(version, go, build, 'build-libbox.sh', {
                'target': target, 'aar_sha256': sha(aar), 'library_sha256': sha(library), 'cgo_enabled': True,
                'client_dir': os.path.relpath(client_dir, ROOT) if client_dir else '',
                'client_inputs': client_inputs(client_dir),
            })
            (bundle / 'BUILD-INFO.json').write_text(json.dumps(manifest, indent=2) + '\n')
            return
        manifest = load(bundle)
        verify_common(manifest, version, 'build-libbox.sh')
        assert manifest['target'] == target, 'Library target mismatch'
        assert manifest['aar_sha256'] == sha(aar), 'Library checksum mismatch'
        assert manifest['library_sha256'] == sha(library), 'Native library checksum mismatch'
        client_dir = manifest['client_dir']
        assert manifest['client_inputs'] == client_inputs(ROOT / client_dir if client_dir else ''), \
            'Client Go sources changed since this build; rebuild the library'
        assert (bundle / 'LICENSE').is_file(), 'Missing kernel license'
        print(f'Verified locally built client kernel: {version} {target} {manifest["aar_sha256"]}')


def compare(a_path, b_path):
    a, b = load(a_path), load(b_path)
    for key in SAME_KERNEL_KEYS:
        assert a.get(key) == b.get(key), f'Not the same kernel: {key} differs ({a.get("target")} vs {b.get("target")})'
    assert go_release(a['go_version']) == go_release(b['go_version']), 'Not the same kernel: built with different Go'
    extra = sorted(set(a.get('extra_tags', [])) | set(b.get('extra_tags', [])))
    note = f' (extra tags: {",".join(extra)})' if extra else ''
    print(f'Same kernel {a["version"]} (go{go_release(a["go_version"])}): {a.get("target")} = {b.get("target")}{note}')


mode, rest = sys.argv[1], sys.argv[2:]
if mode in ('create', 'verify'):
    router(mode, rest)
elif mode in ('create-libbox', 'verify-libbox'):
    libbox(mode.removesuffix('-libbox'), rest)
elif mode == 'compare':
    compare(*rest[:2])
else:
    raise SystemExit(f'Unknown mode: {mode}')
