#!/usr/bin/env bash
# Exercise the inline hooks defined in .claude/settings.json.
set -u
cd "$(dirname "$0")/../.." || exit 1
[ -f .claude/settings.json ] || { echo "skip  no .claude/settings.json here"; exit 0; }
command -v jq >/dev/null 2>&1 || { echo "skip  jq is not installed"; exit 0; }
python3 - <<'PY'
import json, pathlib, subprocess, sys, tempfile

settings = json.loads(pathlib.Path('.claude/settings.json').read_text(encoding='utf-8'))
inline = [(event, hook['command'])
          for event, groups in settings.get('hooks', {}).items()
          for group in groups for hook in group.get('hooks', [])
          if '.claude/hooks/' not in hook.get('command', '')]
if not inline:
    print('FAIL  no inline hooks found')
    sys.exit(1)
payloads = ['echo hi', 'git commit -m x --no-verify', 'git push --force origin develop',
            'git commit --amend -m x', 'rm -rf /', 'git checkout -- .', 'git reset --hard']
fail = 0
for i, (event, command) in enumerate(inline):
    for payload in payloads:
        blob = json.dumps({'tool_input': {'command': payload, 'file_path': '/tmp/probe.ts'},
                           'tool_response': {'filePath': '/tmp/probe.ts'}})
        try:
            result = subprocess.run(['bash', '-c', command], input=blob,
                                    capture_output=True, text=True, timeout=30)
        except subprocess.TimeoutExpired:
            print(f'FAIL  hook[{i}] ({event}) hung on {payload!r}')
            fail = 1
            continue
        if result.returncode != 0:
            print(f'FAIL  hook[{i}] ({event}) exited {result.returncode}')
            fail = 1
        if result.stdout.strip():
            try: json.loads(result.stdout)
            except Exception:
                print(f'FAIL  hook[{i}] ({event}) emitted invalid JSON')
                fail = 1
if not fail:
    print(f'  ok    {len(inline)} inline hooks x {len(payloads)} payloads')
post = [(event, command) for event, command in inline if event == 'PostToolUse']
if not post:
    print('FAIL  no inline PostToolUse hook found')
    fail = 1
else:
    biome = pathlib.Path('worker/node_modules/.bin/biome').resolve()
    if not biome.exists():
        print('skip  biome is not installed')
    else:
        with tempfile.TemporaryDirectory(dir='worker') as temp:
            ts = (pathlib.Path(temp) / 'format.ts').resolve()
            txt = (pathlib.Path(temp) / 'keep.txt').resolve()
            ts.write_text('const value={x:1}\n', encoding='utf-8')
            txt.write_text('keep   spacing\n', encoding='utf-8')
            before = txt.read_bytes()
            for _, command in post:
                for path in (ts, txt):
                    blob = json.dumps({'tool_input': {'file_path': str(path)},
                                       'tool_response': {'filePath': str(path)}})
                    result = subprocess.run(['bash', '-c', command], input=blob,
                                            capture_output=True, text=True, timeout=30)
                    if result.returncode:
                        print('FAIL  PostToolUse hook failed')
                        fail = 1
            if ts.read_text(encoding='utf-8') != 'const value = { x: 1 };\n':
                print('FAIL  PostToolUse hook did not format TypeScript')
                fail = 1
            if txt.read_bytes() != before:
                print('FAIL  PostToolUse hook changed .txt file')
                fail = 1
            if not fail:
                print('  ok    PostToolUse formats .ts and leaves .txt unchanged')
sys.exit(fail)
PY
