# .bashrc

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

# オリジナルのTERM=xtermはカラー表示できないと思われる。
if [ "$TERM" == xterm ]; then
    export TERM=xterm-color
fi

path_append "$HOME/.mos/bin"

export EDITOR=nvim
export TIG_EDITOR=nvim
export GIT_EDITOR=nvim
export PROMPT_COMMAND='history -a; history -r'
export LANG=ja_JP.UTF-8
export LSCOLORS=gxfxcxdxbxegedabagacad
export GREP_COLOR='1;37;41'
export GIT_PS1_SHOWDIRTYSTATE=true

. "$HOME/.cargo/env"

### MANAGED BY RANCHER DESKTOP START (DO NOT EDIT)
path_prepend "/Users/takafumi.suzuki/.rd/bin"
### MANAGED BY RANCHER DESKTOP END (DO NOT EDIT)

[[ "$TERM_PROGRAM" == "kiro" ]] && . "$(kiro --locate-shell-integration-path bash)"
