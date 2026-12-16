#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Window baseline guard: snapshot / compare three devices (read-only SSH).
Usage: python window_guard.py snapshot <tag> [outdir] | compare <tagA> <tagB> [outdir]
Records router-kernel, mihomo.yaml mtime/sha, config sha, kernel PID/start, autostart,
app_storage.updated_at, SSH login events (self connections excluded in compare)."""
import sys,os,json,subprocess,tarfile,io,sqlite3,tempfile,hashlib,re
from datetime import datetime,timezone
HOSTS={h: ip for h, ip in (item.split('=', 1) for item in os.environ.get('OPENBOX_PERF_HOSTS', '5=192.168.2.5,6=192.168.2.6,7=192.168.2.7').split(',') if '=' in item)}
DEFAULT_OUT=os.path.join(os.getcwd(), '.perf', 'windows')
def run(cmd,data=None,timeout=30):
 cmd=list(cmd); p=subprocess.run(['ssh','-o','BatchMode=yes','-o','ConnectTimeout=5','root@'+cmd[0]]+cmd[1:],input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout)
 return p.returncode,p.stdout,p.stderr
def snapshot(tag,outdir=DEFAULT_OUT):
 os.makedirs(outdir,exist_ok=True)
 snap={'tag':tag,'captured_at':datetime.now(timezone.utc).isoformat(),'hosts':{}}
 for h,ip in HOSTS.items():
  st={'ip':ip}
  script=r'''
printf 'SELF=%s\n' "$SSH_CONNECTION"
printf 'NOW_EPOCH=%s\n' "$(date +%s)"
printf 'NOW_HUMAN=%s\n' "$(date '+%Y-%m-%dT%H:%M:%S%z')"
printf 'ROUTER_KERNEL=%s\n' "$(cat /opt/open-box/etc/router-kernel 2>/dev/null)"
printf 'CONFIG_SHA=%s\n' "$(sha256sum /opt/open-box/etc/config.json 2>/dev/null | cut -d' ' -f1)"
printf 'CONFIG_LS=%s\n' "$(ls -l --full-time /opt/open-box/etc/config.json 2>/dev/null)"
printf 'MIHOMO_YAML_SHA=%s\n' "$(sha256sum /opt/open-box/etc/mihomo.yaml 2>/dev/null | cut -d' ' -f1)"
printf 'MIHOMO_YAML_LS=%s\n' "$(ls -l --full-time /opt/open-box/etc/mihomo.yaml 2>/dev/null)"
printf 'AUTOSTART98=%s\n' "$(ls -l --full-time /etc/rc.d/S98openbox-panel 2>/dev/null)"
printf 'AUTOSTART99=%s\n' "$(ls -l --full-time /etc/rc.d/S99openbox 2>/dev/null)"
for p in $(pidof openbox-panel 2>/dev/null); do printf 'PANEL_PID=%s\n' "$p"; echo "PANEL_PROC=$(ls -ld --full-time /proc/$p 2>/dev/null)"; done
for n in sing-box mihomo; do for p in $(pidof $n 2>/dev/null); do printf 'KERNEL_PID=%s:%s\n' "$n" "$p"; echo "KERNEL_PROC=$(ls -ld --full-time /proc/$p 2>/dev/null)"; awk '{print "KERNEL_STARTTIME='"$n" '$22}' /proc/$p/stat 2>/dev/null; done; done
printf 'PROCS=%s\n' "$(ps w | grep -E 'openbox-panel serve|sing-box run|mihomo -d|node panel' | grep -v grep | tr '\n' ';')"
printf 'DROPDB=%s\n' "$(logread 2>/dev/null | grep 'Pubkey auth succeeded' | tail -80 | tr '\n' '|')"
'''
  rc,out,err=run((ip,script),timeout=30)
  st['state_ssh_rc']=rc; st['state_ssh_err']=err.decode('utf-8','replace')[:200]
  text=out.decode('utf-8','replace')
  fields={}; self_ports=[]
  for line in text.splitlines():
   if '=' in line:
    k,v=line.split('=',1); fields.setdefault(k,[]).append(v)
  st['raw_fields']=fields
  selfconn=fields.get('SELF',[''])[0]
  for part in selfconn.split():
   try: self_ports.append(part.split(':')[-1])
   except: pass
  # DB stream: print SSH_CONNECTION then tar.gz bytes
  cmd=f"printf 'SELF=%s\n' \"$SSH_CONNECTION\"; tar -czf - -C /opt/open-box/data openbox.sqlite openbox.sqlite-wal openbox.sqlite-shm 2>/dev/null"
  rc,out,err=run((ip,cmd),timeout=30)
  st['db_ssh_rc']=rc; st['db_ssh_err']=err.decode('utf-8','replace')[:200]
  st['app_storage']={}; db_ok=False
  try:
   idx=out.find(b'\n')
   head=out[:idx].decode('utf-8','replace') if idx>=0 else ''
   for part in head.replace('SELF=','').split():
    self_ports.append(part.split(':')[-1])
   tgz=out[idx+1:]
   with tempfile.TemporaryDirectory() as td:
    with tarfile.open(fileobj=io.BytesIO(tgz),mode='r:gz') as tf: tf.extractall(td)
    db=os.path.join(td,'openbox.sqlite')
    if os.path.exists(db):
     con=sqlite3.connect(db)
     for k,u in con.execute("select key,updated_at from app_storage where key like 'openbox/%' order by key"):
      st['app_storage'][k]=u
     try: con.execute('select 1').fetchone(); db_ok=True
     except Exception: pass
     con.close()
  except Exception as e: st['db_error']=repr(e)
  st['db_ok']=db_ok
  st['self_ssh_ports']=sorted(set(self_ports))
  st['self_ssh_ports_mtime']=datetime.now(timezone.utc).isoformat()
  snap['hosts'][h]=st
  print('snapshot',tag,'host',h,'rc',rc,'db_ok',db_ok,'kernel',fields.get('ROUTER_KERNEL',['?'])[0])
 p=os.path.join(outdir,f'{tag}.json')
 json.dump(snap,open(p,'w',encoding='utf-8'),ensure_ascii=False,indent=1)
 print('WROTE',p)
def parse_logins(fields):
 lines=[]
 for joined in fields.get('DROPDB',[]):
  for line in joined.split('|'):
   line=line.strip()
   if not line: continue
   lines.append(line)
 return lines
def compare(a_tag,b_tag,outdir=DEFAULT_OUT):
 a=json.load(open(os.path.join(outdir,a_tag+'.json'),encoding='utf-8'))
 b=json.load(open(os.path.join(outdir,b_tag+'.json'),encoding='utf-8'))
 res={'a':a_tag,'b':b_tag,'compared_at':datetime.now(timezone.utc).isoformat(),'duration_seconds':None,'hosts':{},'valid':True}
 try:
  _a=datetime.fromisoformat(a['captured_at']); _b=datetime.fromisoformat(b['captured_at']); res['duration_seconds']=round((_b-_a).total_seconds(),1)
 except Exception: pass
 if res.get('duration_seconds') is not None and res['duration_seconds']<600:
  res['valid']=False; res['interval_error']='间隔不足600秒'
 for h in HOSTS:
  A=a['hosts'][h]; B=b['hosts'][h]; diffs=[]
  def val(s,k): return (s.get('raw_fields',{}).get(k) or [''])[0]
  checks=[('router_kernel',val(A,'ROUTER_KERNEL'),val(B,'ROUTER_KERNEL')),
          ('config_sha',val(A,'CONFIG_SHA'),val(B,'CONFIG_SHA')),
          ('mihomo_yaml_sha',val(A,'MIHOMO_YAML_SHA'),val(B,'MIHOMO_YAML_SHA')),
          ('mihomo_yaml_ls',val(A,'MIHOMO_YAML_LS'),val(B,'MIHOMO_YAML_LS')),
          ('kernel_pid',val(A,'KERNEL_PID'),val(B,'KERNEL_PID')),
          ('kernel_proc',val(A,'KERNEL_PROC'),val(B,'KERNEL_PROC')),
          ('panel_pid',val(A,'PANEL_PID'),val(B,'PANEL_PID')),
          ('autostart98',val(A,'AUTOSTART98'),val(B,'AUTOSTART98')),
          ('autostart99',val(A,'AUTOSTART99'),val(B,'AUTOSTART99'))]
  for n,x,y in checks:
   if x!=y: diffs.append({'field':n,'a':x,'b':y})
  # app_storage updated_at changes: strict on identity/config/session rows; runtime counters reported separately
  critical={'openbox/profile','openbox/auth','openbox/sessions','openbox/session-secret','openbox/deploy-state','openbox/applied-config','openbox/runtime'}
  keys=set(A.get('app_storage',{}))|set(B.get('app_storage',{}))
  runtime_changes=[]
  for k in sorted(keys):
   x=A.get('app_storage',{}).get(k); y=B.get('app_storage',{}).get(k)
   if x!=y:
    if k in critical: diffs.append({'field':'app_storage:'+k,'a':x,'b':y})
    else: runtime_changes.append({'field':'app_storage:'+k,'a':x,'b':y})
  # new SSH login events excluding B self ports
  la=parse_logins(A.get('raw_fields',{})); lb=parse_logins(B.get('raw_fields',{}))
  # compare by dropping prefix? lines include timestamps; use set difference preserving
  new=[x for x in lb if x not in la]
  # Exclude this snapshot pair's own SSH logins by timestamp window (device clock +0800).
  from datetime import datetime as _dt, timezone as _tz, timedelta as _td
  tz8=_tz(_td(hours=8))
  def ev_epoch(ev):
   try: return int(_dt.strptime(ev[:24],'%a %b %d %H:%M:%S %Y').replace(tzinfo=tz8).timestamp())
   except Exception: return None
  def host_now(s):
   try: return int((s.get('raw_fields',{}).get('NOW_EPOCH') or ['0'])[0])
   except Exception: return 0
  self_windows=[host_now(A),host_now(B)]
  # known self tool-call SSH windows (device local epoch) from self_ssh_windows.json
  try:
   sw=json.load(open(os.path.join(os.path.dirname(outdir),'self_ssh_windows.json'),encoding='utf-8'))
   for x in sw.get(h,[]): self_windows.append(int(x))
  except Exception: pass
  # include all other snapshot files in outdir as known self windows (e.g. intermediate snapshots)
  try:
   for fn in os.listdir(outdir):
    if not fn.endswith('.json') or fn.startswith('compare-'): continue
    try:
     od=json.load(open(os.path.join(outdir,fn),encoding='utf-8'))
     if h in od.get('hosts',{}): self_windows.append(host_now(od['hosts'][h]))
    except Exception: pass
  except Exception: pass
  self_windows=[x for x in self_windows if x]
  nonself=[]
  for ev in new:
   es=ev_epoch(ev)
   if es is not None and any(abs(es-x)<=90 for x in self_windows):
    continue
   nonself.append(ev)
  if nonself: diffs.append({'field':'new_ssh_logins','value':nonself})
  ok=not diffs
  res['hosts'][h]={'valid':ok,'diffs':diffs,'runtime_app_storage_changes':runtime_changes,'new_ssh_total':len(new),'new_ssh_nonself':nonself}
  if not ok: res['valid']=False
  print('compare host',h,'VALID' if ok else 'INVALID',len(diffs),'diffs')
  for d in diffs: print('  ',d['field'],str(d.get('a',''))[:80],'->',str(d.get('b', d.get('value','')))[:120])
 print('WINDOW',a_tag,'->',b_tag,'duration_s',res.get('duration_seconds'),'VALID' if res['valid'] else 'INVALID')
 json.dump(res,open(os.path.join(outdir,f'compare-{a_tag}-{b_tag}.json'),'w',encoding='utf-8'),ensure_ascii=False,indent=1)
if __name__=='__main__':
 mode=sys.argv[1]; tag=sys.argv[2]
 outdir=sys.argv[4] if len(sys.argv)>4 else (sys.argv[3] if len(sys.argv)>3 and mode=='snapshot' else DEFAULT_OUT)
 if mode=='snapshot': snapshot(tag,outdir)
 else: compare(tag,sys.argv[3],sys.argv[4] if len(sys.argv)>4 else DEFAULT_OUT)
