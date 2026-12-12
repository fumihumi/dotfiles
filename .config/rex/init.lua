
-- Ctrl+B を押して離してから、次のキーを押す
local function bind(key, action, args)
  rex.bind("ctrl+b>" .. key, action, args)
end

-- ペイン移動
bind("h", "pane.focus.left")
bind("j", "pane.focus.down")
bind("k", "pane.focus.up")
bind("l", "pane.focus.right")

-- 分割：| で左右、- で上下
-- | は Shift を適用する前のキーで指定する
bind("shift+\\", "pane.split", { direction = "right" })
bind("-", "pane.split", { direction = "down" })

-- ペイン操作
bind("x", "pane.close")
bind("z", "pane.zoom")
bind("shift+p", "pane.rename")
bind("tab", "pane.focus_next")
bind("shift+tab", "pane.focus_previous")

-- tmux と同じ prefix + [ で Vim 風のコピーモードへ入る
bind("[", "pane.copy_mode.enter")

-- タブ操作
bind("c", "client.tab.new")
bind("n", "client.tab.next")
bind("p", "client.tab.previous")
bind("shift+t", "client.tab.rename")
bind("shift+x", "client.tab.close")

for i = 1, 9 do
  bind(tostring(i), "client.tab.goto", { index = i })
end

-- Herdr の workspace 選択に近い操作
bind("w", "session.switch")
bind("shift+n", "session.new")
bind("shift+w", "session.rename")

-- サイドバー
bind("b", "client.sidebar.toggle")

-- 大文字 R で設定を再読み込み（小文字 r はリサイズモード）
bind("shift+r", "client.config.reload")

-- Ctrl+B 自体を端末に送る
bind("ctrl+b", "pane.send_key", { key = "ctrl+b" })

rex.mode("resize", { exclusive = true })
bind("r", "client.mode.enter", { name = "resize" })

for key, direction in pairs({
  h = "left", j = "down", k = "up", l = "right",
}) do
  rex.bind("resize/" .. key, "pane.resize", {
    direction = direction,
    amount = 3,
  })
end

rex.bind("resize/enter", "client.mode.exit")
