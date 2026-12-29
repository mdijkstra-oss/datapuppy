"""Writes the logs of demo.gif to a folder. With `live` after the folder it keeps adding lines.
The same --lines and --time always give the same logs."""
import argparse, json, random, time
from datetime import datetime, timedelta, timezone
from pathlib import Path

options = argparse.ArgumentParser(description=__doc__)
options.add_argument("folder", type=Path)
options.add_argument("live", nargs="?", choices=["live"])
options.add_argument("--lines", type=int, default=3500)
options.add_argument("--time", type=datetime.fromisoformat, default=datetime.now(timezone.utc), help="when the logs end, such as 2026-01-01T12:00:00+00:00")
ask = options.parse_args()
logs = ask.folder
r = random.Random(7)
REGIONS = ["eu-west", "eu-west", "us-east", "ap-south"]
PATHS = {"checkout": ["/cart", "/pay"], "search": ["/search", "/suggest"], "auth": ["/login", "/token"], "gateway": ["/", "/health"]}
STACK = "TimeoutError: upstream timeout after 3000ms\n    at pay (checkout/pay.js:88)\n    at retry (lib/retry.js:21)\n    at main (server.js:12)"

def stamp(at): return at.isoformat(timespec="milliseconds").replace("+00:00", "Z")

def api(at, bad):
    service = r.choice(list(PATHS))
    e = {"time": stamp(at), "level": "info", "msg": "request completed", "service": service, "status": r.choice([200, 200, 200, 201, 204]),
         "duration_ms": int(r.lognormvariate(4, .7)), "method": r.choice(["GET", "GET", "POST"]), "path": r.choice(PATHS[service]),
         "region": r.choice(REGIONS), "user_id": r.randint(1000, 1060), "request_id": f"req_{r.getrandbits(32):08x}"}
    x = r.random()
    if bad and service in ("checkout", "gateway") and x < .6:
        e.update(level="error", msg="upstream timeout after 3000ms", status=504, duration_ms=r.randint(3000, 3200), stack=STACK, retry={"attempt": r.randint(1, 3), "max": 3})
    elif x < .02:
        e.update(level="error", msg="card was declined", service="checkout", path="/pay", status=402, card_error=r.choice(["expired", "insufficient_funds"]))
    elif x < .08: e.update(level="warn", msg="slow query", duration_ms=r.randint(900, 2500), table=r.choice(["orders", "products"]))
    elif x < .11: e.update(level="warn", msg="login failed", service="auth", path="/login", status=401, reason="wrong password")
    elif x < .25: e = {"time": stamp(at), "level": "debug", "msg": "cache hit", "service": service, "key": f"product:{r.randint(1, 400)}"}
    elif x < .32: e.update(msg="order placed", service="checkout", path="/pay", status=201, total=round(r.uniform(9, 240), 2), items=[{"sku": f"SKU-{r.randint(100, 999)}", "count": r.randint(1, 3)}], tags=r.sample(["gift", "express", "new-customer"], 2))
    return "api.jsonl", json.dumps(e)

def worker(at, bad):
    e = {"ts": stamp(at), "severity": "INFO", "message": "job finished", "queue": r.choice(["email", "invoices", "images"]), "job_id": r.randint(1, 99999), "took_ms": r.randint(20, 4000)}
    x = r.random()
    if x < (.4 if bad else .03): e.update(severity="ERROR", message="job failed, trying again later", attempt=r.randint(1, 5))
    elif x < .1: e.update(severity="WARN", message="queue is getting long", waiting=r.randint(200, 900))
    return "worker.jsonl", json.dumps(e)

def line(at, bad): return (worker if r.random() < .25 else api)(at, bad)

def write(lines):
    for name in ("api.jsonl", "worker.jsonl"):
        with open(logs / name, "a") as f: f.writelines(text + "\n" for n, text in lines if n == name)

if ask.live:
    try:
        while True:
            write([line(datetime.now(timezone.utc), r.random() < .1)])
            time.sleep(r.expovariate(0.6))
    except KeyboardInterrupt: pass
else:
    logs.mkdir(parents=True, exist_ok=True)
    for name in ("api.jsonl", "worker.jsonl"): (logs / name).write_text("")
    start = ask.time - timedelta(hours=3); burst = ask.lines // 7
    times = sorted([start + timedelta(seconds=r.uniform(0, 10800)) for _ in range(ask.lines - burst)] + [start + timedelta(seconds=r.uniform(6600, 7200)) for _ in range(burst)])
    write([line(at, 6600 < (at - start).total_seconds() < 7200) for at in times])
