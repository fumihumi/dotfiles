(() => {
  function start() {
    const isPortal = document.documentElement.hasAttribute('data-serve-portal');
    const isDataViewer = document.documentElement.hasAttribute('data-serve-viewer');
    const folderPrefix = document.documentElement.dataset.serveFolder || '';
    const host = document.createElement('div');
    host.id = '__serve-sidebar';
    host.style.cssText = 'all:initial!important;position:fixed!important;inset:0!important;z-index:2147483647!important;pointer-events:none!important;';
    const shadow = host.attachShadow({mode: 'open'});
    shadow.innerHTML = `
      <style>
        :host {
          --surface: #181c24; --text: #e5eaf2; --border: #343b48; --muted: #a5b1c2;
          --button: #242b37; --hover: #343e4f; --link-hover: #262e3b;
          --active: #263e66; --active-text: #b5d0ff;
        }
        :host([data-theme="light"]) {
          --surface: #f8fafc; --text: #182230; --border: #dce2eb; --muted: #64748b;
          --button: #fff; --hover: #e8edf5; --link-hover: #e9edf4;
          --active: #e0eaff; --active-text: #174baf;
        }
        * { box-sizing: border-box; }
        [hidden] { display: none !important; }
        aside {
          position: absolute; inset: 0 auto 0 0; width: var(--serve-sidebar-width, 280px);
          container: serve-sidebar / inline-size;
          display: flex; flex-direction: column; pointer-events: auto;
          background: var(--surface); color: var(--text);
          border-right: 1px solid var(--border);
          font: 14px/1.5 system-ui, sans-serif; text-align: left;
        }
        header { display: flex; align-items: center; gap: 6px; padding: 18px 12px; }
        strong { font-size: 16px; flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; }
        #count { color: var(--muted); font-size: 12px; white-space: nowrap; min-width: 0; overflow: hidden; text-overflow: ellipsis; }
        @container serve-sidebar (max-width: 220px) { #theme { display: none; } }
        button {
          flex-shrink: 0;
          cursor: pointer; border: 1px solid var(--border); border-radius: 7px;
          background: var(--button); color: var(--text); padding: 5px 10px;
          font: 14px/1.5 system-ui, sans-serif;
        }
        button:hover { background: var(--hover); }
        button:focus-visible, a:focus-visible { outline: 2px solid #568aee; outline-offset: 2px; }
        #open { position: absolute; top: 12px; left: 12px; pointer-events: auto; box-shadow: 0 2px 8px #0002; }
        #content-width { position: absolute; z-index: 1; top: 6px; right: 12px; display: flex; gap: 2px; padding: 2px; pointer-events: auto; background: var(--surface); border: 1px solid var(--border); border-radius: 7px; box-shadow: 0 2px 8px #0002; }
        #content-width button { border: 0; border-radius: 4px; padding: 3px 9px; font-size: 12px; background: transparent; color: var(--muted); }
        #content-width button[aria-pressed="true"] { background: var(--active); color: var(--active-text); }
        #content-width button:hover { background: var(--hover); }
        nav { overflow: auto; flex: 1; padding: 0 10px 12px; }
        ul { margin: 0; padding: 0; list-style: none; }
        li + li { margin-top: 2px; }
        a { display: block; color: inherit; text-decoration: none; padding: 10px; border-radius: 8px; overflow-wrap: anywhere; }
        #home { display: inline; padding: 0; border-radius: 2px; }
        a:hover { background: var(--link-hover); }
        a[aria-current="page"] { background: var(--active); color: var(--active-text); }
        .name { display: block; font-weight: 600; }
        .route { display: block; opacity: .65; font-size: 11px; margin-top: 3px; }
        nav a { padding: 6px 8px; border-radius: 5px; font-size: 13px; }
        .file-name, .folder-name { display: block; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
        summary { position: relative; display: flex; align-items: center; gap: 6px; padding: 6px 8px; padding-right: calc(30% + 8px); cursor: pointer; list-style: none; border-radius: 5px; font-size: 13px; }
        summary::-webkit-details-marker { display: none; }
        summary::before { content: '›'; flex: 0 0 10px; color: var(--muted); font-size: 16px; line-height: 1; transform-origin: 4px 50%; }
        details[open] > summary::before { transform: rotate(90deg); }
        summary:hover { background: var(--link-hover); }
        summary:focus-visible { outline: 2px solid #568aee; outline-offset: -2px; }
        details > ul { margin: 2px 0 4px 12px; padding-left: 6px; border-left: 1px solid var(--border); }
        nav a.folder-index { position: absolute; inset: 0 0 0 auto; width: 30%; display: flex; align-items: center; justify-content: center; padding: 0; color: var(--muted); font-size: 12px; opacity: .4; }
        nav a.folder-index:hover { background: var(--hover); }
        summary:hover .folder-index, .folder-index:focus-visible { opacity: 1; }
        footer { padding: 12px 16px; border-top: 1px solid var(--border); font-size: 12px; color: var(--muted); }
        #resize {
          position: absolute; top: 0; bottom: 0; right: -4px; width: 9px;
          cursor: col-resize; touch-action: none; outline: none;
        }
        #resize:hover, #resize:focus-visible, :host([data-resizing]) #resize { background: #568aee80; }
        :host([data-resizing]) aside { user-select: none; }
        footer { display: grid; gap: 8px; }
        #search { text-align: left; }
        dialog {
          pointer-events: auto; width: min(600px, calc(100vw - 32px)); max-height: 75vh;
          margin: min(15vh, 120px) auto; padding: 0; border: 1px solid var(--border);
          border-radius: 12px; background: var(--surface); color: var(--text);
          box-shadow: 0 24px 80px #0008; font: 14px/1.5 system-ui, sans-serif;
        }
        dialog[open] { display: flex; flex-direction: column; }
        dialog::backdrop { background: #0009; }
        #query { flex-shrink: 0; width: 100%; padding: 18px; border: 0; border-bottom: 1px solid var(--border); outline: none; background: var(--surface); color: var(--text); font: 16px/1.5 system-ui, sans-serif; }
        #query::placeholder { color: var(--muted); }
        #commands { overflow: auto; padding: 8px; min-height: 0; }
        #commands li { padding: 10px 12px; cursor: pointer; border-radius: 7px; overflow-wrap: anywhere; }
        #commands li[aria-selected="true"] { background: var(--active); color: var(--active-text); }
        #empty { padding: 24px; text-align: center; color: var(--muted); }
        .palette-hint { padding: 10px 18px; border-top: 1px solid var(--border); color: var(--muted); font-size: 12px; }
      </style>
      <button id="open" type="button" aria-label="サイドバーを開く" aria-controls="panel" aria-expanded="false" aria-keyshortcuts="Control+B" title="サイドバーを開く（Ctrl+B）" hidden>☰</button>
      <div id="content-width" role="group" aria-label="本文の横幅">
        <button id="width-normal" type="button" aria-pressed="true" title="本文を元の横幅で表示">通常</button>
        <button id="width-wide" type="button" aria-pressed="false" title="本文を画面の横幅に広げる">広め</button>
      </div>
      <aside id="panel" aria-label="serve のページ一覧">
        <header><strong><a id="home" aria-label="ポータルへ戻る" title="ポータルへ戻る" target="_self">serve</a></strong><span id="count"></span><button id="theme" type="button"></button><button id="close" type="button" aria-label="サイドバーを閉じる" aria-controls="panel" aria-expanded="true" aria-keyshortcuts="Control+B" title="サイドバーを閉じる（Ctrl+B）">‹</button></header>
        <nav aria-label="公開中のページ"><ul></ul></nav>
        <footer><button id="search" type="button" aria-haspopup="dialog" aria-keyshortcuts="Meta+K Control+K">検索 ⌘K</button><span id="hint">Ctrl+B で開閉</span></footer>
        <div id="resize" role="separator" tabindex="0" aria-label="サイドバーの幅" aria-orientation="vertical" aria-controls="panel" title="ドラッグまたは左右キーで幅を調整"></div>
      </aside>
      <dialog id="palette" aria-label="ファイルを検索">
        <input id="query" type="text" role="combobox" aria-label="ファイル名またはパスを検索" aria-autocomplete="list" aria-controls="commands" aria-expanded="false" placeholder="ファイル名またはパスを検索…" autocomplete="off" spellcheck="false">
        <ul id="commands" role="listbox" aria-label="検索結果"></ul>
        <p id="empty" role="status" hidden>一致するファイルがありません</p>
        <div class="palette-hint">↑↓ 選択 · Enter 開く · Esc 閉じる</div>
      </dialog>`;
    document.body.append(host);
    shadow.querySelector('#home').href = new URL('/', location.origin).href;

    // Reserve space on wide screens; narrow screens use an overlay.
    const layout = document.createElement('style');
    layout.textContent = '@media (min-width: 701px) { html { margin-left: var(--__serve-sidebar-width, 280px) !important; } }';
    document.head.append(layout);
    const panel = shadow.querySelector('#panel');
    const open = shadow.querySelector('#open');
    const close = shadow.querySelector('#close');
    const themeButton = shadow.querySelector('#theme');
    const resize = shadow.querySelector('#resize');
    const widthKey = '__serve:sidebar-width';
    const themeKey = '__serve:sidebar-theme';
    const contentWidthKey = '__serve:content-width';
    function readSetting(key) {
      try { return localStorage.getItem(key); } catch (_) { return null; }
    }
    function saveSetting(key, value) {
      try { localStorage.setItem(key, String(value)); } catch (_) {}
    }
    const contentWidthStyle = document.createElement('style');
    contentWidthStyle.textContent = 'html[data-serve-content-width="wide"] [data-serve-width-container] { max-width: none !important; width: auto !important; min-width: 0 !important; }';
    document.head.append(contentWidthStyle);
    function setContentWidth(value) {
      const mode = value === 'wide' ? 'wide' : 'normal';
      if (mode === 'wide') {
        const containers = document.querySelectorAll('main, [role="main"], body > article, body > .container, body > .wrapper');
        document.body.setAttribute('data-serve-width-container', '');
        for (const container of containers) {
          for (let element = container; element && element !== document.documentElement; element = element.parentElement) {
            element.setAttribute('data-serve-width-container', '');
          }
        }
      }
      document.documentElement.dataset.serveContentWidth = mode;
      shadow.querySelector('#width-normal').setAttribute('aria-pressed', String(mode === 'normal'));
      shadow.querySelector('#width-wide').setAttribute('aria-pressed', String(mode === 'wide'));
    }
    setContentWidth(readSetting(contentWidthKey));
    for (const mode of ['normal', 'wide']) {
      shadow.querySelector('#width-' + mode).addEventListener('click', () => {
        setContentWidth(mode); saveSetting(contentWidthKey, mode);
      });
    }
    let theme;
    function setTheme(value) {
      theme = value === 'light' ? 'light' : 'dark';
      host.dataset.theme = theme;
      if (isPortal || isDataViewer || folderPrefix) document.documentElement.dataset.serveTheme = theme;
      // all:initial on the host otherwise overrides a shadow :host color-scheme rule.
      host.style.setProperty('color-scheme', theme, 'important');
      themeButton.textContent = theme === 'dark' ? '☀' : '☾';
      themeButton.title = theme === 'dark' ? 'ライトモードに切り替える' : 'ダークモードに切り替える';
      themeButton.setAttribute('aria-label', themeButton.title);
    }
    setTheme(readSetting(themeKey));
    themeButton.addEventListener('click', () => {
      setTheme(theme === 'dark' ? 'light' : 'dark');
      saveSetting(themeKey, theme);
    });

    function normalizedWidth(value) {
      const width = Number(value);
      return Number.isFinite(width) && width >= 160 && width <= 640 ? width : 280;
    }
    let preferredWidth = normalizedWidth(readSetting(widthKey));
    function widthBounds() {
      const max = Math.max(80, Math.min(640, innerWidth <= 700 ? innerWidth * .85 : innerWidth - 320));
      return {min: Math.min(160, max), max: Math.floor(max)};
    }
    function applyWidth() {
      const bounds = widthBounds();
      const width = Math.round(Math.max(bounds.min, Math.min(preferredWidth, bounds.max)));
      host.style.setProperty('--serve-sidebar-width', width + 'px');
      document.documentElement.style.setProperty('--__serve-sidebar-width', width + 'px', 'important');
      resize.setAttribute('aria-valuemin', String(Math.round(bounds.min)));
      resize.setAttribute('aria-valuemax', String(bounds.max));
      resize.setAttribute('aria-valuenow', String(width));
      resize.setAttribute('aria-valuetext', width + ' ピクセル');
      return width;
    }
    function setWidth(value) {
      const bounds = widthBounds();
      preferredWidth = Math.round(Math.max(bounds.min, Math.min(value, bounds.max)));
      applyWidth();
    }
    applyWidth();
    window.addEventListener('resize', applyWidth);
    let drag;
    resize.addEventListener('pointerdown', event => {
      if (event.button !== 0 || !event.isPrimary) return;
      event.preventDefault();
      resize.focus();
      drag = {id: event.pointerId, x: event.clientX, width: applyWidth()};
      resize.setPointerCapture(event.pointerId);
      host.dataset.resizing = '';
    });
    resize.addEventListener('pointermove', event => {
      if (drag && event.pointerId === drag.id) setWidth(drag.width + event.clientX - drag.x);
    });
    function finishResize(event) {
      if (!drag || event.pointerId !== drag.id) return;
      drag = null;
      delete host.dataset.resizing;
      saveSetting(widthKey, preferredWidth);
    }
    resize.addEventListener('pointerup', finishResize);
    resize.addEventListener('pointercancel', finishResize);
    resize.addEventListener('lostpointercapture', finishResize);
    resize.addEventListener('keydown', event => {
      const step = event.shiftKey ? 32 : 16;
      const bounds = widthBounds();
      const widths = {ArrowLeft: applyWidth() - step, ArrowRight: applyWidth() + step, Home: bounds.min, End: bounds.max};
      if (!(event.key in widths)) return;
      event.preventDefault();
      event.stopPropagation();
      setWidth(widths[event.key]);
      saveSetting(widthKey, preferredWidth);
    });
    window.addEventListener('storage', event => {
      if (event.storageArea !== localStorage) return;
      if (event.key === themeKey || event.key === null) setTheme(readSetting(themeKey));
      if (event.key === contentWidthKey || event.key === null) setContentWidth(readSetting(contentWidthKey));
      if (!drag && (event.key === widthKey || event.key === null)) {
        preferredWidth = normalizedWidth(readSetting(widthKey));
        applyWidth();
      }
    });
    const storageKey = '__serve:sidebar-closed';
    let collapsed = false;
    try { collapsed = !isPortal && sessionStorage.getItem(storageKey) === 'true'; } catch (_) {}
    function setCollapsed(value) {
      collapsed = value;
      const focused = shadow.activeElement;
      panel.hidden = value;
      open.hidden = !value;
      layout.disabled = value;
      open.setAttribute('aria-expanded', String(!value));
      close.setAttribute('aria-expanded', String(!value));
      if (focused) (value ? open : close).focus();
      try { sessionStorage.setItem(storageKey, String(value)); } catch (_) {}
    }
    setCollapsed(collapsed);
    open.addEventListener('click', () => setCollapsed(false));
    close.addEventListener('click', () => setCollapsed(true));
    const palette = shadow.querySelector('#palette');
    const query = shadow.querySelector('#query');
    const commands = shadow.querySelector('#commands');
    let availablePages = [];
    let matches = [];
    let selectedIndex = 0;
    let previousFocus;
    const normalize = value => value.normalize('NFKC').toLocaleLowerCase();
    function selectMatch(index) {
      selectedIndex = matches.length ? (index + matches.length) % matches.length : 0;
      [...commands.children].forEach((option, i) => option.setAttribute('aria-selected', String(i === selectedIndex)));
      const active = commands.children[selectedIndex];
      if (active) {
        query.setAttribute('aria-activedescendant', active.id);
        active.scrollIntoView({block: 'nearest'});
      } else query.removeAttribute('aria-activedescendant');
    }
    function openMatch(index) {
      if (matches[index]) location.assign(new URL(matches[index].URL, location.origin).href);
    }
    function searchScore(page, terms) {
      const route = decodeURIComponent(page.URL);
      const folder = route.endsWith('/') ? route : route.slice(0, route.lastIndexOf('/') + 1);
      const fields = [normalize(page.Name), normalize(folder)].map((text, index) => ({text, used: new Uint8Array(text.length), base: index * 40}));
      let score = 0;
      for (const term of terms) {
        let best;
        for (const field of fields) {
          for (let index = field.text.indexOf(term); index >= 0; index = field.text.indexOf(term, index + 1)) {
            if (field.used.subarray(index, index + term.length).some(Boolean)) continue;
            const boundary = index === 0 || /[\s/_.-]/.test(field.text[index - 1]);
            const rank = field.base + (boundary ? 0 : 20) + index / 1000;
            if (!best || rank < best.rank) best = {field, index, rank};
          }
        }
        if (!best) return Infinity;
        best.field.used.fill(1, best.index, best.index + term.length);
        score += best.rank;
      }
      return score;
    }
    function renderMatches() {
      const terms = [...new Set(normalize(query.value).trim().split(/\s+/).filter(Boolean))].sort((a, b) => b.length - a.length);
      matches = terms.length ? availablePages.map(page => ({page, score: searchScore(page, terms)}))
        .filter(result => Number.isFinite(result.score)).sort((a, b) => a.score - b.score)
        .map(result => result.page) : availablePages;
      commands.replaceChildren(...matches.map((page, index) => {
        const option = document.createElement('li');
        option.id = '__serve-option-' + index;
        option.setAttribute('role', 'option');
        const name = document.createElement('span');
        name.className = 'name'; name.textContent = page.Name;
        const route = document.createElement('span');
        route.className = 'route'; route.textContent = decodeURIComponent(page.URL);
        option.append(name, route);
        option.addEventListener('pointermove', () => selectMatch(index));
        option.addEventListener('click', () => openMatch(index));
        return option;
      }));
      shadow.querySelector('#empty').hidden = matches.length > 0;
      selectMatch(Math.min(selectedIndex, matches.length - 1));
    }
    function openPalette() {
      if (palette.open) return;
      previousFocus = shadow.activeElement || document.activeElement;
      query.value = ''; selectedIndex = 0;
      palette.showModal(); query.setAttribute('aria-expanded', 'true');
      renderMatches(); query.focus(); refreshPages();
    }
    shadow.querySelector('#search').addEventListener('click', openPalette);
    palette.addEventListener('close', () => {
      query.setAttribute('aria-expanded', 'false');
      if (previousFocus && previousFocus.isConnected) previousFocus.focus();
    });
    palette.addEventListener('click', event => {
      const rect = palette.getBoundingClientRect();
      if (event.target === palette && (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom)) palette.close();
    });
    query.addEventListener('input', () => { selectedIndex = 0; renderMatches(); });
    query.addEventListener('keydown', event => {
      if (event.isComposing) return;
      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault(); selectMatch(selectedIndex + (event.key === 'ArrowDown' ? 1 : -1));
      } else if (event.key === 'Enter') { event.preventDefault(); openMatch(selectedIndex); }
    });
    window.addEventListener('keydown', event => {
      if (event.isComposing) return;
      if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'k') {
        event.preventDefault(); event.stopPropagation();
        if (!event.repeat) { if (palette.open) palette.close(); else openPalette(); }
        return;
      }
      if (palette.open) return;
      if (event.ctrlKey && !event.altKey && !event.metaKey && !event.shiftKey && event.key.toLowerCase() === 'b') {
        event.preventDefault();
        event.stopPropagation();
        if (!event.repeat) setCollapsed(!collapsed);
      }
    }, true);

    const folderKey = '__serve:folder-states';
    let folderStates = new Map();
    try {
      const saved = JSON.parse(readSetting(folderKey) || '{}');
      folderStates = new Map(Object.entries(saved).filter(([, value]) => typeof value === 'boolean'));
    } catch (_) {}
    let revealCurrent = true;
    function renderNavigation(pages) {
      const root = {folders: new Map(), pages: []};
      for (const page of pages) {
        const pathname = new URL(page.URL, location.origin).pathname;
        const parts = pathname.split('/').filter(Boolean);
        const folders = pathname.endsWith('/') ? parts : parts.slice(0, -1);
        let parent = root;
        let key = '';
        for (const part of folders) {
          key += '/' + part;
          if (!parent.folders.has(part)) parent.folders.set(part, {key: key + '/', name: decodeURIComponent(part), folders: new Map(), pages: [], current: false});
          parent = parent.folders.get(part);
          if (pathname === location.pathname || (folderPrefix && folderPrefix.startsWith(parent.key))) parent.current = true;
        }
        parent.pages.push(page);
      }
      function children(node) {
        const items = [];
        const folders = [...node.folders.values()].sort((a, b) => a.name.localeCompare(b.name, undefined, {numeric: true}));
        for (const folder of folders) {
          const item = document.createElement('li');
          const details = document.createElement('details');
          details.dataset.folder = folder.key;
          details.open = (revealCurrent && folder.current) || folderStates.get(folder.key) === true;
          if (revealCurrent && folder.current) folderStates.set(folder.key, true);
          const summary = document.createElement('summary');
          summary.title = decodeURIComponent(folder.key);
          const name = document.createElement('span');
          name.className = 'folder-name'; name.textContent = folder.name;
          summary.append(name);
          const index = document.createElement('a');
          index.className = 'folder-index'; index.href = new URL(folder.key, location.origin).href;
          index.textContent = '↗'; index.title = folder.name + ' の目次を開く';
          index.setAttribute('aria-label', index.title);
          if (folder.key === folderPrefix) index.setAttribute('aria-current', 'page');
          index.addEventListener('click', event => event.stopPropagation());
          summary.append(index);
          const group = document.createElement('ul');
          group.append(...children(folder));
          details.append(summary, group);
          details.addEventListener('toggle', () => {
            if (!details.isConnected) return;
            folderStates.set(folder.key, details.open);
            saveSetting(folderKey, JSON.stringify(Object.fromEntries(folderStates)));
          });
          item.append(details); items.push(item);
        }
        for (const page of [...node.pages].sort((a, b) => a.Name.localeCompare(b.Name, undefined, {numeric: true}))) {
          const item = document.createElement('li');
          const link = document.createElement('a');
          link.href = new URL(page.URL, location.origin).href;
          link.target = '_self'; link.title = decodeURIComponent(page.URL);
          if (new URL(link.href).pathname === location.pathname) link.setAttribute('aria-current', 'page');
          const name = document.createElement('span');
          name.className = 'file-name'; name.textContent = page.Name;
          link.append(name); item.append(link); items.push(item);
        }
        return items;
      }
      shadow.querySelector('nav > ul').replaceChildren(...children(root));
      revealCurrent = false;
    }

    function renderFolderIndex(pages) {
      if (!folderPrefix) return;
      const contents = pages.filter(page => new URL(page.URL, location.origin).pathname.startsWith(folderPrefix));
      document.querySelector('#folder-pages').replaceChildren(...contents.map(page => {
        const item = document.createElement('li');
        const link = document.createElement('a');
        link.href = new URL(page.URL, location.origin).href;
        link.textContent = decodeURIComponent(new URL(link.href).pathname.slice(folderPrefix.length)) || page.Name;
        item.append(link); return item;
      }));
      document.querySelector('#folder-count').textContent = contents.length + ' ファイル';
    }

    let refreshID = 0;
    async function refreshPages() {
      const id = ++refreshID;
      try {
        const response = await fetch(new URL('/__serve/pages', location.origin), {cache: 'no-store'});
        if (!response.ok) throw new Error('一覧の取得に失敗しました');
        const pages = await response.json();
        if (id !== refreshID) return;
        availablePages = pages;
        renderFolderIndex(pages);
        if (palette.open) renderMatches();
        renderNavigation(pages);
        shadow.querySelector('#count').textContent = pages.length + ' ページ';
        shadow.querySelector('#hint').textContent = 'Ctrl+B で開閉';
      } catch (_) {
        shadow.querySelector('#hint').textContent = '一覧を取得できません。再接続時に更新します。';
      }
    }

    let revision;
    const events = new EventSource(new URL('/__serve/events?page=' + encodeURIComponent(location.pathname), location.origin));
    events.addEventListener('revision', event => {
      if (revision !== undefined && revision !== event.data) location.reload();
      revision = event.data;
      refreshPages();
    });
    events.addEventListener('pages', refreshPages);
    events.addEventListener('removed', () => { events.close(); location.replace(new URL('/', location.origin).href); });
    refreshPages();
    window.addEventListener('pagehide', () => events.close());
    window.addEventListener('pageshow', event => { if (event.persisted) location.reload(); });
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start, {once: true});
  else start();
})();
