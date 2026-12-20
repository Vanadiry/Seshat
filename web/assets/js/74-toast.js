// 通知组件（统一右下角）
var _toastStack = [];
var _currentToast = null;
var _toastRegion = null;
var _toastStackEl = null;
var _toastScrollRaf = 0;

function _ensureToastRegion() {
    if (_toastRegion && document.body.contains(_toastRegion))
        return _toastRegion;
    var region = document.createElement("div");
    region.id = "toast-region";
    region.className = "toast-region";
    var stack = document.createElement("div");
    stack.id = "toast-stack";
    stack.className = "toast-stack";
    region.appendChild(stack);
    region.addEventListener("scroll", _scheduleToastScrollable);
    document.body.appendChild(region);
    _toastRegion = region;
    _toastStackEl = stack;
    window.addEventListener("resize", _refreshToastScrollable);
    return region;
}

function _refreshToastScrollable() {
    var region = _toastRegion;
    if (!region || !document.body.contains(region)) return;
    region.classList.toggle(
        "is-scrollable",
        region.scrollHeight > region.clientHeight + 1
    );
}

function _scheduleToastScrollable() {
    if (_toastScrollRaf) return;
    _toastScrollRaf = requestAnimationFrame(function () {
        _toastScrollRaf = 0;
        _refreshToastScrollable();
    });
}

function _refreshToastLayout(toastEl) {
    requestAnimationFrame(function () {
        var region = _toastRegion;
        var stack = _toastStackEl;
        if (!region || !stack) return;
        if (toastEl && region.scrollHeight > region.clientHeight + 1) {
            var top = stack.offsetTop + toastEl.offsetTop;
            var bottom = top + toastEl.offsetHeight;
            var pad = parseFloat(getComputedStyle(stack).paddingBottom) || 0;
            var viewTop = region.scrollTop;
            var viewBottom = viewTop + region.clientHeight;
            if (bottom + pad > viewBottom) {
                region.scrollTop = bottom + pad - region.clientHeight;
            } else if (top < viewTop) {
                region.scrollTop = top;
            }
        }
        _refreshToastScrollable();
    });
}

function _lockToastRegionSize(region) {
    if (!region._toastSizeLocks) region._toastSizeLocks = 0;
    if (region._toastSizeLocks === 0) {
        // 内容未溢出时，动画期间锁定容器高度，避免容器先收缩把顶部 toast 裁掉
        region.style.height = region.getBoundingClientRect().height + "px";
        region.style.justifyContent = "flex-end";
    }
    region._toastSizeLocks++;
    setTimeout(function () {
        region._toastSizeLocks--;
        if (region._toastSizeLocks <= 0) {
            region._toastSizeLocks = 0;
            region.style.height = "";
            region.style.justifyContent = "";
            _refreshToastLayout();
        }
    }, 350);
}

function _toastAnimateOut(el) {
    var stack = _toastStackEl;
    if (!stack) return;
    var region = _toastRegion;
    if (region && region.scrollHeight <= region.clientHeight + 1) {
        _lockToastRegionSize(region);
    }
    var moving = [];
    _toastStack.forEach(function (t) {
        if (t.el === el || t.closed()) return;
        if (t.el.parentNode !== stack) return;
        var top = t.el.getBoundingClientRect().top;
        if (t.el._toastMoveAnim) {
            t.el._toastMoveAnim.cancel();
            t.el._toastMoveAnim = null;
        }
        moving.push({ el: t.el, top: top });
    });
    var rect = el.getBoundingClientRect();
    if (el._toastMoveAnim) {
        el._toastMoveAnim.cancel();
        el._toastMoveAnim = null;
    }
    var reduceMotion = prefersReducedMotion();
    el.style.transition = reduceMotion
        ? "none"
        : "opacity 300ms ease, transform 300ms ease";
    el.style.position = "fixed";
    el.style.left = rect.left + "px";
    el.style.top = rect.top + "px";
    el.style.width = rect.width + "px";
    el.style.right = "auto";
    el.style.bottom = "auto";
    el.style.margin = "0";
    // 退场 toast 放到其余 toast 下方，避免移动中的 toast 从它下面穿过时被遮挡
    el.style.zIndex = "199";
    el.style.pointerEvents = "none";
    document.body.appendChild(el);
    void el.offsetWidth;
    el.style.opacity = "0";
    el.style.transform = "translateY(8px)";

    moving.forEach(function (m) {
        var newTop = m.el.getBoundingClientRect().top;
        var delta = m.top - newTop;
        if (reduceMotion || Math.abs(delta) < 0.5) return;
        var anim = m.el.animate(
            [
                { transform: "translateY(" + delta + "px)" },
                { transform: "translateY(0)" }
            ],
            {
                duration: 300,
                easing: "cubic-bezier(0.4, 0, 0.2, 1)"
            }
        );
        m.el._toastMoveAnim = anim;
        anim.onfinish = function () {
            if (m.el._toastMoveAnim === anim) m.el._toastMoveAnim = null;
        };
        anim.oncancel = function () {
            if (m.el._toastMoveAnim === anim) m.el._toastMoveAnim = null;
        };
    });
}

function _makeToast(
    title,
    body,
    titleBg,
    bodyBg,
    autoCloseSec,
    replace,
    closable,
    merge
) {
    _ensureToastRegion();
    var mergeKey = merge ? titleBg + "\n" + title + "\n" + body : "";
    if (merge) {
        for (var i = _toastStack.length - 1; i >= 0; i--) {
            var existing = _toastStack[i];
            if (!existing.closed() && existing.key === mergeKey) {
                existing.bump();
                return existing;
            }
        }
    }
    if (replace !== false && _currentToast) {
        _currentToast.close();
        _currentToast = null;
    }
    var reduceMotion = prefersReducedMotion();
    var el = document.createElement("div");
    el.className =
        "shrink-0 min-w-[240px] max-w-full rounded-control overflow-hidden shadow-overlay text-sm" +
        (reduceMotion ? "" : " transition-all duration-300");
    el.style.opacity = reduceMotion ? "1" : "0";
    el.style.transform = reduceMotion ? "translateY(0)" : "translateY(8px)";
    var countHTML = merge
        ? '<span class="toast-count text-xs font-semibold opacity-80 shrink-0" style="display:none"></span>'
        : "";
    var closeHTML =
        closable !== false
            ? '<button type="button" data-toast-close aria-label="' +
              escapeHtml(window.t("common.close")) +
              '" class="cursor-pointer text-white opacity-60 hover:opacity-100 border-0 bg-transparent p-0 shrink-0 w-6 h-6 -my-1 flex items-center justify-center"><img src="/assets/svg/close.svg" alt="" draggable="false" class="block w-4 h-4"></button>'
            : "";
    var rightHTML =
        countHTML || closeHTML
            ? '<span class="flex items-center gap-2 shrink-0">' +
              countHTML +
              closeHTML +
              "</span>"
            : "";
    el.innerHTML =
        '<div data-toast-head class="' +
        titleBg +
        ' relative text-white font-semibold px-4 py-2 rounded-t-control flex items-center justify-between gap-3">' +
        '<span class="truncate min-w-0 flex-1">' +
        title +
        "</span>" +
        rightHTML +
        '<div class="toast-bar" data-toast-bar aria-hidden="true"><div class="toast-bar-fill" data-toast-bar-fill></div></div>' +
        "</div>" +
        (body
            ? '<div data-toast-body class="' +
              bodyBg +
              " text-white px-4 py-2 rounded-b-control max-h-[60vh] overflow-y-auto break-words" +
              (titleBg === "bg-toast-success" ? "" : " select-text") +
              '">' +
              body +
              "</div>"
            : "");
    _toastStackEl.appendChild(el);
    if (!reduceMotion) {
        requestAnimationFrame(function () {
            el.style.opacity = "1";
            el.style.transform = "translateY(0)";
        });
    }

    var timer = null,
        closed = false,
        barMode = "",
        countdownMs = 0,
        remainingMs = 0,
        startedAt = 0,
        countdownOnDone = null,
        barRaf = 0,
        hovered = false,
        focused = false,
        currentHeadBg = titleBg,
        closableNow = closable !== false;
    function cleanup() {
        document.removeEventListener("visibilitychange", onVisibilityChange);
        el.remove();
        _toastStack = _toastStack.filter(function (t) {
            return !t.closed();
        });
        if (_currentToast && _currentToast.el === el) _currentToast = null;
        _refreshToastLayout();
    }
    function setToastRole(headBg) {
        var isError = headBg === "bg-toast-error";
        el.setAttribute("role", isError ? "alert" : "status");
        el.setAttribute("aria-live", isError ? "assertive" : "polite");
        el.setAttribute("aria-atomic", "true");
    }
    setToastRole(currentHeadBg);
    function close() {
        if (closed) return;
        closed = true;
        if (timer) {
            clearTimeout(timer);
            timer = null;
        }
        stopBarLoop();
        document.removeEventListener("visibilitychange", onVisibilityChange);
        if (prefersReducedMotion()) {
            cleanup();
            return;
        }
        _toastAnimateOut(el);
        _scheduleToastScrollable();
        setTimeout(cleanup, motionDuration(300));
    }
    function updateSuccessClick() {
        var on = closableNow && currentHeadBg === "bg-toast-success";
        el.style.cursor = on ? "pointer" : "";
        el.onclick = on ? close : null;
    }
    var closeBtn = el.querySelector("[data-toast-close]");
    if (closeBtn) {
        closeBtn.onclick = function (e) {
            e.stopPropagation();
            close();
        };
    }
    updateSuccessClick();
    var bar = el.querySelector("[data-toast-bar]");
    var barFill = el.querySelector("[data-toast-bar-fill]");
    function showBar(mode) {
        bar.classList.add("is-active");
        barMode = mode;
        barFill.style.transition =
            mode === "progress" && !prefersReducedMotion()
                ? "transform 0.2s linear"
                : "none";
        if (mode === "progress") {
            bar.removeAttribute("aria-hidden");
            bar.setAttribute("role", "progressbar");
            bar.setAttribute("aria-label", window.t("manage.taskProgress"));
            bar.setAttribute("aria-valuemin", "0");
            bar.setAttribute("aria-valuemax", "100");
        } else {
            bar.setAttribute("aria-hidden", "true");
            bar.removeAttribute("role");
            bar.removeAttribute("aria-label");
            bar.removeAttribute("aria-valuemin");
            bar.removeAttribute("aria-valuemax");
            bar.removeAttribute("aria-valuenow");
        }
    }
    function stopBarLoop() {
        if (barRaf) {
            cancelAnimationFrame(barRaf);
            barRaf = 0;
        }
    }
    function renderCountdown() {
        barFill.style.transition = "none";
        if (prefersReducedMotion()) {
            barFill.style.transform = "scaleX(1)";
            return;
        }
        var rem = remainingMs;
        if (timer) {
            rem = Math.max(0, remainingMs - (Date.now() - startedAt));
        }
        var ratio = countdownMs > 0 ? rem / countdownMs : 0;
        ratio = Math.max(0, Math.min(1, ratio));
        barFill.style.transform = "scaleX(" + ratio + ")";
    }
    function startBarLoop() {
        if (prefersReducedMotion() || barRaf || barMode !== "countdown") {
            return;
        }
        barRaf = requestAnimationFrame(function tick() {
            barRaf = 0;
            if (closed || barMode !== "countdown") return;
            renderCountdown();
            if (timer) barRaf = requestAnimationFrame(tick);
        });
    }
    function finishCountdown() {
        var done = countdownOnDone;
        countdownOnDone = null;
        close();
        if (typeof done === "function") done();
    }
    function armCountdown() {
        if (closed) return;
        var shouldRun =
            countdownMs > 0 &&
            remainingMs > 0 &&
            !hovered &&
            !focused &&
            document.visibilityState !== "hidden";
        if (shouldRun) {
            if (!timer) {
                startedAt = Date.now();
                timer = setTimeout(function () {
                    timer = null;
                    finishCountdown();
                }, remainingMs);
            }
            startBarLoop();
        } else {
            if (timer) {
                remainingMs -= Date.now() - startedAt;
                if (remainingMs < 0) remainingMs = 0;
                clearTimeout(timer);
                timer = null;
            }
            stopBarLoop();
            if (barMode === "countdown") renderCountdown();
            if (countdownMs > 0 && remainingMs <= 0) finishCountdown();
        }
    }
    function onVisibilityChange() {
        armCountdown();
    }
    function setProgress(done, total) {
        if (closed) return toast;
        var pct =
            total === undefined
                ? Number(done)
                : total > 0
                  ? (done / total) * 100
                  : 0;
        if (!isFinite(pct)) pct = 0;
        pct = Math.max(0, Math.min(100, pct));
        if (timer) {
            clearTimeout(timer);
            timer = null;
        }
        stopBarLoop();
        countdownMs = 0;
        remainingMs = 0;
        countdownOnDone = null;
        showBar("progress");
        bar.setAttribute("aria-valuenow", String(Math.round(pct)));
        barFill.style.transform = "scaleX(" + pct / 100 + ")";
        return toast;
    }
    function startCountdown(secs, onDone) {
        if (!(secs > 0)) return;
        if (timer) {
            clearTimeout(timer);
            timer = null;
        }
        stopBarLoop();
        countdownMs = secs * 1000;
        remainingMs = countdownMs;
        startedAt = 0;
        countdownOnDone = typeof onDone === "function" ? onDone : null;
        showBar("countdown");
        renderCountdown();
        armCountdown();
    }
    function armAutoClose() {
        if (autoCloseSec > 0) startCountdown(autoCloseSec);
    }
    el.addEventListener("mouseenter", function () {
        hovered = true;
        armCountdown();
    });
    el.addEventListener("mouseleave", function () {
        hovered = false;
        armCountdown();
    });
    el.addEventListener("focusin", function () {
        focused = true;
        armCountdown();
    });
    el.addEventListener("focusout", function (e) {
        focused = el.contains(e.relatedTarget);
        armCountdown();
    });
    document.addEventListener("visibilitychange", onVisibilityChange);
    if (autoCloseSec > 0) armAutoClose();
    var count = 1;
    var countEl = merge ? el.querySelector(".toast-count") : null;
    function bump() {
        count++;
        if (countEl) {
            countEl.textContent = "×" + count;
            countEl.style.display = "";
        }
        if (autoCloseSec > 0) armAutoClose();
        if (!prefersReducedMotion()) {
            el.animate(
                [
                    { transform: "translateX(0)" },
                    { transform: "translateX(-4px)" },
                    { transform: "translateX(4px)" },
                    { transform: "translateX(-3px)" },
                    { transform: "translateX(3px)" },
                    { transform: "translateX(0)" }
                ],
                { duration: 350, easing: "ease" }
            );
        }
        _refreshToastLayout(el);
    }
    var toast = {
        el: el,
        key: mergeKey,
        bump: bump,
        update: function (newTitle, newBody, newTitleBg, newBodyBg) {
            if (closed) return;
            var head = el.querySelector("[data-toast-head]");
            var bodyEl = el.querySelector("[data-toast-body]");
            if (newTitleBg) {
                head.className =
                    newTitleBg +
                    " relative text-white font-semibold px-4 py-2 rounded-t-control flex items-center justify-between gap-3";
                currentHeadBg = newTitleBg;
                setToastRole(newTitleBg);
                updateSuccessClick();
            }
            if (newBodyBg && bodyEl)
                bodyEl.className =
                    newBodyBg +
                    " text-white px-4 py-2 rounded-b-control max-h-[60vh] overflow-y-auto break-words" +
                    (newTitleBg === "bg-toast-success" ? "" : " select-text");
            if (newTitle)
                head.querySelector("span:first-child").textContent = newTitle;
            if (newBody && bodyEl) bodyEl.innerHTML = newBody;
        },
        setProgress: setProgress,
        startCountdown: startCountdown,
        addClose: function () {
            var titleBar = el.querySelector("[data-toast-head]");
            if (!titleBar.querySelector("[data-toast-close]")) {
                var xBtn = document.createElement("button");
                xBtn.type = "button";
                xBtn.setAttribute("data-toast-close", "");
                xBtn.setAttribute("aria-label", window.t("common.close"));
                xBtn.className =
                    "cursor-pointer text-white opacity-60 hover:opacity-100 border-0 bg-transparent p-0 shrink-0 w-6 h-6 -my-1 flex items-center justify-center";
                xBtn.innerHTML =
                    '<img src="/assets/svg/close.svg" alt="" draggable="false" class="block w-4 h-4">';
                xBtn.onclick = function (e) {
                    e.stopPropagation();
                    close();
                };
                titleBar.appendChild(xBtn);
            }
            closableNow = true;
            updateSuccessClick();
        },
        close: close,
        closed: function () {
            return closed;
        }
    };
    _toastStack.push(toast);
    _currentToast = toast;
    _refreshToastLayout(el);

    return toast;
}

function showError(msg) {
    _makeToast(
        window.t("common.error"),
        msg,
        "bg-toast-error",
        "bg-toast-error/80",
        0,
        false,
        true,
        true
    );
}

function showWarn(msg) {
    _makeToast(
        window.t("common.warning"),
        msg,
        "bg-toast-warning",
        "bg-toast-warning/80",
        8,
        false,
        true,
        true
    );
}

function showInfo(msg) {
    _makeToast(
        window.t("common.info"),
        msg,
        "bg-toast-progress",
        "bg-toast-progress/80",
        5,
        false
    );
}

function showSuccess(msg) {
    return _makeToast(
        window.t("common.success"),
        msg,
        "bg-toast-success",
        "bg-toast-success/80",
        5
    );
}

async function doImportCollections() {
    var res = await fetch(API + "/v0/tracker/import-collections", {
        method: "POST"
    });
    var d = await readJSON(res);
    if (!res.ok) {
        showError(errText(d, res.status));
        return;
    }
    showSuccess(MSG.importCollDone(d.count));
    window.dispatchEvent(new Event("seshat:trackers-changed"));
}

async function doRebuildELO() {
    var res = await fetch(API + "/v0/elo/rebuild", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d || d.status !== "ok") {
        showError(window.t("manage.rebuildFailed"));
        return;
    }
    showSuccess(window.t("manage.rebuildEloDone", { count: d.count }));
}

async function doUserFetch() {
    var res = await fetch(API + "/v0/fetch/user", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(MSG.errUserFetchFailed + errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}

async function doDeepRebuild() {
    var res = await fetch(API + "/v0/fetch/deep", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ confirm_clean: true })
    });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}

async function doFetchIndex() {
    var res = await fetch(API + "/v0/fetch/index", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}
