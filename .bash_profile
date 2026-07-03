if ! command -v path_prepend >/dev/null 2>&1; then
  path_remove() {
    local remove="$1"
    local old_ifs="$IFS"
    local part
    local new_path=""

    IFS=:
    for part in $PATH; do
      if [ "$part" = "$remove" ]; then
        continue
      fi
      if [ -z "$new_path" ]; then
        new_path="$part"
      else
        new_path="$new_path:$part"
      fi
    done
    IFS="$old_ifs"
    PATH="$new_path"
  }

  path_prepend() {
    if [ -z "$1" ]; then
      return
    fi
    path_remove "$1"
    PATH="$1${PATH:+:$PATH}"
    export PATH
  }

  path_append() {
    if [ -z "$1" ]; then
      return
    fi
    path_remove "$1"
    PATH="${PATH:+$PATH:}$1"
    export PATH
  }
fi

if [ -z "${BREW_PREFIX:-}" ]; then
  BREW_PREFIX=$(/opt/homebrew/bin/brew --prefix 2>/dev/null)
fi

if [ -n "$BREW_PREFIX" ] && [ -x "$BREW_PREFIX/bin/brew" ]; then
  eval "$("$BREW_PREFIX/bin/brew" shellenv)"
  path_prepend "$BREW_PREFIX/sbin"
  path_prepend "$BREW_PREFIX/bin"
fi

if command -v mise >/dev/null 2>&1; then
  eval "$(mise activate bash)"
fi

if [ -f ~/.bashrc ] ; then
  . ~/.bashrc
fi


if [ -z "${GHQ_ROOT:-}" ] && command -v ghq >/dev/null 2>&1; then
  GHQ_ROOT=$(ghq root)
fi

if [ -n "$BREW_PREFIX" ] && [ -d "$BREW_PREFIX/etc/profile.d" ]; then
  for f in "$BREW_PREFIX"/etc/profile.d/*.sh; do
    if [ -f "$f" ]; then
      source "$f"
    fi
  done
fi

if [ -n "$BREW_PREFIX" ] && [ -d "$BREW_PREFIX/etc/bash_completion.d" ]; then
  for f in "$BREW_PREFIX"/etc/bash_completion.d/*.sh; do
    if [ -f "$f" ]; then
      source "$f"
    fi
  done
fi

# NOTE: after bash_completion.sh
for f in ~/.bash/*.rc; do source $f; done

if [ -d ~/.bash/completion.d ]; then
  for c in ~/.bash/completion.d/*; do source "$c"; done
fi

for f in ~/.bash/works/*.rc; do source $f; done

is_git_worktree() {
  if [ "$(git rev-parse --is-inside-work-tree 2>/dev/null)" = "true" ]; then
    toplevel=$(git rev-parse --show-toplevel 2>/dev/null)
    if [ -n "$toplevel" ] && [ -f "$toplevel/.git" ]; then
      echo " (worktree)"
    fi
  fi
}

git_prompt_string() {
  if type __git_ps1 &>/dev/null; then
    local branch="$(__git_ps1)"
    if [ -n "$branch" ]; then
      local short_hash=$(git rev-parse --short HEAD 2>/dev/null)
      echo "$branch:$short_hash$(is_git_worktree)"
    fi
  fi
}

export PS1='\[\033[34m\]{ \u }\[\033[31m\]$(git_prompt_string)\[\033[33m\] [\t]\[\033[34m\] \n\[\033[32m\](\W)\[\033[00m\]: \[\033[00m\]'

if command -v rustc &> /dev/null; then
  export RUBY_CONFIGURE_OPTS="--enable-yjit"
fi

### MANAGED BY RANCHER DESKTOP START (DO NOT EDIT)
path_prepend "/Users/takafumi.suzuki/.rd/bin"
### MANAGED BY RANCHER DESKTOP END (DO NOT EDIT)
path_prepend "/opt/homebrew/opt/curl/bin"
path_prepend "/opt/homebrew/opt/libpq/bin"

# .bash/bin フォルダのスクリプトをコマンドとして利用できるようにPATHに追加
export GIT_BIN_PATH="$GHQ_ROOT/github.com/fumihumi/dotfiles/.bash/bin"
export GIT_WORK_BIN_PATH="$GHQ_ROOT/github.com/fumihumi/dotfiles/.bash/works/bin"

path_prepend "$GIT_BIN_PATH"
path_prepend "$GIT_WORK_BIN_PATH"

# The next line updates PATH for the Google Cloud SDK.
if [ -f '/Users/takafumi.suzuki/Downloads/Chrome/google-cloud-sdk/path.bash.inc' ]; then . '/Users/takafumi.suzuki/Downloads/Chrome/google-cloud-sdk/path.bash.inc'; fi

# The next line enables shell command completion for gcloud.
if [ -f '/Users/takafumi.suzuki/Downloads/Chrome/google-cloud-sdk/completion.bash.inc' ]; then . '/Users/takafumi.suzuki/Downloads/Chrome/google-cloud-sdk/completion.bash.inc'; fi

# Added by swiftly
. "/Users/takafumi.suzuki/.swiftly/env.sh"
