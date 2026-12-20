// 通用弹窗：动态创建遮罩与卡片，统一焦点、Esc、遮罩点击和滚动锁定
var _modalScrollLocks = 0;
var _modalPrevPageOverflow = "";

function _scope() {
    return document.getElementById("page-scroll");
}

function lockScroll() {
    if (_modalScrollLocks++ === 0) {
        var page = _scope();
        if (!page) return;
        _modalPrevPageOverflow = page.style.overflowY;
        page.style.overflowY = "hidden";
    }
}

function unlockScroll() {
    if (_modalScrollLocks > 0 && --_modalScrollLocks === 0) {
        var page = _scope();
        if (page) page.style.overflowY = _modalPrevPageOverflow;
    }
}

// 弹窗内可聚焦元素，用于 Tab 循环
function modalFocusables(root) {
    return Array.prototype.filter.call(
        root.querySelectorAll(
            'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
        ),
        function (n) {
            return !n.disabled && n.getClientRects().length > 0;
        }
    );
}

// 确认弹窗
// opts: { title, okText, danger }
function confirmDialog(msg, cb, opts) {
    opts = opts || {};
    var title = opts.title
        ? '<div class="text-base font-bold mb-2">' +
          escapeHtml(opts.title) +
          "</div>"
        : "";
    var okText = opts.okText || window.t("common.confirm");
    var okClass = opts.danger
        ? "bg-toast-error hover:opacity-90"
        : "bg-pink-solid hover:opacity-90";
    var el = showModal(
        "<div>" +
            title +
            '<p id="confirm-msg" class="text-sm mb-4 leading-relaxed whitespace-pre-line min-h-0 overflow-y-auto thin-scroll">' +
            escapeHtml(msg) +
            "</p>" +
            '<div class="flex gap-2">' +
            '<button id="btn-confirm-cancel" type="button" data-autofocus class="flex-1 px-4 py-1.5 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text">' +
            escapeHtml(MSG.btnCancel) +
            "</button>" +
            '<button id="btn-confirm-exec" type="button" class="flex-1 px-4 py-1.5 rounded-control text-white text-sm font-semibold cursor-pointer border-0 ' +
            okClass +
            '">' +
            escapeHtml(okText) +
            "</button>" +
            "</div>" +
            "</div>"
    );
    el.firstElementChild.setAttribute("aria-labelledby", "confirm-msg");
    var confirmBtn = el.querySelector("#btn-confirm-exec");
    var cancelBtn = el.querySelector("#btn-confirm-cancel");
    confirmBtn.onclick = function () {
        // 弹窗有 200ms 淡出，淡出期间按钮仍可点击，避免双击重复执行
        if (confirmBtn.disabled) return;
        confirmBtn.disabled = true;
        closeModal(el);
        cb();
    };
    cancelBtn.onclick = function () {
        closeModal(el);
    };
    return el;
}

// 兼容原有调用
function confirmAction(msg, cb, opts) {
    return confirmDialog(msg, cb, opts);
}

// 通用弹窗
function showModal(html, wide, opts) {
    opts = opts || {};
    var reduceMotion = prefersReducedMotion();
    var el = document.createElement("div");
    el.className =
        "fixed inset-0 z-[400] flex items-center justify-center bg-scrim-soft backdrop-blur-sm" +
        (reduceMotion ? "" : " transition-opacity duration-200");
    el.style.opacity = reduceMotion ? "1" : "0";
    // 只有按下和松开都落在遮罩本身才关闭，避免拖选文本误关
    var downOnOverlay = false;
    var upOnOverlay = false;
    el.addEventListener("mousedown", function (e) {
        downOnOverlay = e.target === el;
    });
    el.addEventListener("mouseup", function (e) {
        upOnOverlay = e.target === el;
    });
    el.onclick = function (e) {
        if (e.target === el && downOnOverlay && upOnOverlay) closeModal(el);
        downOnOverlay = false;
        upOnOverlay = false;
    };
    // 关闭后把焦点还给打开弹窗的元素
    el._prevFocus = document.activeElement;
    el.addEventListener("keydown", function (e) {
        if (e.key === "Escape") {
            e.preventDefault();
            closeModal(el);
            return;
        }
        if (e.key !== "Tab") return;
        var items = modalFocusables(el);
        if (!items.length) return;
        var first = items[0];
        var last = items[items.length - 1];
        if (e.shiftKey && document.activeElement === first) {
            e.preventDefault();
            last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
            e.preventDefault();
            first.focus();
        }
    });
    var size = opts.fill
        ? "w-[min(800px,calc(100vw-32px))] h-[85vh]"
        : wide
          ? "w-[min(800px,calc(100vw-32px))]"
          : "w-[min(520px,calc(100vw-32px))]";
    var cardCls = opts.fill
        ? "flex flex-col overflow-hidden"
        : "max-h-[85vh] overflow-y-auto";
    el.innerHTML =
        '<div class="bg-surface-alt border border-bord rounded-card p-4 ' +
        size +
        " " +
        cardCls +
        " shadow-overlay" +
        (reduceMotion ? "" : " transition-all duration-200") +
        '" role="dialog" aria-modal="true"' +
        (reduceMotion ? "" : ' style="opacity:0;transform:scale(.95)"') +
        ">" +
        html +
        "</div>";
    document.body.appendChild(el);
    // 先提交初始样式，确保后续 rAF 修改能触发过渡动画
    el.getBoundingClientRect();
    lockScroll();
    function focusInitial() {
        var preferred = el.querySelector("[data-autofocus]");
        if (preferred) {
            preferred.focus();
        } else {
            var items = modalFocusables(el);
            if (items.length) items[0].focus();
        }
    }
    if (reduceMotion) {
        el.firstElementChild.style.opacity = "1";
        el.firstElementChild.style.transform = "scale(1)";
        focusInitial();
    } else {
        requestAnimationFrame(function () {
            el.style.opacity = "1";
            el.firstElementChild.style.opacity = "1";
            el.firstElementChild.style.transform = "scale(1)";
            focusInitial();
        });
    }
    return el;
}

function closeModal(el) {
    if (!el || el._closing) return;
    el._closing = true;
    var reduceMotion = prefersReducedMotion();
    var back = el._prevFocus;
    unlockScroll();
    if (reduceMotion) {
        el.style.transition = "none";
        if (el.firstElementChild) {
            el.firstElementChild.style.transition = "none";
        }
    }
    el.style.opacity = "0";
    if (el.firstElementChild) {
        el.firstElementChild.style.opacity = "0";
        el.firstElementChild.style.transform = "scale(.95)";
    }
    setTimeout(function () {
        el.remove();
    }, motionDuration(200));
    if (back && document.contains(back) && typeof back.focus === "function") {
        back.focus();
    }
}
