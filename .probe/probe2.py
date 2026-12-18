"""Focused follow-ups: JSON tag mismatches and the null-profiles shape."""
import json, os, sys, urllib.request, urllib.error, urllib.parse

def _config_dir():
    """Mirrors Go's os.UserConfigDir(): %APPDATA% on Windows,
    ~/Library/Application Support on macOS, $XDG_CONFIG_HOME else."""
    if sys.platform == "win32":
        return os.environ.get("APPDATA") or os.path.join(os.path.expanduser("~"), "AppData", "Roaming")
    if sys.platform == "darwin":
        return os.path.join(os.path.expanduser("~"), "Library", "Application Support")
    return os.environ.get("XDG_CONFIG_HOME") or os.path.join(os.path.expanduser("~"), ".config")

BASE = "http://127.0.0.1:17878"
STORE = os.path.join(_config_dir(), "freefall-mgr", "profiles.json")
TOML = os.path.join(os.path.dirname(STORE), "profile-tagtest.toml")

def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method,
                                 headers={"Content-Type": "application/json"} if data else {})
    try:
        with urllib.request.urlopen(req) as r: return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        try: return e.code, json.loads(raw)
        except ValueError: return e.code, {"_raw": raw}

print("=== C1  does POST /api/profiles honour the BaseURLs key the frontend sends? ===")
call("POST", "/api/profiles", {"Name": "tagtest", "Port": 9200,
                               "BaseURLs": {"openai": "https://frontend-sends-this"},
                               "base_urls": {"anthropic": "https://tag-sends-this"}})
s = call("GET", "/api/state")[1]
p = [x for x in s["profiles"] if x["name"] == "tagtest"][0]
print("  stored profile:", json.dumps(p, ensure_ascii=False))
print("  BaseURLs kept? ", "BaseURLs" in p or "base_urls" in p, "->", p.get("base_urls") or p.get("BaseURLs"))

print("=== C2  same for Env (frontend sends Env, tag is env) ===")
call("POST", "/api/profiles", {"Name": "tagtest", "Port": 9200, "Env": {"FOO": "bar"}})
raw = open(STORE, encoding="utf-8").read()
print("  store contains \"env\":", '"env"' in raw, " contains \"Env\":", '"Env"' in raw)

print("=== C3  Env wipe across two saves (correct key) ===")
call("POST", "/api/profiles", {"Name": "envtest", "Port": 9100, "env": {"FOO": "bar"}})
b1 = '"env"' in open(STORE, encoding="utf-8").read()
call("POST", "/api/profiles", {"Name": "envtest", "Port": 9100})
b2 = '"env"' in open(STORE, encoding="utf-8").read()
print("  after save1:", b1, " after save2:", b2, "-> wiped:", b1 and not b2)

print("=== C4  deleting the last profile: what shape is profiles? ===")
for n in [x["name"] for x in call("GET", "/api/state")[1]["profiles"]]:
    call("DELETE", "/api/profiles?name=" + urllib.parse.quote(n))
s = call("GET", "/api/state")[1]
print("  profiles =", repr(s["profiles"]), " active =", repr(s["active"]))
print("  JSON body contains \"profiles\":null ->", '"profiles":null' in
      urllib.request.urlopen(BASE + "/api/state").read().decode())

print("=== C5  TOML for a profile that DOES have base_urls ===")
call("POST", "/api/profiles", {"Name": "toml2", "Port": 9201, "base_urls": {"openai": "https://y"}})
call("POST", "/api/activate?name=toml2")
call("POST", "/api/serve/start", {})
call("POST", "/api/serve/stop", {})
t = os.path.join(os.path.dirname(STORE), "profile-toml2.toml")
print("  ", repr(open(t, encoding="utf-8").read()) if os.path.exists(t) else "missing")