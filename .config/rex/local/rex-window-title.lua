-- UTF-8 を途中で切らず、上にある項目を優先して ... にまとめる。
local function characters(text)
  local result = {}
  for char in text:gmatch("[%z\1-\127\194-\244][\128-\191]*") do
    result[#result + 1] = char
  end
  return result
end

local function shorten(text, limit)
  local chars = characters(text)
  if #chars <= limit then return text end
  return table.concat(chars, "", 1, limit - 3) .. "..."
end

local function summarize(names)
  local limit = 32
  if #names == 0 then return "Empty Session" end
  local label = ""
  for index, name in ipairs(names) do
    local candidate = label == "" and name or label .. " / " .. name
    local suffix = index < #names and " / ..." or ""
    if #characters(candidate .. suffix) > limit then
      if label == "" then return shorten(candidate .. suffix, limit) end
      return label .. " / ..."
    end
    label = candidate
  end
  return label
end

local function refresh()
  -- attach_all により、別 Session と新しく追加された Session も参照できる。
  local sessions, err = rex.call("session.attach_all", { event_scope = "session" })
  assert(sessions, err)
  local index = 0
  for _, session in ipairs(sessions.sessions or {}) do
    local view = rex.session.view{ session_id = session.session_id }
    -- 一覧取得直後に削除された Session は次の変更イベントで再計算する。
    if view then
      local names, seen = {}, {}
      for _, window in ipairs(view.windows or {}) do
        index = index + 1
        local owns_block = false
        for _, layer in ipairs(window.layers or {}) do
          for _, block in ipairs(layer.blocks or {}) do
            if block.block_id == rex.block_id then owns_block = true end
          end
        end

        local title = (window.label or ""):gsub("^%d+ ", "")
        if owns_block and type(rex.args.title) == "string" then title = rex.args.title end
        local label = shorten(tostring(index) .. " " .. title, 128)
        if label ~= window.label then
          local result, label_err = rex.session.set_window_label{
            session_id = session.session_id, window_id = window.window_id, label = label,
          }
          assert(result, label_err)
        end

        -- Git 状態・サブディレクトリを除いたルート名を上から順に集約する。
        local name = title:match("^(.-) %(") or title
        name = name:match("^([^/]+)") or name
        if name ~= "" and not seen[name] then
          names[#names + 1], seen[name] = name, true
        end
      end
      local label = summarize(names)
      if label ~= view.label then
        local result, label_err = rex.session.set_label{
          session_id = session.session_id, label = label,
        }
        assert(result, label_err)
      end
    end
  end
end

if rex.args.watch then
  local pending
  local function schedule()
    if pending then pending:cancel() end
    pending = rex.after(0.1, function()
      pending = nil
      refresh()
    end)
  end
  for _, event in ipairs({
    "session_view_changed", "session_created", "session_destroyed", "session_moved",
  }) do
    rex.on(event, schedule)
  end
end

refresh()
