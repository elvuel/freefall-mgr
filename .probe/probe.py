"""API-observable probe suite for freefall-mgr. No shell quoting, UTF-8 clean.

Usage: python3 -I .probe/probe.py [base_url]   (python on Windows)
Exits 0 when every assertion passes.
"""
import json, os, sys, time, urllib.request, urllib.error, urllib.parse

def _config_dir():
    """Mirrors Go's os.UserConfigDir(): %APPDATA% on Windows,
    ~/Library/Application Support on macOS, $XDG_CONFIG_HOME else."""
    if sys.platform == "win32":
        return os.environ.get("APPDATA") or os.path.join(os.path.expanduser("~"), "AppData", "Roaming")
    if sys.platform == "darwin":
        return os.path.join(os.path.expanduser("~"), "Library", "Application Support")
    return os.environ.get("XDG_CONFIG_HOME") or os.path.join(os.path.expanduser("~"), ".config")

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:17878"
STORE = os.path.join(_config_dir(), "freefall-mgr", "profiles.json")
TOMLDIR = os.path.dirname(STORE)

P = F = 0
def ok(name, obs):
    global P; P += 1; print("PASS  %-58s %s" % (name, obs))
def no(name, obs):
    global F; F += 1; print("FAIL  %-58s observed: %s" % (name, obs))
def check(name, cond, obs): (ok if cond else no)(name, obs)

def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method,
                                 headers={"Content-Type": "application/json"} if data else {})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        try: return e.code, json.loads(raw)
        except ValueError: return e.code, {"_raw": raw}

def state(): return call("GET", "/api/state")[1]
def names():  return [p["name"] for p in state()["profiles"]]
def delprof(n): call("DELETE", "/api/profiles?name=" + urllib.parse.quote(n))

print("=== B1  duplicate port is accepted silently (defect 10, backend half) ===")
call("POST", "/api/profiles", {"Name": "dupA", "Port": 9001})
call("POST", "/api/profiles", {"Name": "dupB", "Port": 9001})
ps = [p["port"] for p in state()["profiles"]]
check("B1 two profiles both on port 9001, no rejection", ps.count(9001) == 2, "ports=%s" % ps)

print("=== B2  Port:0 is coerced to 8765 by Upsert (defect 10, backend half) ===")
call("POST", "/api/profiles", {"Name": "zeroport", "Port": 0})
z = [p["port"] for p in state()["profiles"] if p["name"] == "zeroport"]
check("B2 Port:0 stored as 8765", z == [8765], "port=%s" % z)

print("=== B3  fail() discards its HTTP code (defect 16) ===")
c, b = call("POST", "/api/profiles", {"Name": "   ", "Port": 1})
check("B3 blank name -> HTTP 400 with error body", c == 400 and "error" in b, "code=%s body=%s" % (c, b))

print("=== B4  the 405 branch of handleProfiles is unreachable ===")
c, b = call("GET", "/api/profiles")
check("B4 GET /api/profiles -> HTTP 404, never the 405 message", c == 404, "code=%s body=%s" % (c, b))

print("=== B5  keys written against the phantom profile '' (defect 6) ===")
c, _ = call("POST", "/api/keys", {"profile": "", "values": {"OPENAI_API_KEY": "sk-phantom"}})
check("B5 keys[''] accepted then absent from state.keys", "" not in state()["keys"],
      "code=%s keys=%s" % (c, sorted(state()["keys"])))

print("=== B6  key values never leave the server ===")
call("POST", "/api/keys", {"profile": "dupA", "values": {"OPENAI_API_KEY": "sk-real"}})
k = state()["keys"].get("dupA")
check("B6 only the env-var name is returned, not the value", k == ["OPENAI_API_KEY"], "keys[dupA]=%s" % k)

print("=== B7  /api/activate works — the endpoint the frontend never calls (defect 2) ===")
call("POST", "/api/activate?name=" + urllib.parse.quote("dupB"))
check("B7 activate sets active=dupB", state()["active"] == "dupB", "active=%r" % state()["active"])

print("=== B8  a save that omits env wipes it (defect 5) ===")
call("POST", "/api/profiles", {"Name": "envtest", "Port": 9100, "env": {"FOO": "bar"}})
before = '"env"' in open(STORE, encoding="utf-8").read()
call("POST", "/api/profiles", {"Name": "envtest", "Port": 9100})
after = '"env"' in open(STORE, encoding="utf-8").read()
check("B8 env survives save 1, gone after save 2", before and not after, "before=%s after=%s" % (before, after))

print("=== B8b the frontend's BaseURLs key is dropped by the decoder ===")
call("POST", "/api/profiles", {"Name": "tagtest", "Port": 9200,
                               "BaseURL": "https://from-frontend",
                               "base_url": "https://from-tag"})
p = [x for x in state()["profiles"] if x["name"] == "tagtest"][0]
kept = p.get("base_url")
check("B8b only the snake_case key survives", kept == "https://from-tag", "stored=%s" % kept)

print("=== B9  serve/start uses S.active, not the profile just created (defect 2) ===")
call("POST", "/api/profiles", {"Name": "tomltest", "Port": 9101,
                               "provider": "openai:m", "base_url": "https://y"})
c, b = call("POST", "/api/serve/start", {})
which = b.get("proc", {}).get("label", "")
check("B9 serve started the ACTIVE profile, not tomltest", "tomltest" not in which, "label=%s" % which)
t = os.path.join(TOMLDIR, "profile-tomltest.toml")
check("B9b tomltest.toml was never written by that start", not os.path.exists(t), "exists=%s" % os.path.exists(t))
call("POST", "/api/serve/stop", {})

print("=== B10 empty base-URL key emits invalid TOML (defect 11) ===")
call("POST", "/api/activate?name=tomltest")
call("POST", "/api/serve/start", {})
t = os.path.join(TOMLDIR, "profile-tomltest.toml")
if os.path.exists(t):
    txt = open(t, encoding="utf-8").read()
    has = "[base_urls]" in txt and 'openai = "https://y"' in txt
    check("B10 base url lands under the provider's vendor", has, "txt=%r" % txt[-90:])
else:
    no("B10", "toml not written")
call("POST", "/api/serve/stop", {})

print("=== B11 delete the last profile ===")
for n in names(): delprof(n)
s = state()
check("B11 profiles=[] and active='' after deleting all", s["profiles"] == [] and s["active"] == "",
      "profiles=%r active=%r (note: null, not [] — S.profiles.map would throw)" % (s["profiles"], s["active"]))

print("=== B12 control endpoints with no profile ===")
c, b = call("POST", "/api/serve/start", {})
check("B12 serve/start with no profiles -> HTTP 400 + error", c == 400 and "error" in b, "code=%s body=%s" % (c, b))
c, b = call("POST", "/api/run", {"text": "  ", "live": False})
check("B13 run with blank text -> HTTP 400 + error", c == 400 and "error" in b, "code=%s body=%s" % (c, b))
c, b = call("POST", "/api/run", {"text": "hi", "live": False})
check("B14 run with no profiles -> HTTP 400 + error", c == 400 and "error" in b, "code=%s body=%s" % (c, b))

print("\n=== TOTAL: %d passed, %d failed ===" % (P + 0, F))
sys.exit(1 if F else 0)