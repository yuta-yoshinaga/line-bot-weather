#!/usr/bin/env bash
# Block restore and checkout commands that would overwrite tracked worktree changes.
set -uo pipefail
payload=$(cat)
cmd=$(printf '%s' "$payload" | jq -r '.tool_input.command // ""')
if ! command -v python3 >/dev/null 2>&1; then
  echo 'git-restore-guard: cannot inspect command because python3 is unavailable' >&2
  echo '{}'
  exit 0
fi
python3 - "$cmd" <<'PY'
import json, os, re, shlex, subprocess, sys
source = sys.argv[1]
# Remove heredoc bodies so code or documentation inside them is not interpreted.
def strip_heredocs(text):
    lines, out, i = text.splitlines(keepends=True), [], 0
    marker = re.compile(r"<<(-?)\s*(?:'([^']+)'|\"([^\"]+)\"|([^\s;|&]+))")
    while i < len(lines):
        line = lines[i]; i += 1; out.append(line)
        specs = [(bool(m.group(1)), next(x for x in m.groups()[1:] if x is not None)) for m in marker.finditer(line)]
        for tabs, delimiter in specs:
            while i < len(lines):
                body = lines[i]; i += 1
                if (body.lstrip('\t') if tabs else body).rstrip('\r\n') == delimiter: break
    return ''.join(out)
def deny(reason):
    print(json.dumps({'hookSpecificOutput': {'hookEventName':'PreToolUse','permissionDecision':'deny','permissionDecisionReason':reason}}))
def words(text):
    # shlex's own comment handling also eats the newline, which would hide the
    # command on the next line. Drop comment-only lines and disable it instead.
    text = ''.join(l for l in text.splitlines(keepends=True) if not l.lstrip().startswith('#'))
    lex = shlex.shlex(text, posix=True, punctuation_chars=';&|()\n')
    lex.commenters = ''
    lex.whitespace = ' \t\r'; lex.whitespace_split = True
    return list(lex)
try:
    tokens = words(strip_heredocs(source))
except ValueError:
    if re.search(r'\bgit\s+(?:restore|checkout)\b', source):
        deny('Blocked: could not parse a restore or checkout command safely.')
    else: print('{}')
    sys.exit(0)
prefixes = {'sudo','env','command','exec','nohup','time','!','{','if','then','else','elif','while','until','do'}
segments, seg = [], []
for t in tokens:
    if t and all(c in ';|&()\n' for c in t):
        if seg: segments.append(seg); seg=[]
    else: seg.append(t)
if seg: segments.append(seg)
cwd = os.getcwd()
def status(path, base, git_c=None):
    repo_cwd = os.path.abspath(os.path.join(base,git_c)) if git_c else base
    try:
        r = subprocess.run(['git','-C',repo_cwd,'status','--porcelain','--untracked-files=no','--',path],stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
        return r.returncode == 0 and bool(r.stdout.strip())
    except OSError: return False
for segment in segments:
    i=0
    while i < len(segment) and (('=' in segment[i] and not segment[i].startswith('-')) or segment[i] in prefixes): i+=1
    if i >= len(segment): continue
    if os.path.basename(segment[i]) == 'cd':
        if i+1 < len(segment): cwd=os.path.abspath(os.path.join(cwd,segment[i+1]))
        continue
    if os.path.basename(segment[i]) != 'git': continue
    args=segment[i+1:]; git_c=None
    while args and args[0].startswith('-'):
        if args[0]=='-C' and len(args)>1: git_c=os.path.join(git_c or '',args[1])
        args=args[2:] if args[0] in {'-C','-c','--git-dir','--work-tree','--namespace'} else args[1:]
    if not args: continue
    operation=args[0]; a=args[1:]
    if operation not in {'restore','checkout'}: continue
    paths=[]
    if operation=='restore':
        staged=False; worktree=False; sourceopt=False; j=0
        while j<len(a):
            x=a[j]
            if sourceopt: sourceopt=False; j+=1; continue
            if x in {'--source','-s'}: sourceopt=True; j+=1; continue
            if x=='--staged' or (x.startswith('-') and not x.startswith('--') and 'S' in x): staged=True
            if x=='--worktree' or (x.startswith('-') and not x.startswith('--') and 'W' in x): worktree=True
            elif x=='--': paths.extend(a[j+1:]); break
            elif not x.startswith('-'): paths.append(x)
            j+=1
        if staged and not worktree: continue
    else:
        if '--' in a:
            paths=a[a.index('--')+1:]
        else:
            positional=[]; j=0; skip=False
            while j<len(a):
                x=a[j]
                if skip: skip=False; j+=1; continue
                if x in {'-b','-B','--orphan'}: skip=True; j+=1; continue
                if x.startswith('-'): j+=1; continue
                positional.append(x); j+=1
            if positional:
                first=positional[0]
                resolves=subprocess.run(['git','-C',os.path.abspath(os.path.join(cwd,git_c)) if git_c else cwd,'rev-parse','--verify',f'{first}^{{commit}}'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode==0
                paths=positional[1:] if resolves else positional
            # A forced switch discards every tracked change, not just named paths.
            if any(x=='--force' or (x.startswith('-') and not x.startswith('--') and 'f' in x) for x in a): paths=paths+[':/']
    if any(status(p,cwd,git_c) for p in paths):
        deny('Blocked: this restore or checkout would overwrite tracked uncommitted changes.')
        sys.exit(0)
print('{}')
PY
