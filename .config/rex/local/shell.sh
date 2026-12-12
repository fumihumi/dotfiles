# Rex の window 名に番号・ディレクトリ・プロンプトと同じ Git 状態を表示する。
[[ $- == *i* && -n ${REX_BLOCK:-} ]] || return 0

__dotfiles_rex_window_title() {
  local previous_status=$?
  local rex_command root label relative git_state

  rex_command=$(command -v rex 2>/dev/null)
  if [[ -z $rex_command ]]; then
    rex_command='/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex'
  fi
  [[ -x $rex_command ]] || return "$previous_status"
  __dotfiles_rex_start_title_watcher "$rex_command"

  root=$(git -C "$PWD" rev-parse --show-toplevel 2>/dev/null) || root=
  if [[ -n $root ]]; then
    label=${root##*/}
    # 論理パスと物理パスが異なる場合も Git ルートからの相対位置を出す。
    relative=$(git -C "$PWD" rev-parse --show-prefix 2>/dev/null)
    relative=${relative%/}
    [[ -z $relative ]] || label="$label/$relative"
    if declare -F git_prompt_string >/dev/null; then
      git_state=$(git_prompt_string)
    elif declare -F __git_ps1 >/dev/null; then
      git_state=$(__git_ps1)
    else
      git_state=$(git -C "$PWD" symbolic-ref --quiet --short HEAD 2>/dev/null)
      [[ -z $git_state ]] || git_state=" ($git_state)"
    fi
    label="$label$git_state"
  else
    label=${PWD##*/}
  fi
  [[ -n $label ]] || label=/
  # Rex のラベル上限に収め、ディレクトリ名の制御文字を除く。
  label=$(printf '%s' "$label" | LC_ALL=C tr -d '[:cntrl:]')
  # 先頭の番号用に余裕を残す。
  label=${label:0:116}
  [[ -n $label ]] || label=terminal

  # 同じディレクトリでも編集・commit 後には Git 状態を更新する。
  "$rex_command" --autostart=false --timeout 500ms do \
    -s "$REX_BLOCK" -b "$REX_BLOCK" \
    "$__dotfiles_rex_title_script" "title=$label" >/dev/null 2>&1
  return "$previous_status"
}

__dotfiles_rex_title_script="$(cd -- "${BASH_SOURCE[0]%/*}" && pwd)/rex-window-title.lua"

__dotfiles_rex_start_title_watcher() {
  local lock_dir="${TMPDIR:-/tmp}/dotfiles-rex-title-${UID}.lock"
  local watcher_pid=
  if [[ -r $lock_dir/pid ]]; then
    read -r watcher_pid < "$lock_dir/pid"
    if [[ $watcher_pid =~ ^[0-9]+$ ]] && kill -0 "$watcher_pid" 2>/dev/null; then
      return 0
    fi
  fi
  nohup /bin/bash "${__dotfiles_rex_title_script%/*}/rex-title-watch.sh" \
    "$1" "$__dotfiles_rex_title_script" "$lock_dir" \
    >"${lock_dir%.lock}.log" 2>&1 </dev/null &
}

# 履歴保存など既存のプロンプト処理を維持し、再読み込みでも重複させない。
if [[ $(declare -p PROMPT_COMMAND 2>/dev/null) == 'declare -a '* ]]; then
  if [[ " ${PROMPT_COMMAND[*]} " != *'__dotfiles_rex_window_title'* ]]; then
    PROMPT_COMMAND+=(__dotfiles_rex_window_title)
  fi
else
  case ${PROMPT_COMMAND:-} in
    *__dotfiles_rex_window_title*) ;;
    # z などが末尾に ; を付けるため、区切りには改行を使う。
    *) PROMPT_COMMAND="${PROMPT_COMMAND:+${PROMPT_COMMAND}$'\n'}__dotfiles_rex_window_title" ;;
  esac
fi
