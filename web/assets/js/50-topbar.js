// 加载条和顶栏
(function () {
    var bar = document.createElement("div");
    bar.id = "load-bar";
    document.body.appendChild(bar);
})();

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
    document.title = window.t(titleKey);
    // 窄屏顶栏显示当前所处位置
    function sectionName(p) {
        if (p === "/" || p === "/subject") return window.t("nav.anime");
        if (p === "/characters" || p === "/character")
            return window.t("nav.characters");
        if (p === "/persons" || p === "/person") return window.t("nav.persons");
        if (p === "/tags" || p === "/tag") return window.t("nav.tags");
        if (p === "/stats") return window.t("nav.stats");
        if (p === "/rating") return window.t("nav.rating");
        if (p === "/search") return window.t("nav.search");
        if (p === "/settings") return window.t("nav.settings");
        if (p === "/manage") return window.t("nav.manage");
        return "";
    }
    function navCls(href) {
        var p = path;
        if (p === "/subject") p = "/";
        else if (p === "/character") p = "/characters";
        else if (p === "/person") p = "/persons";
        else if (p === "/tag") p = "/tags";
        if (href === "/" && p === "/") return "bg-active text-text";
        if (href !== "/" && p.startsWith(href)) return "bg-active text-text";
        return "hover:bg-active hover:text-text";
    }

    tb.style.cssText = "position:sticky;top:0;z-index:50";
    var navStyle = navCls;
    tb.innerHTML = `
    <div class="bg-surface-raised border-b border-bord">
      <div class="max-w-[1200px] mx-auto px-4 md:px-6 flex items-center gap-2 md:gap-3 h-12 relative overflow-x-auto">
        <h1 class="text-lg font-bold shrink-0"><a href="/" class="no-underline">Seshat</a></h1>
        <button id="nav-menu-btn" type="button" class="md:hidden flex items-center gap-1 min-w-0 px-2 py-2 rounded-control border-0 bg-transparent text-text cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-pink" aria-expanded="false" aria-controls="nav-menu" aria-label="${window.t("nav.openMenu")}">
          <span id="nav-menu-label" class="text-sm truncate">${sectionName(path) || window.t("nav.menu")}</span>
          <svg id="nav-menu-chevron" viewBox="0 0 24 24" class="w-3.5 h-3.5 shrink-0 transition-transform" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="m6 9 6 6 6-6"></path>
          </svg>
        </button>
        <nav class="hidden md:flex gap-1 ml-2 items-center">
          <a href="/" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/")}">${window.t("nav.anime")}</a>
          <a href="/characters" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/characters")}">${window.t("nav.characters")}</a>
          <a href="/persons" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/persons")}">${window.t("nav.persons")}</a>
          <a href="/tags" data-feature="tags" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/tags")}">${window.t("nav.tags")}</a>
          <a href="/stats" data-feature="stats" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/stats")}">${window.t("nav.stats")}</a>
        </nav>
        <div class="flex-1"></div>
        <nav class="hidden md:flex gap-1 items-center">
          <a href="/rating" data-feature="elo" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/rating")}">${window.t("nav.rating")}</a>
          <a href="/search" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/search")}">${window.t("nav.search")}</a>
          <a href="/settings" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/settings")}">${window.t("nav.settings")}</a>
          <a id="btn-fetch" href="/manage" data-feature-all="fetch,task" class="no-underline px-3 py-1.5 rounded-control text-sm ${navStyle("/manage")}">${window.t("nav.manage")}</a>
        </nav>
        <a href="/search" class="md:hidden shrink-0 px-3 py-2 rounded-control text-sm text-text hover:bg-active no-underline" aria-label="${window.t("nav.search")}" title="${window.t("nav.search")}">${window.t("nav.search")}</a>
        <button type="button" class="relative group w-9 h-9 md:w-8 md:h-8 shrink-0 flex items-center justify-center cursor-pointer rounded-control border-0 bg-transparent p-0 focus-visible:outline focus-visible:outline-2 focus-visible:outline-pink" aria-label="${window.t("nav.refresh")}" onclick="location.reload()">
          <img alt="" id="user-avatar" src="" class="w-8 h-8 rounded-control object-cover bg-surface shrink-0" style="display:none">
          <div id="user-placeholder" class="w-8 h-8 rounded-control shrink-0" style="background:linear-gradient(135deg,#ff6b6b,#feca57,#48dbfb,#ff9ff3,#54a0ff);background-size:300% 300%;animation:rainbow 3s ease infinite"></div>
          <span class="pointer-events-none absolute inset-0 rounded-control bg-black/45 opacity-0 group-hover:opacity-100 group-focus:opacity-100 transition-opacity flex items-center justify-center">
            <svg viewBox="0 0 24 24" class="w-4 h-4 text-white" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M21 12a9 9 0 1 1-2.64-6.36"></path>
              <path d="M21 3v6h-6"></path>
            </svg>
          </span>
        </button>
        <button type="button" id="header-collapse-btn" class="header-collapse-btn w-9 h-9 shrink-0 cursor-pointer rounded-control border-0 bg-transparent p-0 text-sub hover:text-text hover:bg-active focus-visible:outline focus-visible:outline-2 focus-visible:outline-pink" aria-label="${window.t("nav.collapseHeader")}" title="${window.t("nav.collapseHeader")}">
          <svg viewBox="0 0 24 24" class="w-4 h-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="m18 15-6-6-6 6"></path>
          </svg>
        </button>
      </div>
    </div>
    <div id="nav-menu" class="hidden md:hidden absolute top-full left-0 right-0 z-50">
      <div class="max-w-[1200px] mx-auto px-3 pt-1">
        <div class="bg-surface-raised border border-bord rounded-card shadow-overlay p-2 flex flex-col gap-1">
          <div class="flex flex-wrap gap-1">
            <a href="/" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/")}">${window.t("nav.anime")}</a>
            <a href="/characters" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/characters")}">${window.t("nav.characters")}</a>
            <a href="/persons" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/persons")}">${window.t("nav.persons")}</a>
            <a href="/tags" data-feature="tags" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/tags")}">${window.t("nav.tags")}</a>
            <a href="/stats" data-feature="stats" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/stats")}">${window.t("nav.stats")}</a>
          </div>
          <div class="flex flex-wrap gap-1 pt-1 border-t border-bord-light">
            <a href="/rating" data-feature="elo" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/rating")}">${window.t("nav.rating")}</a>
            <a href="/settings" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/settings")}">${window.t("nav.settings")}</a>
            <a href="/manage" data-feature-all="fetch,task" class="no-underline px-3 py-2.5 rounded-control text-sm ${navStyle("/manage")}">${window.t("nav.manage")}</a>
          </div>
        </div>
      </div>
    </div>
    <style>
      @keyframes rainbow { 0%{background-position:0% 50%} 50%{background-position:100% 50%} 100%{background-position:0% 50%} }
    </style>`;

    capabilitiesReady().then(function () {
        applyFeatureVisibility(tb);
    });

    // 高度不足时手动收起整块顶栏
    var shell = tb.closest(".sticky") || tb.parentElement;
    var collapseBtn = document.getElementById("header-collapse-btn");
    if (shell && collapseBtn) {
        shell.classList.add("header-shell");
        var restore = document.createElement("button");
        restore.type = "button";
        restore.id = "header-restore";
        restore.setAttribute("aria-label", window.t("nav.expandHeader"));
        restore.setAttribute("title", window.t("nav.expandHeader"));
        restore.innerHTML = "<span></span>";
        shell.insertBefore(restore, shell.firstChild);

        var collapsed = false;
        var animating = false;
        var animTimer = 0;

        function finishAnim() {
            animating = false;
            shell.style.height = "";
            shell.classList.remove("header-animating");
        }

        function setCollapsed(v) {
            if (collapsed === v || animating) return;
            collapsed = v;
            if (prefersReducedMotion()) {
                document.body.classList.toggle("header-collapsed", v);
                return;
            }
            animating = true;
            clearTimeout(animTimer);
            if (v) {
                var h = shell.offsetHeight;
                shell.style.height = h + "px";
                shell.offsetHeight;
                shell.classList.add("header-animating");
                shell.style.height = "14px";
                animTimer = setTimeout(function () {
                    document.body.classList.add("header-collapsed");
                    finishAnim();
                }, 260);
                return;
            }
            document.body.classList.remove("header-collapsed");
            shell.classList.add("header-animating");
            shell.style.height = "14px";
            shell.offsetHeight;
            shell.style.height = shell.scrollHeight + "px";
            animTimer = setTimeout(finishAnim, 260);
        }

        collapseBtn.addEventListener("click", function () {
            setMenuOpen(false);
            setCollapsed(true);
        });
        restore.addEventListener("click", function () {
            setCollapsed(false);
        });
        document.addEventListener("keydown", function (e) {
            if (e.key === "Escape" && collapsed) setCollapsed(false);
        });
        window.addEventListener("resize", function () {
            if (collapsed && window.innerHeight >= 600) setCollapsed(false);
        });
    }

    // 窄屏导航菜单
    var menuBtn = document.getElementById("nav-menu-btn");
    var menu = document.getElementById("nav-menu");
    var menuChevron = document.getElementById("nav-menu-chevron");
    var menuOpen = false;
    var menuTimer = 0;
    function setMenuOpen(open) {
        if (!menu || !menuBtn) return;
        menuOpen = open;
        clearTimeout(menuTimer);
        menuBtn.setAttribute("aria-expanded", open ? "true" : "false");
        if (menuChevron) {
            menuChevron.style.transform = open ? "rotate(180deg)" : "";
        }
        if (open) {
            menu.classList.remove("hidden", "nav-menu-closing");
            // 重启动画，连续开关也能重新播放
            void menu.offsetWidth;
            menu.classList.add("nav-menu-open");
            window.dispatchEvent(
                new CustomEvent("seshat-menu", { detail: "topbar" })
            );
            return;
        }
        if (menu.classList.contains("hidden")) return;
        menu.classList.remove("nav-menu-open");
        menu.classList.add("nav-menu-closing");
        menuTimer = setTimeout(function () {
            menu.classList.add("hidden");
            menu.classList.remove("nav-menu-closing");
        }, 120);
    }
    if (menuBtn && menu) {
        menuBtn.addEventListener("click", function (e) {
            e.stopPropagation();
            setMenuOpen(!menuOpen);
        });
        document.addEventListener("click", function (e) {
            if (!menuOpen) return;
            if (tb.contains(e.target)) return;
            setMenuOpen(false);
        });
        document.addEventListener("keydown", function (e) {
            if (e.key === "Escape") setMenuOpen(false);
        });
        window.addEventListener("resize", function () {
            if (window.innerWidth >= 800) setMenuOpen(false);
        });
        window.addEventListener("seshat-menu", function (e) {
            if (e.detail !== "topbar") setMenuOpen(false);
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
                    document.getElementById("user-placeholder").style.display =
                        "";
                };
                av.src =
                    API + "/v0/users/" + window.USERNAME + "/avatar?type=large";
                av.style.display = "";
                document.getElementById("user-placeholder").style.display =
                    "none";
            }
        });
    }

    // 全局事件总线（SSE）
    initEventBus();
});
