#!/usr/bin/env python3
"""Real Linux network-change test in two disposable namespaces. Run as root on isolated CI."""
import json
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import tempfile
import time

binary = str(Path(sys.argv[1]).resolve())
tag = str(os.getpid())
names = ["cell-a-" + tag, "cell-b-" + tag]
links = ["ca" + tag, "cb" + tag]
procs = []
logs = []

def cmd(*args, **kwargs):
    return subprocess.run(list(args), check=True, text=True, capture_output=True, timeout=20, **kwargs).stdout

def ip(*args):
    return cmd("ip", *args)

def cli(ns, *args):
    return cmd("ip", "netns", "exec", ns, "env", "XDG_CACHE_HOME="+str(cache_root/ns), binary, *map(str, args)).strip()

def wait_for(fn, label, timeout=25):
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        try:
            last = fn()
            if last:
                return last
        except (subprocess.SubprocessError, ValueError, OSError) as exc:
            last = str(exc)
        for p in procs:
            if p.poll() is not None:
                raise RuntimeError(f"node exited early: {p.returncode}")
        time.sleep(0.4)
    raise RuntimeError(f"{label}: {last!r}")

def start(ns, directory, log):
    fp = open(log, "w")
    logs.append(fp)
    p = subprocess.Popen(["ip", "netns", "exec", ns, "env", "XDG_CACHE_HOME="+str(cache_root/ns), binary, "start", "--data", str(directory)], stdout=fp, stderr=fp, start_new_session=True)
    procs.append(p)
    def local():
        m = re.search(r"ready at http://(127\.0\.0\.1:[0-9]+)", log.read_text())
        if m:
            return m[1]
    return p, wait_for(local, "local listener")

def status(ns, addr):
    return json.loads(cli(ns, "peers", "--from", addr))

def online(ns, addr, ipaddr):
    s = status(ns, addr)
    endpoint = s.get("secure_endpoint", "")
    return endpoint if s["enabled"] and endpoint.startswith("https://" + ipaddr + ":") else None

def send(ns, directory, peer, message):
    return cli(ns, "send", "--data", directory, "--peer", peer, message)

def observed(ns, addr, peer, ipaddr):
    return any(p["agent_id"] == peer and p["access"] == "mtls" and ipaddr in p["addresses"] for p in status(ns, addr)["peers"])

def main(root):
    a,b = names
    va,vb = links
    for ns in names:
        ip("netns", "add", ns)
        ip("-n", ns, "link", "set", "lo", "up")
    ip("link", "add", va, "type", "veth", "peer", "name", vb)
    for ns, link, address in [(a,va,"10.77.0.2"),(b,vb,"10.77.0.3")]:
        ip("link", "set", link, "netns", ns)
        ip("-n", ns, "addr", "add", address+"/24", "dev", link)
        ip("-n", ns, "link", "set", link, "up")
    da,db = root/"a",root/"b"
    pa,la = start(a,da,root/"a.log")
    pb,lb = start(b,db,root/"b.log")
    wait_for(lambda:online(a,la,"10.77.0.2"),"alpha LAN")
    old = wait_for(lambda:online(b,lb,"10.77.0.3"),"beta LAN")
    aid = json.loads(cli(a,"info","--data",da))["agent_id"]
    bid = json.loads(cli(b,"info","--data",db))["agent_id"]
    wait_for(lambda:observed(a,la,bid,"10.77.0.3"),"initial discovery")
    for ns,d,peer in [(a,da,bid),(b,db,aid)]:
        cli(ns,"trust","add","--data",d,"--peer",peer)
    assert send(a,da,bid,"before") == "before"
    assert send(b,db,aid,"reverse") == "reverse"
    ip("-n", b, "addr", "del", "10.77.0.3/24", "dev", vb)
    wait_for(lambda:not status(b,lb)["enabled"],"LAN disappearance")
    assert cli(b,"send","--to","http://"+lb,"offline-local")=="offline-local"
    assert status(b,lb)["peers"]==[]
    ip("-n", b, "addr", "add", "10.77.0.4/24", "dev", vb)
    new = wait_for(lambda:online(b,lb,"10.77.0.4"),"new LAN endpoint")
    assert old != new
    wait_for(lambda:observed(a,la,bid,"10.77.0.4"),"rediscovery")
    assert send(a,da,bid,"after")=="after"
    assert send(b,db,aid,"after reverse")=="after reverse"
    assert json.loads(cli(b,"info","--data",db))["agent_id"]==bid
    assert pa.poll() is None and pb.poll() is None
    print("PASS: real isolated IPv4 removal/reassignment, local service continuity, fresh mTLS discovery and reciprocal Echo without restarting either node")

with tempfile.TemporaryDirectory(prefix="cell-mobility-") as d:
    root = Path(d)
    cache_root = root/"cache"
    try:
        main(root)
    except BaseException:
        for path in root.glob("*.log"):
            print(path.name, path.read_text(), file=sys.stderr)
        raise
    finally:
        for p in reversed(procs):
            if p.poll() is None:
                p.send_signal(signal.SIGTERM)
        for p in reversed(procs):
            try:
                p.wait(timeout=8)
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait()
        for fp in logs:
            fp.close()
        for ns in names:
            subprocess.run(["ip","netns","del",ns],capture_output=True,timeout=10)
        for link in links:
            subprocess.run(["ip","link","del",link],capture_output=True,timeout=10)
