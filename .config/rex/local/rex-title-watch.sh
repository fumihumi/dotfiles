#!/bin/bash
# 複数の Bash から起動されても、監視プロセスは一つだけにする。
umask 077
rex_command=$1
title_script=$2
lock_dir=$3

if ! mkdir "$lock_dir" 2>/dev/null; then
  watcher_pid=
  if [[ -r $lock_dir/pid ]]; then
    read -r watcher_pid < "$lock_dir/pid"
    if [[ $watcher_pid =~ ^[0-9]+$ ]] && kill -0 "$watcher_pid" 2>/dev/null; then
      exit 0
    fi
    rm -f "$lock_dir/pid"
    rmdir "$lock_dir" 2>/dev/null || exit 0
    mkdir "$lock_dir" 2>/dev/null || exit 0
  else
    # 他の起動処理が PID を書き込んでいる最中。
    exit 0
  fi
fi

printf '%s\n' "$$" > "$lock_dir/pid"
child_pid=
cleanup() {
  [[ -z $child_pid ]] || kill "$child_pid" 2>/dev/null
  rm -f "$lock_dir/pid"
  rmdir "$lock_dir" 2>/dev/null
}
trap cleanup EXIT
trap 'exit 0' HUP INT TERM

"$rex_command" --autostart=false do "$title_script" watch=true --all &
child_pid=$!
wait "$child_pid"
