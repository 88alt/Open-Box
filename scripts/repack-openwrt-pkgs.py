#!/usr/bin/env python3
"""把上游的 OpenWrt 安装包(.ipk / .apk)里的仓库地址换成本仓库,重新封装。

用法: repack-openwrt-pkgs.py <上游包> <输出包> [--old liandu2024/Open-Box] [--new timeflysoon/Open-Box]

只改文本文件里的地址字符串(含 NUL 的二进制原样保留,所以面板、sing-box、mihomo 逐字节不变):
  - ipk:  外层 tar.gz{debian-binary, control.tar.gz, data.tar.gz};control 的 Installed-Size 按差值调整。
  - apk:  APK v2,两段 gzip 拼接 = 控制段 + 数据段。
          改过的文件要重算 PAX 头里的 APK-TOOLS.checksum.SHA1;
          数据段改完后要把它的 sha256 写回 .PKGINFO 的 datahash,size 也按差值调整。
          控制段的 tar 不能带结束块(与上游一致),数据段带结束块。
          和上游一样不带签名,安装时需要 apk add --allow-untrusted。
"""
import argparse
import gzip
import hashlib
import io
import re
import sys
import tarfile
import zlib


def is_text(b):
    return b'\0' not in b


def retar(data, old, new, *, terminate, apk=False, edit=None):
    """读一个 tar 字节串,把含 old 的文本文件换成 new,返回 (新 tar 字节串, 大小差值)。"""
    src = tarfile.open(fileobj=io.BytesIO(data))
    out = io.BytesIO()
    dst = tarfile.open(fileobj=out, mode='w', format=tarfile.PAX_FORMAT)
    delta = 0
    for m in src:
        if not m.isreg():
            dst.addfile(m)
            continue
        b = src.extractfile(m).read()
        if is_text(b) and old in b:
            nb = b.replace(old, new)
            delta += len(nb) - len(b)
            b = nb
        if edit is not None:
            b = edit(m.name, b)
        if apk and 'APK-TOOLS.checksum.SHA1' in m.pax_headers:
            m.pax_headers['APK-TOOLS.checksum.SHA1'] = hashlib.sha1(b).hexdigest()
        m.size = len(b)
        dst.addfile(m, io.BytesIO(b))
    if terminate:
        dst.close()  # 写结束块并补齐到 10240 字节
    # 不 close = 不写结束块(apk 控制段需要这样)
    return out.getvalue(), delta


def gz(b, level=9):
    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode='wb', compresslevel=level, mtime=0) as f:
        f.write(b)
    return buf.getvalue()


def bump(text, key, sep, delta):
    """把 'key<sep>数字' 那一行的数字加上 delta。"""
    pat = re.compile(r'^(%s%s)(\d+)$' % (re.escape(key), re.escape(sep)), re.M)
    if not pat.search(text):
        raise SystemExit('找不到字段 ' + key)
    return pat.sub(lambda mo: mo.group(1) + str(int(mo.group(2)) + delta), text, count=1)


def repack_ipk(path_in, path_out, old, new):
    outer = tarfile.open(path_in, 'r:gz')
    members = [(m, outer.extractfile(m).read() if m.isreg() else None) for m in outer]
    names = [m.name.lstrip('./') for m, _ in members]
    if names != ['debian-binary', 'control.tar.gz', 'data.tar.gz']:
        raise SystemExit('ipk 结构不是预期的三段:%r' % names)

    data_tar = gzip.decompress(members[2][1])
    new_data_tar, delta = retar(data_tar, old, new, terminate=True)

    def edit_control(name, b):
        if name.lstrip('./') == 'control' and delta:
            return bump(b.decode('utf-8'), 'Installed-Size', ': ', delta).encode('utf-8')
        return b

    ctrl_tar = gzip.decompress(members[1][1])
    new_ctrl_tar, _ = retar(ctrl_tar, old, new, terminate=True, edit=edit_control)

    payload = {'debian-binary': members[0][1],
               'control.tar.gz': gz(new_ctrl_tar),
               'data.tar.gz': gz(new_data_tar)}
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode='w', format=tarfile.PAX_FORMAT) as o:
        for m, _ in members:
            body = payload[m.name.lstrip('./')]
            m.size = len(body)
            o.addfile(m, io.BytesIO(body))
    with open(path_out, 'wb') as f:
        f.write(gz(buf.getvalue()))
    return delta


def split_gzip_members(blob):
    parts, pos = [], 0
    while pos < len(blob):
        d = zlib.decompressobj(31)
        raw = d.decompress(blob[pos:])
        used = len(blob) - pos - len(d.unused_data)
        parts.append(raw)
        pos += used
    return parts


def repack_apk(path_in, path_out, old, new):
    parts = split_gzip_members(open(path_in, 'rb').read())
    if len(parts) != 2:
        raise SystemExit('apk 不是「控制段 + 数据段」两段结构(实际 %d 段);带签名的包不支持' % len(parts))
    ctrl_tar, data_tar = parts

    new_data_tar, delta = retar(data_tar, old, new, terminate=True, apk=True)
    data_gz = gz(new_data_tar)
    datahash = hashlib.sha256(data_gz).hexdigest()

    def edit_control(name, b):
        if name == '.PKGINFO':
            t = b.decode('utf-8')
            if delta:
                t = bump(t, 'size', ' = ', delta)
            t, n = re.subn(r'^datahash = [0-9a-f]+$', 'datahash = ' + datahash, t, flags=re.M)
            if n != 1:
                raise SystemExit('.PKGINFO 里没有 datahash')
            return t.encode('utf-8')
        return b

    new_ctrl_tar, _ = retar(ctrl_tar, old, new, terminate=False, edit=edit_control)
    with open(path_out, 'wb') as f:
        f.write(gz(new_ctrl_tar))
        f.write(data_gz)
    return delta


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('src')
    ap.add_argument('dst')
    ap.add_argument('--old', default='liandu2024/Open-Box')
    ap.add_argument('--new', default='timeflysoon/Open-Box')
    a = ap.parse_args()
    old, new = a.old.encode(), a.new.encode()
    if a.src.endswith('.ipk'):
        delta = repack_ipk(a.src, a.dst, old, new)
    elif a.src.endswith('.apk'):
        delta = repack_apk(a.src, a.dst, old, new)
    else:
        raise SystemExit('只支持 .ipk / .apk')
    print('%s -> %s (安装体积 %+d 字节)' % (a.src, a.dst, delta))


if __name__ == '__main__':
    sys.exit(main())
