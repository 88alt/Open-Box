#!/usr/bin/env python3
"""批量比同路径文件 sha256。
用法:
  python scripts/compare-hashes.py 511           # refs/heads/v0.1.511 vs HEAD
  python scripts/compare-hashes.py 462 <tree>    # 本地 ref-v0.1.462/panel/server vs <tree>/panel/server
"""
import hashlib,subprocess,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]

def tree_hashes(ref):
    out=subprocess.check_output(['git','ls-tree','-r',ref],cwd=ROOT).decode().splitlines()
    d={}
    for line in out:
        meta,path=line.split('\t',1)
        mode,typ,h=meta.split()
        if typ!='blob' or path.startswith(('panel/node_modules/','panel/dist/')): continue
        d[path]=h
    return d

def main():
    mode=sys.argv[1]
    if mode=='511':
        a=tree_hashes('refs/heads/v0.1.511'); b=tree_hashes('HEAD')
        paths=sorted(set(a)|set(b)); out=ROOT/'backend/docs/HASH-511.tsv'
        rows=['path\tstatus\tref_blob\tmain_blob\n']; same=diff=only=0
        for p in paths:
            x=a.get(p); y=b.get(p)
            if not x: st='main_only'; only+=1
            elif not y: st='511_only'; only+=1
            elif x==y: st='same'; same+=1
            else: st='different'; diff+=1
            rows.append(f'{p}\t{st}\t{x or ""}\t{y or ""}\n')
        out.write_text(''.join(rows),encoding='utf-8',newline='\n')
        print(f'same={same} different={diff} only={only} total={len(paths)}')
    else:
        if len(sys.argv)<3: raise SystemExit('用法: 462 <tree>')
        base=ROOT.parent/'ref-v0.1.462/panel/server/engine'; other=Path(sys.argv[2])/'panel/server/engine'
        out=ROOT/'backend/docs/HASH-462.tsv'
        rows=['path\tstatus\tref_sha\tother_sha\n']; same=diff=only=0
        for f in sorted(base.rglob('*')):
            if not f.is_file(): continue
            rel=f.relative_to(base); g=other/rel
            x=hashlib.sha256(f.read_bytes()).hexdigest()
            if not g.exists(): st='ref_only'; only+=1; y=''
            else:
                y=hashlib.sha256(g.read_bytes()).hexdigest()
                if x==y: st='same'; same+=1
                else: st='different'; diff+=1
            rows.append(f'panel/server/{rel.as_posix()}\t{st}\t{x}\t{y}\n')
        out.write_text(''.join(rows),encoding='utf-8',newline='\n')
        print(f'same={same} different={diff} only={only}')
if __name__=='__main__': main()
