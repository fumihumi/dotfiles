#!/usr/bin/env bash

set -euo pipefail

DRY_RUN=1
FORCE=1
SKIP_REASON=""
declare -a SKIP_PATTERNS=()
SKIP_FILE=""
declare -a REPORT_STATES=()
declare -a REPORT_MESSAGES=()
REPORT_COUNT=0
PLANNED_COMMAND=""
PROGRESS_ACTIVE=0

usage() {
  cat <<'USAGE'
Usage: linkingDotfile.sh [options]

Options:
  --apply         Apply changes (default: dry-run)
  -n, --dry-run   Print commands without executing them
  --no-force      Do not overwrite existing files/symlinks (skip conflicts)
  -h, --help      Show this help
USAGE
}

record() {
  REPORT_STATES[REPORT_COUNT]="$1"
  REPORT_MESSAGES[REPORT_COUNT]="$2"
  if [ -n "${PLANNED_COMMAND}" ]; then
    REPORT_MESSAGES[REPORT_COUNT]+=$'\n    [dry-run] '"${PLANNED_COMMAND}"
    PLANNED_COMMAND=""
  fi
  REPORT_COUNT=$((REPORT_COUNT + 1))
  if [ "${PROGRESS_ACTIVE}" -eq 0 ]; then
    printf '処理中 ' >&2
    PROGRESS_ACTIVE=1
  fi
  printf '.' >&2
}

print_report() {
  local state index count
  if [ "${DRY_RUN}" -eq 1 ]; then
    printf 'mode: dry-run (変更なし)\n'
  else
    printf 'mode: apply\n'
  fi

  for state in conflict unlinked linked skip backup mkdir relink link; do
    count=0
    for ((index = 0; index < REPORT_COUNT; index++)); do
      if [ "${REPORT_STATES[index]}" = "${state}" ]; then
        count=$((count + 1))
      fi
    done
    [ "${count}" -gt 0 ] || continue
    printf '\n%s (%d)\n' "${state}" "${count}"
    for ((index = 0; index < REPORT_COUNT; index++)); do
      if [ "${REPORT_STATES[index]}" = "${state}" ]; then
        printf '  %s\n' "${REPORT_MESSAGES[index]}"
      fi
    done
  done
}

finish() {
  local status=$?
  if [ "${PROGRESS_ACTIVE}" -eq 1 ]; then
    printf '\n' >&2
  fi
  print_report
  if [ "${status}" -ne 0 ]; then
    printf '\n処理を中断しました (exit: %d)。適用途中の場合、実行済みの変更は残っています。\n' "${status}" >&2
  elif [ "${DRY_RUN}" -eq 1 ]; then
    printf '\ndry-run complete! Run with --apply to apply changes.\n'
  else
    printf '\nlinked dotfiles complete!\n'
  fi
  return "${status}"
}

run() {
  if [ "${DRY_RUN}" -eq 1 ]; then
    printf -v PLANNED_COMMAND '%q ' "$@"
    PLANNED_COMMAND=${PLANNED_COMMAND% }
    return 0
  fi
  # ln の verbose 出力などは混ぜず、成功した処理を最後にまとめる。
  "$@" >/dev/null
}

load_skip_file() {
  local file="$1"
  [ -f "${file}" ] || return 0

  local line
  while IFS= read -r line || [ -n "${line}" ]; do
    # trim leading/trailing whitespace (bash parameter expansions)
    line="${line#${line%%[![:space:]]*}}"
    line="${line%${line##*[![:space:]]}}"

    [ -z "${line}" ] && continue
    case "${line}" in
      \#*) continue ;;
    esac
    SKIP_PATTERNS+=("${line}")
  done < "${file}"
}

should_skip() {
  local rel="$1"
  SKIP_REASON=""
  local pat
  for pat in "${SKIP_PATTERNS[@]}"; do
    if [[ "${rel}" == ${pat} ]]; then
      SKIP_REASON="${pat}"
      return 0
    fi
  done
  return 1
}

load_skip_patterns() {
  SKIP_FILE="${DOT_DIRECTORY}/.linkignore"
  if [ ! -f "${SKIP_FILE}" ]; then
    echo "Missing ${SKIP_FILE}. Create it to control what gets linked." >&2
    exit 1
  fi

  SKIP_PATTERNS=()
  load_skip_file "${SKIP_FILE}"
}

timestamp() {
  date +%Y%m%d%H%M%S
}

ensure_dir() {
  local dir="$1"
  if [ -L "${dir}" ]; then
    record conflict "${dir} (exists and is a symlink)"
    if [ "${FORCE}" -eq 0 ]; then
      record skip "${dir} (--no-force)"
      return 2
    fi
    local backup="${dir}.bak.$(timestamp)"
    run mv "${dir}" "${backup}" || return $?
    record backup "${dir} -> ${backup}"
  elif [ -d "${dir}" ]; then
    return 0
  elif [ -e "${dir}" ]; then
    record conflict "${dir} (exists and is not a directory)"
    if [ "${FORCE}" -eq 0 ]; then
      record skip "${dir} (--no-force)"
      return 2
    fi
    local backup="${dir}.bak.$(timestamp)"
    run mv "${dir}" "${backup}" || return $?
    record backup "${dir} -> ${backup}"
  fi
  run mkdir -p "${dir}" || return $?
  record mkdir "${dir}"
}

canonical_path() {
  local path="$1"

  case "${path}" in
    ~/*) path="${HOME}/${path#~/}" ;;
    ~) path="${HOME}" ;;
  esac

  local dir
  local base
  dir="$(dirname -- "${path}")"
  base="$(basename -- "${path}")"

  # dirname が存在する前提で絶対パス化（リンク先比較用途）
  (cd -P "${dir}" 2>/dev/null && printf '%s/%s\n' "$(pwd -P)" "${base}") || printf '%s\n' "${path}"
}

resolve_symlink_target() {
  local link_path="$1"
  local target

  target="$(readlink "${link_path}")" || return 1

  case "${target}" in
    /*)
      canonical_path "${target}"
      ;;
    *)
      (cd -P "$(dirname -- "${link_path}")" 2>/dev/null && canonical_path "${target}") || canonical_path "${target}"
      ;;
  esac
}

link_one() {
  local src="$1"
  local dest="$2"
  local ln_args=("-snv")
  local src_abs

  src_abs="$(canonical_path "${src}")"

  if [ "${FORCE}" -eq 1 ]; then
    ln_args+=("-f")
  fi

  if [ -L "${dest}" ]; then
    if [ "$(resolve_symlink_target "${dest}")" = "${src_abs}" ]; then
      record linked "${dest}"
      return 0
    fi
    record conflict "${dest} (symlink points elsewhere)"
    if [ "${FORCE}" -eq 0 ]; then
      record skip "${dest} (--no-force)"
      return 0
    fi
    run ln "${ln_args[@]}" "${src}" "${dest}"
    record relink "${dest} -> ${src}"
    return 0
  fi

  if [ -e "${dest}" ]; then
    record conflict "${dest} (exists and is not a symlink)"
    if [ "${FORCE}" -eq 0 ]; then
      record skip "${dest} (--no-force)"
      return 0
    fi
    local backup="${dest}.bak.$(timestamp)"
    run mv "${dest}" "${backup}"
    record backup "${dest} -> ${backup}"
    run ln "${ln_args[@]}" "${src}" "${dest}"
    record link "${dest} -> ${src}"
    return 0
  fi

  record unlinked "${dest}"
  run ln "${ln_args[@]}" "${src}" "${dest}"
  record link "${dest} -> ${src}"
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --apply)
      DRY_RUN=0
      ;;
    -n|--dry-run)
      DRY_RUN=1
      ;;
    --no-force)
      FORCE=0
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      break
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

GITHUB_USERNAME="fumihumi"
REPOSITORY_NAME="dotfiles"
# DOT_DIRECTORY="$(ghq root)/${GITHUB_USERNAME}/${REPOSITORY_NAME}"
DOT_DIRECTORY="${HOME}/Repositories/github.com/${GITHUB_USERNAME}/${REPOSITORY_NAME}"

if [ ! -d "${DOT_DIRECTORY}" ]; then
  echo "Dotfiles directory not found: ${DOT_DIRECTORY}" >&2
  exit 1
fi

cd "${DOT_DIRECTORY}"

# Load skip patterns (linking only)
load_skip_patterns
trap finish EXIT

GITCONFIG_FILE=".gitconfig"
link_one "${DOT_DIRECTORY}/${GITCONFIG_FILE}" "${HOME}/${GITCONFIG_FILE}"

for f in .??*
do
  # .claude はランタイムデータ(projects, plugins, cache 等)が大量に書き込まれる
  # ディレクトリなので、まるごとリンクせず管理対象の設定ファイルだけを個別にリンクする
  [[ ${f} = ".claude" ]] && continue
  if should_skip "${f}"; then
    record skip "${HOME}/${f} (pattern: ${SKIP_REASON})"
    continue
  fi
  link_one "${DOT_DIRECTORY}/${f}" "${HOME}/${f}"
done

config_dir_status=0
ensure_dir "${HOME}/.config" || config_dir_status=$?
if [ "${config_dir_status}" -ne 0 ] && [ "${config_dir_status}" -ne 2 ]; then
  exit "${config_dir_status}"
fi

# Claude Code の設定ファイルのみを ~/.claude 配下にリンクする
claude_dir_status=0
ensure_dir "${HOME}/.claude" || claude_dir_status=$?
if [ "${claude_dir_status}" -ne 0 ] && [ "${claude_dir_status}" -ne 2 ]; then
  exit "${claude_dir_status}"
fi
if [ "${claude_dir_status}" -eq 2 ]; then
  record skip "${HOME}/.claude/* (could not ensure directory; --no-force)"
else
  for f in CLAUDE.md settings.json statusline-command.sh; do
    if should_skip ".claude/${f}"; then
      record skip "${HOME}/.claude/${f} (pattern: ${SKIP_REASON})"
      continue
    fi
    link_one "${DOT_DIRECTORY}/.claude/${f}" "${HOME}/.claude/${f}"
  done
fi

# Link .config children individually so some dirs can stay local (e.g. gcloud)
if [ "${config_dir_status}" -eq 2 ]; then
  record skip "${HOME}/.config/* (could not ensure directory; --no-force)"
else
  shopt -s nullglob
  for entry in "${DOT_DIRECTORY}/.config"/*; do
    name="$(basename -- "${entry}")"
    if should_skip ".config/${name}"; then
      record skip "${HOME}/.config/${name} (pattern: ${SKIP_REASON})"
      continue
    fi
    link_one "${entry}" "${HOME}/.config/${name}"
  done
  shopt -u nullglob
fi

# Manage only specific Copilot assets (keep runtime files in ~/.copilot intact)
copilot_dir_status=0
ensure_dir "${HOME}/.copilot" || copilot_dir_status=$?
if [ "${copilot_dir_status}" -ne 0 ] && [ "${copilot_dir_status}" -ne 2 ]; then
  exit "${copilot_dir_status}"
fi
if [ "${copilot_dir_status}" -eq 2 ]; then
  record skip "${HOME}/.copilot/* (could not ensure directory; --no-force)"
else
  if should_skip ".copilot/prompts"; then
    record skip "${HOME}/.copilot/prompts (pattern: ${SKIP_REASON})"
  else
    link_one "${DOT_DIRECTORY}/.copilot/prompts" "${HOME}/.copilot/prompts"
  fi
  if should_skip ".copilot/skills"; then
    record skip "${HOME}/.copilot/skills (pattern: ${SKIP_REASON})"
  else
    link_one "${DOT_DIRECTORY}/.copilot/skills" "${HOME}/.copilot/skills"
  fi
fi
