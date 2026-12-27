#!/usr/bin/env bash
set -uo pipefail
payload=$(cat)
cmd=$(printf '%s' "$payload" | jq -r '.tool_input.command // ""')
if ! command -v python3 >/dev/null 2>&1; then
  if printf '%s\n' "$cmd" | grep -Eq '(^|[;&|()[:space:]])git([[:space:]]+(-C|-c|--git-dir|--work-tree|--namespace|--exec-path)(=[^[:space:]]+)?([[:space:]]+[^[:space:];&|()]+)?|[[:space:]]+--no-pager)*[[:space:]]+(restore|checkout)([[:space:];&|()]|$)'; then
    jq -nc '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:"Blocked: cannot safely inspect restore or checkout because python3 is required; install python3 to check whether tracked changes would be overwritten."}}'
  else
    echo '{}'
  fi
  exit 0
fi
python3 -B - "$cmd" "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/shell_segments.py" <<'PY'
import importlib.util, json, os, re, subprocess, sys
source, parser_path = sys.argv[1:]
def deny(reason):
    print(json.dumps({'hookSpecificOutput': {'hookEventName':'PreToolUse','permissionDecision':'deny','permissionDecisionReason':reason}}))
spec = importlib.util.spec_from_file_location('shell_segments', parser_path)
module = importlib.util.module_from_spec(spec)
try:
    spec.loader.exec_module(module)
    tokens = module.tokens(source)
except Exception:
    if re.search(r'\bgit\s+(?:restore|checkout)\b', source): deny('Blocked: could not parse a restore or checkout command safely.')
    else: print('{}')
    sys.exit(0)
prefixes = {'sudo','env','command','exec','nohup','time','!','{','if','then','else','elif','while','until','do'}
commands, current = [], []
for token in tokens:
    if token and all(c in ';|&()\n' for c in token):
        if current: commands.append((current, token)); current=[]
        if '(' in token: commands.append((['__paren_open__'], '('))
        if ')' in token: commands.append((['__paren_close__'], ')'))
    else: current.append(token)
if current: commands.append((current, ''))
cwd = os.getcwd()
hook_cwd = cwd
cwd_stack = []
def status(path, base, git_c=None):
    root = os.path.abspath(os.path.join(base, git_c)) if git_c else base
    try:
        result = subprocess.run(['git','-C',root,'status','--porcelain','--untracked-files=no','--',path],stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
        if result.returncode == 0: return bool(result.stdout.strip())
        retry = subprocess.run(['git','status','--porcelain','--untracked-files=no','--',path],cwd=hook_cwd,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
        if retry.returncode == 0: return bool(retry.stdout.strip())
        inside = subprocess.run(['git','rev-parse','--is-inside-work-tree'],cwd=hook_cwd,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode == 0
        return inside
    except OSError: return True
for segment, delimiter in commands:
    if segment == ['__paren_open__']:
        cwd_stack.append(cwd)
        continue
    if segment == ['__paren_close__']:
        if cwd_stack: cwd = cwd_stack.pop()
        continue
    i=0
    while i<len(segment) and (('=' in segment[i] and not segment[i].startswith('-')) or segment[i] in prefixes): i+=1
    if i<len(segment) and os.path.basename(segment[i]) == 'timeout':
        i += 1
        while i<len(segment) and segment[i].startswith('-'):
            i += 2 if segment[i] in {'-k','--kill-after','--signal'} else 1
        if i<len(segment): i += 1
    if i>=len(segment): continue
    name=os.path.basename(segment[i])
    if name == 'cd':
        if i+1<len(segment):
            dest=segment[i+1]
            if dest == '$(git rev-parse --show-toplevel)':
                result=subprocess.run(['git','rev-parse','--show-toplevel'],cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
                if result.returncode==0: cwd=result.stdout.strip()
            else:
                candidate=os.path.abspath(os.path.join(cwd,dest))
                if os.path.isdir(candidate): cwd=candidate
        continue
    if name!='git': continue
    args=segment[i+1:]; git_c=None
    while args and args[0].startswith('-'):
        if args[0]=='-C' and len(args)>1: git_c=os.path.join(git_c or '',args[1])
        args=args[2:] if args[0] in {'-C','-c','--git-dir','--work-tree','--namespace'} else args[1:]
    if not args or args[0] not in {'restore','checkout'}: continue
    op,a=args[0],args[1:]
    paths=[]
    if op=='restore':
        staged=worktree=sourceopt=False; j=0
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
        if '--' in a: paths=a[a.index('--')+1:]
        else:
            positional=[]; j=0; skip=False
            while j<len(a):
                x=a[j]
                if skip: skip=False; j+=1; continue
                if x in {'-b','-B','--orphan'}: skip=True; j+=1; continue
                if x.startswith('-'): j+=1; continue
                positional.append(x); j+=1
            if positional:
                root=os.path.abspath(os.path.join(cwd,git_c)) if git_c else cwd
                resolves=subprocess.run(['git','-C',root,'rev-parse','--verify',f'{positional[0]}^{{commit}}'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode==0
                paths=positional[1:] if resolves else positional
            if any(x=='--force' or (x.startswith('-') and not x.startswith('--') and 'f' in x and not x.startswith(('-b','-B'))) for x in a): paths+=[':/']
    if any(status(path,cwd,git_c) for path in paths):
        deny('Blocked: this restore or checkout would overwrite tracked uncommitted changes.')
        sys.exit(0)
print('{}')
PY
