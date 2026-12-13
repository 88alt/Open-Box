#!/usr/bin/env python3
"""导出 refs/heads/v0.1.511 的静态全集。

用法(仓库根目录):
    python scripts/export-upstream-511.py

产出 backend/docs/reconcile-511/:
  I18N-KEYS.tsv        三语全部键 + 三语值
  DIST-ROUTES.tsv      前端路由(path)
  DIST-COMPONENTS.tsv  组件名(来自 dist 资产文件名)
  DIST-API.tsv         前端引用的 /api/... 与 /client/v1/... 路径
  SCRIPTS.tsv          scripts/openwrt/debian/docker 每个文件的行数
  SCRIPT-STEPS.tsv     每个脚本的函数与命令/写文件步骤
  SUMMARY.md           总数汇总
只读 git 对象；不修改 refs/heads/v0.1.511。
"""
import gzip
import importlib.util
import json
import re
import subprocess
import sys
from pathlib import Path

REF = 'refs/heads/v0.1.511'
ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / 'backend/docs/reconcile-511'


def git(*args: str) -> bytes:
    return subprocess.check_output(['git', *args], cwd=ROOT)


def show(path: str) -> bytes:
    return git('show', f'{REF}:{path}')


def text(path: str) -> str:
    b = show(path)
    if path.endswith('.gz'):
        b = gzip.decompress(b)
    return b.decode('utf-8', 'replace')


def tree(prefix: str) -> list[str]:
    return [p for p in git('ls-tree', '-r', '--name-only', REF, prefix).decode().splitlines() if p]


def load_parser():
    p = ROOT / 'panel/scripts/cmp-upstream-i18n.py'
    spec = importlib.util.spec_from_file_location('cmp_i18n', p)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def flatten(d, prefix=''):
    out = {}
    for k, v in d.items():
        key = f'{prefix}{k}'
        if isinstance(v, dict):
            out.update(flatten(v, key + '.'))
        else:
            out[key] = v
    return out


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    # i18n
    cmp = load_parser()
    langs = {'en': 'panel/dist/assets/en-ByADd0ml.js.gz',
             'zh': 'panel/dist/assets/zh-CZTtBfxJ.js.gz',
             'zh-tw': 'panel/dist/assets/zh-tw-DPCCnERL.js.gz'}
    parsed = {k: flatten(cmp.parse_object_literal(text(v))) for k, v in langs.items()}
    keys = sorted(set().union(*[set(v) for v in parsed.values()]))
    with (OUT / 'I18N-KEYS.tsv').open('w', encoding='utf-8', newline='\n') as f:
        f.write('key\ten\tzh\tzh-tw\n')
        for k in keys:
            def esc(v):
                return json.dumps(str(v), ensure_ascii=False)[1:-1].replace(chr(9), ' ')
            f.write(chr(9).join([k.replace(chr(9), ' '), esc(parsed['en'].get(k, '')),
                                 esc(parsed['zh'].get(k, '')), esc(parsed['zh-tw'].get(k, ''))]) + chr(10))
    # dist assets
    assets = [p for p in tree('panel/dist/assets') if p.endswith(('.js', '.js.gz'))]
    routes, components, apis = set(), set(), set()
    api_re = re.compile(r'["\']((?:/api/(?:openbox|auth|storage|controller)[^"\']*|/client/v1/[^"\']*))["\']')
    path_re = re.compile(r'\bpath\s*:\s*["\']([^"\']+)["\']')
    for p in assets:
        js = text(p)
        if Path(p).name.startswith('index-'):
            routes.update(x for x in path_re.findall(js)
                          if x.isascii() and len(x) <= 200 and ' ' not in x)
        apis.update(api_re.findall(js))
        name = Path(p).name
        m = re.match(r'([A-Za-z0-9_-]+?)\.vue', name)
        if m:
            components.add(m.group(1))
        elif re.match(r'^[A-Z][A-Za-z0-9]+-', name):
            components.add(name.split('-')[0])
    for name, rows, header in [
        ('DIST-ROUTES.tsv', sorted(routes), 'route'),
        ('DIST-COMPONENTS.tsv', sorted(components), 'component'),
        ('DIST-API.tsv', sorted(apis), 'api'),
    ]:
        with (OUT / name).open('w', encoding='utf-8', newline='\n') as f:
            f.write(header + '\n')
            for x in rows:
                f.write(x + '\n')
    # scripts inventory
    files = []
    for prefix in ('scripts', 'openwrt', 'debian', 'docker'):
        files.extend(tree(prefix))
    files = sorted(set(files))
    with (OUT / 'SCRIPTS.tsv').open('w', encoding='utf-8', newline='\n') as f:
        f.write('file\tlines\n')
        for p in files:
            try:
                n = len(show(p).decode('utf-8', 'replace').splitlines())
            except Exception:
                n = 0
            f.write(f'{p}\t{n}\n')
    # shell steps: functions + command/write-ish lines
    step_re = re.compile(r'^\s*(?:sudo\s+)?(?:[A-Za-z_][\w./-]*\s+)*(?:cat\s*>|cp|mv|rm|mkdir|ln|chmod|chown|sed\s+-i|tee|ip\s+rule|nft|uci|systemctl|service|procd|curl|wget|tar|gzip|apk|opkg|install|timeout)\b|^\s*(?:echo|printf|cat)\b.*>\s*\S+')
    fn_re = re.compile(r'^([A-Za-z_][A-Za-z0-9_]*)\s*\(\)\s*\{')
    with (OUT / 'SCRIPT-STEPS.tsv').open('w', encoding='utf-8', newline='\n') as f:
        f.write('file\tline\tkind\tsymbol_or_command\n')
        for p in files:
            try:
                lines = show(p).decode('utf-8', 'replace').splitlines()
            except Exception:
                continue
            if not (p.startswith(('scripts/', 'openwrt/', 'debian/', 'docker/'))):
                continue
            for i, line in enumerate(lines, 1):
                m = fn_re.match(line)
                if m:
                    f.write(f'{p}\t{i}\tfunction\t{m.group(1)}\n')
                elif step_re.search(line):
                    f.write(f'{p}\t{i}\tstep\t{line.strip()[:300]}\n')
    # summary
    with (OUT / 'SUMMARY.md').open('w', encoding='utf-8', newline='\n') as f:
        f.write(f'# refs/heads/v0.1.511 静态全集\n\n')
        f.write(f'- i18n 键：{len(keys)}（en {len(parsed["en"])} / zh {len(parsed["zh"])} / zh-tw {len(parsed["zh-tw"])}）\n')
        f.write(f'- 前端路由：{len(routes)}\n- 组件名：{len(components)}\n- API 路径：{len(apis)}\n')
        f.write(f'- scripts/openwrt/debian/docker 文件：{len(files)}\n')
        f.write(f'- 脚本步骤登记：{sum(1 for _ in (OUT / "SCRIPT-STEPS.tsv").open(encoding="utf-8")) - 1}\n')


if __name__ == '__main__':
    main()
