// 顶栏
window.i18nReady.then(function () {
  const tb = document.getElementById("topbar");
  if (!tb) return;

  const path = location.pathname;
  var titleKey = "pageTitle.home";
  if (path === "/characters") titleKey = "pageTitle.characters";
  else if (path === "/character") titleKey = "pageTitle.character";
  else if (path === "/persons") titleKey = "pageTitle.persons";
  else if (path === "/person") titleKey = "pageTitle.person";
  else if (path === "/tags") titleKey = "pageTitle.tags";
  else if (path === "/tag") titleKey = "pageTitle.tag";
  else if (path === "/manage") titleKey = "pageTitle.manage";
  else if (path === "/rating") titleKey = "pageTitle.rating";
  else if (path === "/search") titleKey = "pageTitle.search";
  else if (path === "/settings") titleKey = "pageTitle.settings";
  else if (path === "/stats") titleKey = "pageTitle.stats";
  else if (path === "/subject") titleKey = "pageTitle.subject";
  document.title = window.wb.t(titleKey);
  // 窄屏顶栏显示当前所处位置
  function sectionName(p) {
    if (p === "/" || p === "/subject") return window.wb.t("nav.anime");
    if (p === "/characters" || p === "/character")
      return window.wb.t("nav.characters");
    if (p === "/persons" || p === "/person") return window.wb.t("nav.persons");
    if (p === "/tags" || p === "/tag") return window.wb.t("nav.tags");
    if (p === "/stats") return window.wb.t("nav.stats");
    if (p === "/rating") return window.wb.t("nav.rating");
    if (p === "/search") return window.wb.t("nav.search");
    if (p === "/settings") return window.wb.t("nav.settings");
    if (p === "/manage") return window.wb.t("nav.manage");
    return "";
  }
  function isActive(href) {
    var p = path;
    if (p === "/subject") p = "/";
    else if (p === "/character") p = "/characters";
    else if (p === "/person") p = "/persons";
    else if (p === "/tag") p = "/tags";
    if (href === "/" && p === "/") return true;
    return href !== "/" && p.startsWith(href);
  }
  function navCls(href) {
    return "wb-btn wb-btn-ghost" + (isActive(href) ? " is-active" : "");
  }
  function menuLink(href, label, feature) {
    var attrs = "";
    if (feature) attrs = ' data-feature="' + feature + '"';
    if (href === "/manage") attrs = ' data-feature-all="fetch,task"';
    return (
      '<a href="' +
      href +
      '"' +
      attrs +
      ' class="' +
      navStyle(href) +
      '">' +
      label +
      "</a>"
    );
  }
  function mobileMenuContent() {
    return (
      '<div class="topbar-mobile-menu flex flex-col gap-2">' +
      '<div class="flex flex-wrap gap-1">' +
      menuLink("/", window.wb.t("nav.anime")) +
      menuLink("/characters", window.wb.t("nav.characters")) +
      menuLink("/persons", window.wb.t("nav.persons")) +
      menuLink("/tags", window.wb.t("nav.tags"), "tags") +
      menuLink("/stats", window.wb.t("nav.stats"), "stats") +
      "</div>" +
      window.wb.cardDivider() +
      '<div class="flex flex-wrap gap-1">' +
      menuLink("/rating", window.wb.t("nav.rating"), "elo") +
      menuLink("/settings", window.wb.t("nav.settings")) +
      menuLink("/manage", window.wb.t("nav.manage")) +
      "</div>" +
      "</div>"
    );
  }

  tb.style.cssText = "position:sticky;top:0;z-index:50";
  var navStyle = navCls;
  tb.innerHTML = `
    <div class="bg-surface-raised border-b border-bord">
      <div class="wb-topbar-inner relative">
        <div class="wb-topbar-group">
          <h1 class="text-lg font-bold shrink-0"><a href="/" class="no-underline">Seshat</a></h1>
        </div>
        <div class="hidden md:block">
          <nav class="wb-topbar-group">
            <a href="/" class="${navStyle("/")}">${window.wb.t("nav.anime")}</a>
            <a href="/characters" class="${navStyle("/characters")}">${window.wb.t("nav.characters")}</a>
            <a href="/persons" class="${navStyle("/persons")}">${window.wb.t("nav.persons")}</a>
            <a href="/tags" data-feature="tags" class="${navStyle("/tags")}">${window.wb.t("nav.tags")}</a>
            <a href="/stats" data-feature="stats" class="${navStyle("/stats")}">${window.wb.t("nav.stats")}</a>
          </nav>
        </div>
        <span class="md:hidden min-w-0">
          <button id="nav-menu-btn" type="button" class="wb-btn wb-btn-ghost min-w-0" style="flex-shrink:1" aria-label="${window.wb.t("nav.openMenu")}">
            <span id="nav-menu-label" class="text-sm truncate">${sectionName(path) || window.wb.t("nav.menu")}</span>
            <img id="nav-menu-chevron" src="/assets/svg/chevron-down.svg" alt="" draggable="false" class="w-3.5 h-3.5 shrink-0 transition-transform icon-svg-muted">
          </button>
        </span>
        <div class="wb-topbar-spacer"></div>
        <div class="hidden md:block">
          <nav class="wb-topbar-group">
            <a href="/rating" data-feature="elo" class="${navStyle("/rating")}">${window.wb.t("nav.rating")}</a>
            <a href="/search" class="${navStyle("/search")}">${window.wb.t("nav.search")}</a>
            <a href="/settings" class="${navStyle("/settings")}">${window.wb.t("nav.settings")}</a>
            <a id="btn-fetch" href="/manage" data-feature-all="fetch,task" class="${navStyle("/manage")}">${window.wb.t("nav.manage")}</a>
          </nav>
        </div>
        <span class="md:hidden shrink-0">
          <a href="/search" class="wb-btn wb-btn-ghost" aria-label="${window.wb.t("nav.search")}" title="${window.wb.t("nav.search")}">${window.wb.t("nav.search")}</a>
        </span>
        <div class="wb-topbar-group">
          <button type="button" class="wb-btn wb-btn-ghost wb-btn-square" aria-label="${window.wb.t("nav.refresh")}" title="${window.wb.t("nav.refresh")}" onclick="location.reload()">
            <img alt="" id="user-avatar" src="" class="w-8 h-8 rounded-control object-cover bg-surface shrink-0" style="display:none">
            <div id="user-placeholder" class="w-8 h-8 rounded-control shrink-0" style="background:linear-gradient(135deg,#ff6b6b,#feca57,#48dbfb,#ff9ff3,#54a0ff);background-size:300% 300%;animation:rainbow 3s ease infinite"></div>
            <span class="wb-overlay" aria-hidden="true">
              <img src="/assets/svg/refresh.svg" alt="" draggable="false">
            </span>
          </button>
          <button type="button" id="header-collapse-btn" class="header-collapse-btn wb-btn wb-btn-ghost" aria-label="${window.wb.t("nav.collapseHeader")}" title="${window.wb.t("nav.collapseHeader")}">
            <img src="/assets/svg/chevron-down.svg" alt="" draggable="false" class="w-4 h-4 icon-svg-muted" style="transform:rotate(180deg)">
          </button>
        </div>
      </div>
    </div>
    <style>
      @keyframes rainbow { 0%{background-position:0% 50%} 50%{background-position:100% 50%} 100%{background-position:0% 50%} }
    </style>`;

  capabilitiesReady().then(function () {
    applyFeatureVisibility(tb);
  });

  var topbarShell = tb.closest(".sticky");
  window.initTopbarBehavior({
    root: tb,
    shell: topbarShell || tb,
    collapseButton: "#header-collapse-btn",
    expandLabel: window.wb.t("nav.expandHeader")
  });

  var mobileMenuBtn = document.getElementById("nav-menu-btn");
  if (mobileMenuBtn) {
    window.bindFloatingCard(mobileMenuBtn, {
      content: mobileMenuContent,
      placement: "bottom",
      align: "start",
      width: 300,
      ariaLabel: window.wb.t("nav.menu")
    });
    mobileMenuBtn.addEventListener("click", function () {
      var controls = mobileMenuBtn.getAttribute("aria-controls");
      var card = controls ? document.getElementById(controls) : null;
      if (card) card.style.setProperty("--wb-card-padding", "8px");
      applyFeatureVisibility(document);
    });
  }

  // 页面刷新后重新连接进行中的任务
  apiFor("task", "/v0/tasks").then(function (d) {
    if (d && d.data && d.data.length) {
      for (var i = 0; i < d.data.length; i++) {
        startProgress(d.data[i].id, d.data[i].label);
      }
    }
  });

  // 加载用户头像
  if (window.USERNAME) {
    api("/v0/users/" + window.USERNAME).then(function (u) {
      if (u && u.id) {
        var av = document.getElementById("user-avatar");
        av.onerror = function () {
          av.style.display = "none";
          document.getElementById("user-placeholder").style.display = "";
        };
        av.src = API + "/v0/users/" + window.USERNAME + "/avatar?type=large";
        av.style.display = "";
        document.getElementById("user-placeholder").style.display = "none";
      }
    });
  }

  // 全局事件总线（SSE）
  initEventBus();
});
