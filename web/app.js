(() => {
  const DEMO_ITEMS = [
    {
      key: "demo:apple-bipbop",
      source_id: "demo",
      source_name: "内置演示",
      vod_id: "apple-bipbop",
      title: "Apple HLS 4K 演示片",
      poster: "https://images.unsplash.com/photo-1536440136628-849c177e76a1?auto=format&fit=crop&w=1400&q=80",
      year: "2026",
      area: "Apple TV 风格",
      type_name: "演示",
      remarks: "4K HLS",
      actor: "原生 WebView + Go 极速引擎",
      blurb: "当前尚未配置自定义影视源。你可以直接点击「播放」体验系统原生 WebView 硬件解码 HLS 流畅播放，或前往顶部「源管理」添加你自己的 MacCMS 影视源。",
      episodes: [
        { name: "HLS 测试流", url: "https://devstreaming-cdn.apple.com/videos/streaming/examples/img_bipbop_adv_example_fmp4/master.m3u8" }
      ]
    },
    {
      key: "demo:mux-test",
      source_id: "demo",
      source_name: "内置演示",
      vod_id: "mux-test",
      title: "深空漫游 · 影院测试流",
      poster: "https://images.unsplash.com/photo-1451187580459-43490279c0fa?auto=format&fit=crop&w=1200&q=80",
      year: "2025",
      area: "演示",
      type_name: "科幻",
      remarks: "HD",
      actor: "Mux Public HLS",
      blurb: "极低内存占用、无 Electron 内核负担。支持多源聚合搜索、自动记录播放进度与片单收藏。",
      episodes: [
        { name: "正片", url: "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8" }
      ]
    }
  ];

  const state = {
    view: "home",
    sources: [],
    favorites: [],
    history: [],
    homeItems: [],
    currentVideo: null,
    currentEpIdx: 0,
    hls: null,
    saveTimer: null,
    idleTimer: null,
    heroItems: [],
    heroIdx: 0,
    heroTimer: null,
    discover: null,
    tmdbKey: ""
  };

  const $ = (id) => document.getElementById(id);

  function proxyImg(url) {
    if (!url) return "";
    if (url.startsWith("https://images.unsplash.com/")) return url;
    return `/api/proxy?url=${encodeURIComponent(url)}`;
  }

  function toast(msg) {
    const el = $("toast");
    el.textContent = msg;
    el.classList.remove("hidden");
    clearTimeout(toast._t);
    toast._t = setTimeout(() => el.classList.add("hidden"), 2200);
  }

  async function api(path, opts = {}) {
    const res = await fetch(path, {
      headers: { "Content-Type": "application/json" },
      ...opts
    });
    return res.json();
  }

  function switchView(view) {
    state.view = view;
    document.querySelectorAll(".view").forEach((v) => v.classList.remove("active"));
    $(`view-${view}`).classList.add("active");
    document.querySelectorAll(".pill-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.view === view);
    });
    if (view === "search") {
      setTimeout(() => $("searchInput").focus(), 60);
    } else if (view === "library") {
      renderFavorites();
    } else if (view === "sources") {
      renderSources();
    }
  }

  function isFav(key) {
    return state.favorites.some((f) => f.key === key);
  }

  async function toggleFav(item) {
    const res = await api("/api/favorites", {
      method: "POST",
      body: JSON.stringify({
        key: item.key,
        source_id: item.source_id,
        source_name: item.source_name || "",
        vod_id: item.vod_id,
        title: item.title,
        poster: item.poster,
        year: item.year || "",
        remarks: item.remarks || ""
      })
    });
    await loadUserData();
    toast(res.added ? "已加入我的片单" : "已从片单移除");
    return res.added;
  }

  function attachImgFallback(img, rawUrl, title) {
    if (!img) return;
    img.referrerPolicy = "no-referrer";
    img.dataset.step = "0";
    img.onerror = () => {
      if (img.dataset.step === "0" && rawUrl) {
        img.dataset.step = "1";
        img.src = rawUrl;
        return;
      }
      const fb = document.createElement("div");
      fb.className = "poster-fallback";
      fb.textContent = title || "LumenTV";
      img.replaceWith(fb);
    };
  }

  function renderHero(idx = 0) {
    const hero = $("heroContainer");
    const items = state.heroItems;
    if (!items.length) {
      hero.innerHTML = "";
      return;
    }
    state.heroIdx = ((idx % items.length) + items.length) % items.length;
    const item = items[state.heroIdx];
    const isWideHero = Boolean(item.backdrop);
    hero.classList.toggle("hero-backdrop", isWideHero);

    const bgUrl = isWideHero ? item.backdrop : item.poster;
    const favKey = item.key || item.id;
    const favLabel = isFav(favKey) ? "✓ 已在片单" : "+ 加入片单";
    const dotsHTML = items.length > 1
      ? `<div class="hero-dots">${items.map((_, i) => `<button class="hero-dot ${i === state.heroIdx ? "active" : ""}" data-idx="${i}"></button>`).join("")}</div>`
      : "";

    const badgeParts = [
      item.category || item.source_name || "精选",
      item.rating ? `★ ${item.rating}` : "",
      item.year || "",
      item.remarks || ""
    ].filter(Boolean);

    hero.innerHTML = `
      <div class="hero-bg" style="background-image:url('${proxyImg(bgUrl)}'), url('${bgUrl || ""}')"></div>
      <div class="hero-inner">
        <div class="hero-body">
          <div class="hero-badge">${badgeParts.map((p) => `<span>${escapeHTML(p)}</span>`).join("<span>·</span>")}</div>
          <h1 class="hero-title">${escapeHTML(item.title)}</h1>
          <p class="hero-desc">${escapeHTML(item.overview || item.blurb || "点击立即观看，自动聚合你的全部影视源。")}</p>
          <div class="hero-actions">
            <button class="btn-primary" id="heroPlayBtn">▶ 立即播放</button>
            <button class="btn-glass" id="heroFavBtn">${favLabel}</button>
            <button class="btn-glass" id="heroInfoBtn">详情</button>
          </div>
        </div>
        ${isWideHero ? "" : `<div class="hero-poster-wrap" id="heroPosterCard"><img src="${proxyImg(item.poster)}" alt="${escapeHTML(item.title)}" /></div>`}
      </div>
      ${dotsHTML}
    `;
    if (!isWideHero) {
      attachImgFallback(hero.querySelector("#heroPosterCard img"), item.poster, item.title);
      $("heroPosterCard").onclick = () => openSmartDetail(item);
    }
    $("heroPlayBtn").onclick = () => openSmartDetail(item, true);
    $("heroInfoBtn").onclick = () => openSmartDetail(item, false);
    $("heroFavBtn").onclick = async () => {
      await toggleFav({
        key: favKey,
        source_id: item.source_id || item.provider || "meta",
        source_name: item.source_name || item.category || "精选",
        vod_id: item.vod_id || item.id || item.title,
        title: item.title,
        poster: item.poster,
        year: item.year || "",
        remarks: item.rating ? `★ ${item.rating}` : (item.remarks || "")
      });
      renderHero(state.heroIdx);
    };
    hero.querySelectorAll(".hero-dot").forEach((d) => {
      d.onclick = () => {
        renderHero(Number(d.dataset.idx));
        resetHeroTimer();
      };
    });
  }

  function resetHeroTimer() {
    clearInterval(state.heroTimer);
    if (state.heroItems.length > 1) {
      state.heroTimer = setInterval(() => {
        if (state.view === "home" && $("playerOverlay").classList.contains("hidden")) {
          renderHero(state.heroIdx + 1);
        }
      }, 7000);
    }
  }

  function createPosterCard(item, opts = {}) {
    const div = document.createElement("div");
    const isTop10 = Boolean(opts.rank);
    const isWide = opts.style === "wide" && item.backdrop;
    div.className = "card" + (isWide ? " card-wide" : "") + (isTop10 ? " card-top10" : "");
    const imgUrl = isWide ? item.backdrop : item.poster;
    div.innerHTML = `
      ${isTop10 ? `<div class="top10-rank">${opts.rank}</div>` : ""}
      <div style="width:100%">
        <div class="card-poster">
          <img loading="lazy" src="${proxyImg(imgUrl)}" alt="${escapeHTML(item.title)}" />
          ${item.rating ? `<span class="rating-pill">★ ${escapeHTML(item.rating)}</span>` : ""}
          ${item.remarks ? `<span class="card-tag">${escapeHTML(item.remarks)}</span>` : ""}
        </div>
        <div class="card-title">${escapeHTML(item.title)}</div>
        <div class="card-meta">${escapeHTML([item.year, item.category || item.source_name].filter(Boolean).join(" · "))}</div>
      </div>
    `;
    attachImgFallback(div.querySelector("img"), imgUrl, item.title);
    div.onclick = () => openSmartDetail(item, false);
    return div;
  }

  function renderContinueWatching() {
    const row = $("continueRow");
    const list = $("continueList");
    if (!state.history.length) {
      row.classList.add("hidden");
      return;
    }
    row.classList.remove("hidden");
    list.innerHTML = "";
    state.history.forEach((h) => {
      const pct = h.duration > 0 ? Math.min(100, Math.round((h.position / h.duration) * 100)) : 8;
      const div = document.createElement("div");
      div.className = "card card-wide";
      div.innerHTML = `
        <div class="card-poster">
          <img loading="lazy" src="${proxyImg(h.poster)}" alt="${escapeHTML(h.title)}" />
          <span class="card-tag">${escapeHTML(h.episode_name || "继续")}</span>
          <div class="progress-track"><div class="progress-fill" style="width:${pct}%"></div></div>
        </div>
        <div class="card-title">${escapeHTML(h.title)}</div>
        <div class="card-meta">${escapeHTML(h.source_name || "")} · 已看 ${pct}%</div>
      `;
      div.onclick = () => {
        if (h.episode_url) {
          startPlayer({
            key: h.key,
            source_id: h.source_id,
            source_name: h.source_name,
            vod_id: h.vod_id,
            title: h.title,
            poster: h.poster,
            episodes: [{ name: h.episode_name || "正片", url: h.episode_url }]
          }, 0, h.position || 0);
        } else {
          openDetail(h);
        }
      };
      list.appendChild(div);
    });
  }

  function classifyChannel(item) {
    const t = `${item.type_name || ""}`;
    if (/电影|动作片|喜剧片|爱情片|科幻片|恐怖片|剧情片|战争片|悬疑片|犯罪片|纪录片/.test(t)) return "热门电影";
    if (/剧|连续剧|韩剧|美剧|日剧|国产剧|大陆剧|港剧|台剧|泰剧|欧美剧|短剧/.test(t)) return "精选剧集";
    if (/动漫|动画|番剧/.test(t)) return "人气动漫";
    if (/综艺|真人秀|脱口秀/.test(t)) return "综艺娱乐";
    return "精选推荐";
  }

  function buildShelf(title, items, style = "poster") {
    const shelf = document.createElement("div");
    shelf.className = "shelf";
    shelf.innerHTML = `
      <div class="shelf-header">
        <h2>${escapeHTML(title)}</h2>
        <div class="shelf-nav">
          <button class="shelf-arrow prev" aria-label="向左">‹</button>
          <button class="shelf-arrow next" aria-label="向右">›</button>
        </div>
      </div>
      <div class="rail"></div>
    `;
    const rail = shelf.querySelector(".rail");
    items.forEach((it, idx) => {
      rail.appendChild(createPosterCard(it, style === "top10" ? { rank: idx + 1 } : { style }));
    });
    shelf.querySelector(".prev").onclick = () => rail.scrollBy({ left: -780, behavior: "smooth" });
    shelf.querySelector(".next").onclick = () => rail.scrollBy({ left: 780, behavior: "smooth" });
    return shelf;
  }

  function renderHomeShelves() {
    const wrap = $("homeShelves");
    wrap.innerHTML = "";

    const disc = state.discover;
    if (disc && disc.hero && disc.hero.length) {
      state.heroItems = disc.hero;
      renderHero(0);
      resetHeroTimer();

      if (disc.top10 && disc.top10.length) {
        wrap.appendChild(buildShelf("今日 Top 10", disc.top10, "top10"));
      }
      (disc.shelves || []).forEach((sh) => {
        if (sh.items && sh.items.length) {
          wrap.appendChild(buildShelf(sh.title, sh.items, sh.style || "poster"));
        }
      });
      return;
    }

    const items = state.homeItems.length ? state.homeItems : DEMO_ITEMS;
    state.heroItems = items.filter((it) => it.poster).slice(0, 6);
    if (!state.heroItems.length) state.heroItems = items.slice(0, 3);
    renderHero(0);
    resetHeroTimer();

    wrap.appendChild(buildShelf("最新上线", items.slice(0, 24), "poster"));
    const order = ["热门电影", "精选剧集", "人气动漫", "综艺娱乐", "精选推荐"];
    const buckets = new Map(order.map((k) => [k, []]));
    items.forEach((it) => buckets.get(classifyChannel(it)).push(it));
    order.forEach((name) => {
      const list = buckets.get(name);
      if (list && list.length >= 2) wrap.appendChild(buildShelf(name, list.slice(0, 24), "poster"));
    });
  }

  async function openSmartDetail(item, autoPlay = false) {
    if (item.source_id && item.source_id !== "meta" && item.source_id !== "douban" && item.source_id !== "tmdb") {
      if (autoPlay && item.episodes && item.episodes.length) {
        startPlayer(item, 0, 0);
      } else {
        await openDetail(item);
      }
      return;
    }

    // 元数据条目（豆瓣/TMDB）：自动并发聚合本地导入的所有 MacCMS 播放源
    $("detailContent").innerHTML = `
      <div class="detail-grid">
        <img class="detail-poster" id="smartDetailPoster" src="${proxyImg(item.poster)}" alt="${escapeHTML(item.title)}" />
        <div>
          <h2 class="detail-title">${escapeHTML(item.title)}</h2>
          <div class="detail-meta">${escapeHTML([item.rating ? "★ " + item.rating : "", item.year, item.category].filter(Boolean).join(" · "))}</div>
          <div class="detail-blurb">${escapeHTML(item.overview || "正在从你配置的影视源中并发匹配高清线路...")}</div>
          <div id="smartSourceStatus" class="status-hint">正在多源并发搜片...</div>
          <div id="smartSourceTabs" class="source-tabs"></div>
          <div id="smartEpGrid" class="ep-grid"></div>
        </div>
      </div>
    `;
    attachImgFallback($("smartDetailPoster"), item.poster, item.title);
    $("detailModal").classList.remove("hidden");

    const res = await api(`/api/search?q=${encodeURIComponent(item.title)}`);
    const matches = (res.items || []).filter((m) => m.episodes && m.episodes.length > 0);
    if (!matches.length) {
      $("smartSourceStatus").textContent = state.sources.length
        ? `未在当前启用的影视源中搜到「${item.title}」，你可以去「搜索」页尝试简化片名`
        : "尚未导入影视源，请前往「源管理」导入后再播放";
      return;
    }

    // 优先把完全同名排在前面
    matches.sort((a, b) => (b.title === item.title ? 1 : 0) - (a.title === item.title ? 1 : 0));

    if (autoPlay) {
      closeModal("detailModal");
      startPlayer(matches[0], 0, 0);
      return;
    }

    $("smartSourceStatus").textContent = `已自动聚合 ${matches.length} 条可用播放线路（点击切换线路）：`;
    const tabs = $("smartSourceTabs");
    const epGrid = $("smartEpGrid");

    const renderSourceEps = (idx) => {
      tabs.querySelectorAll(".source-tab").forEach((t, i) => t.classList.toggle("active", i === idx));
      const target = matches[idx];
      epGrid.innerHTML = "";
      target.episodes.forEach((ep, epIdx) => {
        const b = document.createElement("button");
        b.className = "ep-btn";
        b.textContent = ep.name;
        b.onclick = () => {
          closeModal("detailModal");
          startPlayer(target, epIdx, 0);
        };
        epGrid.appendChild(b);
      });
    };

    matches.slice(0, 14).forEach((m, i) => {
      const btn = document.createElement("button");
      btn.className = "source-tab" + (i === 0 ? " active" : "");
      btn.textContent = `${m.source_name} (${m.episodes.length}集)`;
      btn.onclick = () => renderSourceEps(i);
      tabs.appendChild(btn);
    });
    renderSourceEps(0);
  }

  async function openDetail(item) {
    let full = item;
    if ((!full.episodes || !full.episodes.length) && item.source_id !== "demo") {
      try {
        const res = await api(`/api/detail?source_id=${encodeURIComponent(item.source_id)}&vod_id=${encodeURIComponent(item.vod_id)}`);
        if (res.item) full = res.item;
      } catch (_) {}
    }

    const favText = isFav(full.key) ? "✓ 已在片单" : "+ 加入片单";
    const eps = full.episodes || [];
    $("detailContent").innerHTML = `
      <div class="detail-grid">
        <img class="detail-poster" src="${proxyImg(full.poster)}" alt="${escapeHTML(full.title)}" />
        <div>
          <h2 class="detail-title">${escapeHTML(full.title)}</h2>
          <div class="detail-meta">${escapeHTML([full.year, full.area, full.type_name, full.remarks, full.source_name].filter(Boolean).join(" · "))}</div>
          <div class="detail-blurb">${escapeHTML(full.blurb || "暂无简介")}</div>
          <div class="hero-actions" style="margin-bottom:18px">
            <button class="btn-primary btn-sm" id="detailPlayBtn">▶ 立即播放</button>
            <button class="btn-glass btn-sm" id="detailFavBtn">${favText}</button>
          </div>
          <div style="font-size:13px;color:var(--text-dim)">选集（共 ${eps.length} 集）</div>
          <div class="ep-grid" id="detailEpGrid"></div>
        </div>
      </div>
    `;

    $("detailPlayBtn").onclick = () => {
      closeModal("detailModal");
      startPlayer(full, 0, 0);
    };
    $("detailFavBtn").onclick = async () => {
      const added = await toggleFav(full);
      $("detailFavBtn").textContent = added ? "✓ 已在片单" : "+ 加入片单";
    };

    const epGrid = $("detailEpGrid");
    eps.forEach((ep, idx) => {
      const b = document.createElement("button");
      b.className = "ep-btn";
      b.textContent = ep.name;
      b.onclick = () => {
        closeModal("detailModal");
        startPlayer(full, idx, 0);
      };
      epGrid.appendChild(b);
    });

    $("detailModal").classList.remove("hidden");
  }

  async function openAndPlay(item, idx) {
    if (item.episodes && item.episodes.length) {
      startPlayer(item, idx, 0);
      return;
    }
    await openDetail(item);
  }

  function startPlayer(item, epIdx = 0, seekTo = 0) {
    const eps = item.episodes || [];
    if (!eps.length) {
      toast("该影片暂无可播放线路");
      return;
    }
    state.currentVideo = item;
    state.currentEpIdx = Math.min(epIdx, eps.length - 1);
    const ep = eps[state.currentEpIdx];

    $("playerTitle").textContent = item.title;
    $("playerEpName").textContent = ep.name;
    $("playerOverlay").classList.remove("hidden");

    const epList = $("playerEpList");
    epList.innerHTML = "";
    eps.forEach((e, i) => {
      const b = document.createElement("button");
      b.className = "ep-btn" + (i === state.currentEpIdx ? " active" : "");
      b.textContent = e.name;
      b.onclick = () => startPlayer(item, i, 0);
      epList.appendChild(b);
    });

    const video = $("videoEl");
    if (state.hls) {
      state.hls.destroy();
      state.hls = null;
    }

    const src = ep.url;
    if (video.canPlayType("application/vnd.apple.mpegurl")) {
      video.src = src;
    } else if (window.Hls && window.Hls.isSupported() && src.includes(".m3u8")) {
      state.hls = new window.Hls();
      state.hls.loadSource(src);
      state.hls.attachMedia(video);
    } else {
      video.src = src;
    }

    if (seekTo > 3) {
      video.addEventListener("loadedmetadata", () => {
        video.currentTime = seekTo;
      }, { once: true });
    }
    video.play().catch(() => {});

    clearInterval(state.saveTimer);
    state.saveTimer = setInterval(() => saveProgress(), 5000);
    bumpPlayerActivity();
  }

  function bumpPlayerActivity() {
    const overlay = $("playerOverlay");
    if (overlay.classList.contains("hidden")) return;
    overlay.classList.remove("idle");
    clearTimeout(state.idleTimer);
    state.idleTimer = setTimeout(() => {
      if ($("playerDrawer").classList.contains("hidden") && !$("videoEl").paused) {
        overlay.classList.add("idle");
      }
    }, 2500);
  }

  async function saveProgress() {
    const item = state.currentVideo;
    const video = $("videoEl");
    if (!item || !video || !video.duration) return;
    const ep = (item.episodes || [])[state.currentEpIdx];
    if (!ep) return;
    try {
      await api("/api/history", {
        method: "POST",
        body: JSON.stringify({
          key: item.key,
          source_id: item.source_id,
          source_name: item.source_name || "",
          vod_id: item.vod_id,
          title: item.title,
          poster: item.poster,
          episode_name: ep.name,
          episode_url: ep.url,
          episode_idx: state.currentEpIdx,
          position: video.currentTime,
          duration: video.duration
        })
      });
    } catch (_) {}
  }

  async function closePlayer() {
    await saveProgress();
    clearInterval(state.saveTimer);
    clearTimeout(state.idleTimer);
    $("playerOverlay").classList.remove("idle");
    const video = $("videoEl");
    video.pause();
    video.removeAttribute("src");
    video.load();
    if (state.hls) {
      state.hls.destroy();
      state.hls = null;
    }
    $("playerOverlay").classList.add("hidden");
    $("playerDrawer").classList.add("hidden");
    await loadUserData();
    renderContinueWatching();
  }

  function closeModal(id) {
    $(id).classList.add("hidden");
  }

  async function doSearch() {
    const q = $("searchInput").value.trim();
    if (!q) return;
    $("searchStatus").textContent = `正在多源并发搜索「${q}」...`;
    $("searchGrid").innerHTML = "";
    const res = await api(`/api/search?q=${encodeURIComponent(q)}`);
    const items = res.items || [];
    $("searchStatus").textContent = items.length
      ? `共找到 ${items.length} 条结果`
      : (state.sources.length ? "未找到相关影片，换个关键词试试" : "尚未添加影视源，请先到「源管理」中添加 MacCMS 源");
    items.forEach((it) => $("searchGrid").appendChild(createPosterCard(it)));
  }

  function renderFavorites() {
    const grid = $("favoritesGrid");
    const empty = $("favoritesEmpty");
    grid.innerHTML = "";
    if (!state.favorites.length) {
      empty.classList.remove("hidden");
      return;
    }
    empty.classList.add("hidden");
    state.favorites.forEach((f) => grid.appendChild(createPosterCard(f)));
  }

  function renderSources() {
    const list = $("sourceList");
    list.innerHTML = "";
    if (!state.sources.length) {
      list.innerHTML = `<div class="empty-state"><p>暂无自定义影视源</p><span>在上方填入 MacCMS V10 JSON API 地址即可开始聚合搜索</span></div>`;
      return;
    }
    state.sources.forEach((s, idx) => {
      const row = document.createElement("div");
      row.className = "source-item";
      row.innerHTML = `
        <div class="source-info">
          <div class="source-name">${escapeHTML(s.name)}</div>
          <div class="source-api">${escapeHTML(s.api)}</div>
        </div>
        <div class="source-actions">
          <button class="btn-glass btn-sm toggle-btn">${s.enabled ? "已启用" : "已禁用"}</button>
          <button class="btn-glass btn-sm del-btn">删除</button>
        </div>
      `;
      row.querySelector(".toggle-btn").onclick = async () => {
        state.sources[idx].enabled = !state.sources[idx].enabled;
        await saveSources();
      };
      row.querySelector(".del-btn").onclick = async () => {
        state.sources.splice(idx, 1);
        await saveSources();
      };
      list.appendChild(row);
    });
  }

  async function saveSources() {
    await api("/api/sources", {
      method: "POST",
      body: JSON.stringify({ sources: state.sources })
    });
    renderSources();
    toast("源配置已保存");
    loadHome();
  }

  async function loadUserData() {
    const [srcRes, favRes, hisRes, cfgRes] = await Promise.all([
      api("/api/sources"),
      api("/api/favorites"),
      api("/api/history"),
      api("/api/settings")
    ]);
    state.sources = srcRes.sources || [];
    state.favorites = favRes.favorites || [];
    state.history = hisRes.history || [];
    state.tmdbKey = cfgRes.tmdb_key || "";
    if ($("tmdbKeyInput")) $("tmdbKeyInput").value = state.tmdbKey;
  }

  async function loadHome() {
    const disc = await api("/api/discover").catch(() => null);
    state.discover = disc && disc.hero && disc.hero.length ? disc : null;
    if (!state.discover) {
      const res = await api("/api/home");
      state.homeItems = res.items || [];
    }
    renderContinueWatching();
    renderHomeShelves();
  }

  function escapeHTML(str = "") {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function bindEvents() {
    document.querySelectorAll(".pill-btn").forEach((b) => {
      b.onclick = () => switchView(b.dataset.view);
    });
    $("brandBtn").onclick = () => switchView("home");
    $("quickSearchBtn").onclick = () => switchView("search");
    $("sponsorBtn").onclick = () => $("sponsorModal").classList.remove("hidden");
    $("sponsorCloseBtn").onclick = () => closeModal("sponsorModal");
    $("sponsorBackdrop").onclick = () => closeModal("sponsorModal");
    $("searchSubmitBtn").onclick = doSearch;
    $("searchInput").addEventListener("keydown", (e) => {
      if (e.key === "Enter") doSearch();
    });

    $("detailCloseBtn").onclick = () => closeModal("detailModal");
    $("detailBackdrop").onclick = () => closeModal("detailModal");
    $("importJsonBtn").onclick = () => $("importModal").classList.remove("hidden");
    $("importCloseBtn").onclick = () => closeModal("importModal");
    $("importBackdrop").onclick = () => closeModal("importModal");

    $("tmdbForm").onsubmit = async (e) => {
      e.preventDefault();
      state.tmdbKey = $("tmdbKeyInput").value.trim();
      await api("/api/settings", {
        method: "POST",
        body: JSON.stringify({ tmdb_key: state.tmdbKey })
      });
      toast(state.tmdbKey ? "TMDB Key 已保存，正在刷新 4K 剧照首页..." : "已切回豆瓣高清热门榜");
      loadHome();
    };

    $("addSourceForm").onsubmit = async (e) => {
      e.preventDefault();
      const name = $("srcName").value.trim();
      const apiUrl = $("srcApi").value.trim();
      if (!name || !apiUrl) return;
      state.sources.push({ id: "src_" + Date.now(), name, api: apiUrl, enabled: true });
      $("srcName").value = "";
      $("srcApi").value = "";
      await saveSources();
    };

    const dropZone = $("importDropZone");
    dropZone.onclick = () => $("importFileInput").click();
    dropZone.addEventListener("dragover", (e) => {
      e.preventDefault();
      dropZone.style.borderColor = "#fff";
    });
    dropZone.addEventListener("dragleave", () => {
      dropZone.style.borderColor = "rgba(255,255,255,0.25)";
    });
    dropZone.addEventListener("drop", async (e) => {
      e.preventDefault();
      dropZone.style.borderColor = "rgba(255,255,255,0.25)";
      const file = e.dataTransfer?.files?.[0];
      if (!file) return;
      $("importTextarea").value = await file.text();
      toast(`已读取 ${file.name}，点击「确认导入」`);
    });
    $("importFileInput").onchange = async (e) => {
      const file = e.target.files?.[0];
      if (!file) return;
      const text = await file.text();
      $("importTextarea").value = text;
      e.target.value = "";
      toast(`已读取 ${file.name}，点击「确认导入」`);
    };

    $("importFetchBtn").onclick = async () => {
      const val = $("importUrlInput").value.trim();
      if (!val) return;
      try {
        const isURL = /^https?:\/\//i.test(val);
        const endpoint = isURL
          ? `/api/fetch-text?url=${encodeURIComponent(val)}`
          : `/api/read-local?path=${encodeURIComponent(val)}`;
        const res = await api(endpoint);
        if (res.error) throw new Error(res.error);
        $("importTextarea").value = res.text || "";
        toast("拉取成功，点击「确认导入」");
      } catch (err) {
        toast("拉取失败：" + err.message);
      }
    };

    function extractSourcesFromJSON(raw) {
      const parsed = JSON.parse(raw);
      const list = [];

      const pushItem = (it, i) => {
        if (!it || typeof it !== "object") return;
        const name = it.name || it.title || `源 ${i + 1}`;
        const apiUrl = it.api || it.url;
        if (!apiUrl || typeof apiUrl !== "string") return;
        list.push({
          id: it.id || it.key || `imp_${Date.now()}_${i}`,
          name: String(name).trim(),
          api: String(apiUrl).trim(),
          enabled: it.enabled !== false
        });
      };

      if (Array.isArray(parsed)) {
        parsed.forEach(pushItem);
      } else if (parsed && typeof parsed === "object") {
        // 1. LibreTV 导出格式: data["libretv-settings"] -> JSON string -> state.customAPIs
        const ltRaw = parsed.data && parsed.data["libretv-settings"];
        if (ltRaw) {
          const lt = typeof ltRaw === "string" ? JSON.parse(ltRaw) : ltRaw;
          const apis = lt?.state?.customAPIs || lt?.customAPIs || [];
          if (Array.isArray(apis)) apis.forEach(pushItem);
        }
        // 2. 直接包含 customAPIs / sources / sites
        const direct = parsed.customAPIs || parsed.state?.customAPIs || parsed.sources || parsed.sites;
        if (Array.isArray(direct)) direct.forEach(pushItem);
        // 3. MoonTV config.json 格式: { api_site: { key: { name, api } } }
        if (parsed.api_site && typeof parsed.api_site === "object") {
          Object.entries(parsed.api_site).forEach(([k, v], i) => {
            if (v && typeof v === "object") pushItem({ id: k, ...v }, i);
          });
        }
      }
      return list;
    }

    $("importConfirmBtn").onclick = async () => {
      try {
        const imported = extractSourcesFromJSON($("importTextarea").value.trim());
        if (!imported.length) throw new Error("未识别到有效的影视源（支持标准数组 / LibreTV / MoonTV 格式）");
        const existingApis = new Set(state.sources.map((s) => s.api));
        let added = 0;
        imported.forEach((it) => {
          if (!existingApis.has(it.api)) {
            existingApis.add(it.api);
            state.sources.push(it);
            added++;
          }
        });
        closeModal("importModal");
        $("importTextarea").value = "";
        await saveSources();
        toast(`成功导入 ${added} 个影视源`);
      } catch (err) {
        toast("导入失败：" + err.message);
      }
    };

    $("playerBackBtn").onclick = closePlayer;
    $("playerEpisodesToggle").onclick = () => {
      $("playerDrawer").classList.toggle("hidden");
      bumpPlayerActivity();
    };
    $("playerOverlay").addEventListener("mousemove", bumpPlayerActivity);
    $("playerOverlay").addEventListener("mousedown", bumpPlayerActivity);
    $("videoEl").addEventListener("pause", () => $("playerOverlay").classList.remove("idle"));
    $("videoEl").addEventListener("play", bumpPlayerActivity);

    document.addEventListener("keydown", (e) => {
      if (!$("playerOverlay").classList.contains("hidden")) {
        const video = $("videoEl");
        if (e.key === "Escape") closePlayer();
        else if (e.key === " ") {
          e.preventDefault();
          video.paused ? video.play() : video.pause();
        } else if (e.key === "ArrowRight") video.currentTime += 10;
        else if (e.key === "ArrowLeft") video.currentTime = Math.max(0, video.currentTime - 10);
        else if (e.key.toLowerCase() === "f") {
          document.fullscreenElement ? document.exitFullscreen() : $("playerOverlay").requestFullscreen?.();
        }
        return;
      }
      if (e.key === "/" && document.activeElement.tagName !== "INPUT" && document.activeElement.tagName !== "TEXTAREA") {
        e.preventDefault();
        switchView("search");
      } else if (e.key === "Escape") {
        closeModal("detailModal");
        closeModal("importModal");
        closeModal("sponsorModal");
      }
    });
  }

  async function init() {
    bindEvents();
    await loadUserData();
    await loadHome();
  }

  init();
})();
