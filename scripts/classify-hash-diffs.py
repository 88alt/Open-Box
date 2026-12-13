#!/usr/bin/env python3
"""把 HASH-511.tsv 的 different / 单边文件做 diff 分类。"""
import subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
REF='refs/heads/v0.1.511'

def show(rev,path):
    return subprocess.check_output(['git','show',f'{rev}:{path}'],cwd=ROOT,stderr=subprocess.DEVNULL)

def first_diff(a,b):
    al=a.decode('utf-8','replace').splitlines(); bl=b.decode('utf-8','replace').splitlines()
    for i,(x,y) in enumerate(zip(al,bl),1):
        if x!=y: return i,x[:120],y[:120]
    return min(len(al),len(bl))+1,'<长度不同>','<长度不同>'

def main():
    rows=['path\tstatus\tcategory\tfirst_diff\tref_line\tmain_line\n']
    for line in (ROOT/'backend/docs/HASH-511.tsv').read_text(encoding='utf-8').splitlines()[1:]:
        p=line.split('\t')
        if len(p)<4: continue
        path,st=p[0],p[1]
        if st=='same': continue
        if st=='511_only': rows.append(f'{path}\t511_only\t缺失\t\t\t\n'); continue
        if st=='main_only': rows.append(f'{path}\tmain_only\t多余\t\t\t\n'); continue
        try: a=show(REF,path); b=show('HEAD',path)
        except subprocess.CalledProcessError as e: rows.append(f'{path}\tdifferent\terror\t{e}\t\t\n'); continue
        if b'\x00' in a or b'\x00' in b:
            rows.append(f'{path}\tdifferent\t二进制\t\t\t\n'); continue
        an=a.replace(b'\r\n',b'\n'); bn=b.replace(b'\r\n',b'\n')
        if an==bn: cat='仅行尾'; n,la,lb=0,'',''
        elif b'\n'.join(x.rstrip() for x in an.split(b'\n'))==b'\n'.join(x.rstrip() for x in bn.split(b'\n')):
            cat='仅空白'; n,la,lb=0,'',''
        else:
            # 仓库地址替换：把常见仓库名归一后再比
            norm=lambda x: x.replace(b'timeflysoon',b'REPO').replace(b'liandu2024',b'REPO')
            if norm(an)==norm(bn): cat='仓库地址替换'; n,la,lb=0,'',''
            else:
                cat='实质差异'; n,la,lb=first_diff(an,bn)
        rows.append(f'{path}\tdifferent\t{cat}\t{n}\t{la.replace(chr(9)," ")}\t{lb.replace(chr(9)," ")}\n')
    out=ROOT/'backend/docs/HASH-511-DIFF.tsv'
    out.write_text(''.join(rows),encoding='utf-8',newline='\n')
    from collections import Counter
    c=Counter(r.split('\t')[2] for r in rows[1:])
    print(c)
if __name__=='__main__': main()
