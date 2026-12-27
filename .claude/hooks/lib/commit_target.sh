# Resolve the repository whose staged index a leading commit command targets.
resolve_commit_target() {
  local command_text=$1 launch_dir=$2 session_root=$3
  COMMIT_TARGET=''
  COMMIT_TARGET_ERROR=''

  case "$command_text" in
    git\ commit*)
      COMMIT_TARGET=$session_root
      return 0
      ;;
  esac

  local path=''
  local substitution='^git[[:space:]]+-C[[:space:]]+(\$\([^)]*\))[[:space:]]+commit([[:space:]]|$)'
  local double_quoted='^git[[:space:]]+-C[[:space:]]+"([^"]*)"[[:space:]]+commit([[:space:]]|$)'
  local single_quoted="^git[[:space:]]+-C[[:space:]]+'([^']*)'[[:space:]]+commit([[:space:]]|$)"
  local unquoted="^git[[:space:]]+-C[[:space:]]+([^[:space:]'\"]+)[[:space:]]+commit([[:space:]]|$)"
  if [[ $command_text =~ $substitution ]]; then
    path=${BASH_REMATCH[1]}
  elif [[ $command_text =~ $double_quoted ]]; then
    path=${BASH_REMATCH[1]}
  elif [[ $command_text =~ $single_quoted ]]; then
    path=${BASH_REMATCH[1]}
  elif [[ $command_text =~ $unquoted ]]; then
    path=${BASH_REMATCH[1]}
  else
    return 1
  fi

  if [[ $path == *'$'* || $path == *'`'* || $path == *'~'* ]]; then
    COMMIT_TARGET_ERROR='Blocked: git -C paths must be a literal path. Write the complete path directly in the command without variables, tilde expansion, or command substitution.'
    return 2
  fi

  [[ $path = /* ]] || path=$launch_dir/$path
  [[ -d $path ]] || return 1
  local root target_common session_common
  root=$(git -C "$path" rev-parse --show-toplevel 2>/dev/null) || return 1
  target_common=$(git -C "$root" rev-parse --git-common-dir 2>/dev/null) || return 1
  session_common=$(git -C "$session_root" rev-parse --git-common-dir 2>/dev/null) || return 1
  [[ $target_common = /* ]] || target_common=$root/$target_common
  [[ $session_common = /* ]] || session_common=$session_root/$session_common
  target_common=$(cd "$target_common" 2>/dev/null && pwd -P) || return 1
  session_common=$(cd "$session_common" 2>/dev/null && pwd -P) || return 1
  [[ $target_common = "$session_common" ]] || return 1
  COMMIT_TARGET=$root
  return 0
}
