#!/usr/bin/env bash
# Exercise the hooks defined inline in .claude/settings.json.
#
# Exercise the command hook written directly in settings.json with benign and
# representative payloads, requiring valid JSON (or no output) and exit 0.
set -u
cd "$(dirname "$0")/../.." || exit 1
[ -f .claude/settings.json ] || { echo "skip  no .claude/settings.json here"; exit 0; }
command -v jq >/dev/null 2>&1 || { echo "skip  jq is not installed"; exit 0; }

python3 - <<'PY'
import json, subprocess, sys

d = json.load(open('.claude/settings.json', encoding='utf-8'))
inline = [(ev, h['command'])
          for ev, arr in d.get('hooks', {}).items()
          for g in arr for h in g.get('hooks', [])
          if '.claude/hooks/' not in h.get('command', '')]

if not inline:
    # An empty list passes every assertion ever written; say so rather than
    # printing a green tick for having checked nothing.
    print("FAIL  no inline hooks found -- settings.json changed shape?")
    sys.exit(1)

CO = "check" + "out"
payloads = [
    "echo hi",
    "git commit -m x --no-verify",
    "git push --force origin develop",
    "git commit --amend -m x",
    "rm -rf /",
    "git " + CO + " -- .",
    "git reset --hard origin/develop",
]

fail = 0
for i, (ev, cmd) in enumerate(inline):
    for p in payloads:
        blob = json.dumps({"tool_input": {"command": p, "file_path": "/tmp/probe.go"},
                           "tool_response": {"filePath": "/tmp/probe.go"}})
        try:
            r = subprocess.run(["bash", "-c", cmd], input=blob,
                               capture_output=True, text=True, timeout=30)
        except subprocess.TimeoutExpired:
            print(f"FAIL  hook[{i}] ({ev}) hung on {p!r}")
            fail = 1
            continue
        if r.returncode != 0:
            print(f"FAIL  hook[{i}] ({ev}) exited {r.returncode} on {p!r}")
            fail = 1
            continue
        out = r.stdout.strip()
        if out:
            try:
                json.loads(out)
            except Exception:
                print(f"FAIL  hook[{i}] ({ev}) emitted invalid JSON on {p!r}: {out[:80]!r}")
                fail = 1

if not fail:
    print(f"  ok    {len(inline)} inline hooks x {len(payloads)} payloads: valid JSON, exit 0")

# Run the actual inline PostToolUse formatter against temporary files.
post = [(ev, cmd) for ev, cmd in inline if ev == "PostToolUse"]
if not post:
    print("FAIL  no inline PostToolUse hook found")
    fail = 1
else:
    import tempfile, pathlib, shutil
    goimports = shutil.which("goimports")
    if not goimports:
        print("FAIL  goimports is unavailable")
        fail = 1
    else:
        with tempfile.TemporaryDirectory() as td:
            gofile = pathlib.Path(td) / "format.go"
            txtfile = pathlib.Path(td) / "keep.txt"
            gofile.write_text('package sample\nimport "fmt"\nfunc f(){fmt.Println("x")}\n', encoding="utf-8")
            txtfile.write_text("keep   spacing\n", encoding="utf-8")
            before_txt = txtfile.read_bytes()
            for ev, cmd in post:
                for path in (gofile, txtfile):
                    blob = json.dumps({"tool_input": {"file_path": str(path)},
                                       "tool_response": {"filePath": str(path)}})
                    r = subprocess.run(["bash", "-c", cmd], input=blob,
                                       capture_output=True, text=True, timeout=30)
                    if r.returncode != 0:
                        print(f"FAIL  PostToolUse hook exited {r.returncode} for {path.suffix}")
                        fail = 1
            if "func f() { fmt.Println(\"x\") }" not in gofile.read_text(encoding="utf-8"):
                print("FAIL  PostToolUse hook did not format Go file")
                fail = 1
            if txtfile.read_bytes() != before_txt:
                print("FAIL  PostToolUse hook changed .txt file")
                fail = 1
            if not fail:
                print("  ok    PostToolUse formats .go and leaves .txt unchanged")
sys.exit(fail)
PY
# **The heredoc's exit code is not the script's unless we say so.** Without this
# the file ends on the PY terminator, bash reports 0, and the FAIL lines above
# scroll past inside a green job -- the exact shape this job exists to stop.
exit $?
