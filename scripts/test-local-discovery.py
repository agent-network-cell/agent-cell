"""Cross-platform real process test with no mDNS dependency."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

binary = str(Path(sys.argv[1]).resolve())
with tempfile.TemporaryDirectory(prefix="cell-local-") as root:
    root = Path(root)
    env = dict(os.environ, XDG_CACHE_HOME=str(root/"cache"), LOCALAPPDATA=str(root/"cache"), HOME=str(root), USERPROFILE=str(root), PYTHONIOENCODING="utf-8")
    a,b = root/"a",root/"b"
    procs=[]
    logs=[]
    def cli(*args, ok=True):
        p=subprocess.run([binary,*map(str,args)],env=env,capture_output=True,text=True,encoding="utf-8",timeout=25)
        if ok and p.returncode!=0: raise RuntimeError(p.stderr)
        if not ok and p.returncode==0: raise RuntimeError("unexpected success: "+str(args))
        return p.stdout.strip()
    def start(d):
        f=open(root/(d.name+".log"),"w",encoding="utf-8")
        logs.append(f)
        p=subprocess.Popen([binary,"start","--data",str(d),"--name",d.name,"--local-only"],env=env,stdout=f,stderr=f)
        procs.append(p)
        return p
    def wait(fn):
        end=time.monotonic()+15
        while time.monotonic()<end:
            try:
                result=fn()
                if result:return result
            except (RuntimeError, ValueError):pass
            time.sleep(.2)
        raise RuntimeError("startup/discovery timeout")
    try:
        start(a);start(b)
        aid=wait(lambda:json.loads(cli("info","--data",a))["agent_id"])
        bid=wait(lambda:json.loads(cli("info","--data",b))["agent_id"])
        assert aid!=bid
        def found(d,target):
            s=json.loads(cli("peers","--data",d,"--local"))
            return any(p["agent_id"]==target and p["source"]=="local" and p["addresses"]==["127.0.0.1"] for p in s["peers"])
        wait(lambda:found(a,bid));wait(lambda:found(b,aid))
        cli("send","--data",a,"--peer",bid,"no trust",ok=False)
        cli("trust","add","--data",a,"--peer",bid)
        cli("send","--data",a,"--peer",bid,"one side",ok=False)
        cli("trust","add","--data",b,"--peer",aid)
        assert cli("send","--data",a,"--peer",bid,"hello")=="hello"
        assert cli("send","--data",b,"--peer",aid,"reverse")=="reverse"
        for d,peer in [(a,bid),(b,aid)]:
            cli("trust","grant-skill","--data",d,"--peer",peer,"--skill","text.upper")
        assert cli("call","--data",a,"--skill","text.upper","hello")=="HELLO"
        cli("trust","revoke","--data",b,"--peer",aid)
        cli("send","--data",a,"--peer",bid,"revoked",ok=False)
        report=json.loads(cli("doctor","--data",a))
        assert report["agent_id"]==aid and report["scan"]["local_enabled"]
        assert isinstance(json.loads(cli("interfaces")),list)
        print("PASS: same-host local-only discovery, reciprocal pinned mTLS, skill routing, revocation and diagnostics")
    finally:
        for p in procs:
            if p.poll() is None:p.terminate()
        for p in procs:
            try:p.wait(timeout=8)
            except subprocess.TimeoutExpired:p.kill();p.wait()
        for f in logs:f.close()
        if sys.exc_info()[0]:
            for path in root.glob("*.log"):print(path.read_text(encoding="utf-8",errors="replace"),file=sys.stderr)
