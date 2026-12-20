// 复制文本；失败时返回 rejected promise，由调用方提示
function copyToClipboard(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
        return navigator.clipboard.writeText(text);
    }
    // 非安全上下文没有 Clipboard API，退回 execCommand
    return new Promise(function (resolve, reject) {
        var ta = document.createElement("textarea");
        ta.value = text;
        ta.setAttribute("readonly", "");
        ta.style.position = "fixed";
        ta.style.opacity = "0";
        document.body.appendChild(ta);
        ta.select();
        var ok = false;
        try {
            ok = document.execCommand("copy");
        } catch (e) {
            ok = false;
        }
        ta.remove();
        if (ok) resolve();
        else reject(new Error(window.t("common.copyFailed")));
    });
}

// 复制按钮反馈：成功「已复制」、失败「复制失败」，1.5 秒后还原
function copyButton(btn, text) {
    var original = btn.textContent;
    var apply = function (label) {
        btn.textContent = label;
        setTimeout(function () {
            btn.textContent = original;
        }, 1500);
    };
    copyToClipboard(text === undefined ? btn.dataset.url : text).then(
        function () {
            apply(window.t("common.copied"));
        },
        function () {
            apply(window.t("common.copyFailed"));
        }
    );
}

// 高亮 URL 中的主机名
function highlightLinkHost(text) {
    var s = String(text || "");
    try {
        new URL(s);
        var schemeEnd = s.indexOf("://");
        var hostStart = schemeEnd >= 0 ? schemeEnd + 3 : 0;
        var hostEnd = hostStart;
        while (hostEnd < s.length && "/?#".indexOf(s[hostEnd]) < 0) {
            hostEnd++;
        }
        if (hostEnd > hostStart) {
            return (
                escapeHtml(s.slice(0, hostStart)) +
                '<span class="text-pink font-semibold">' +
                escapeHtml(s.slice(hostStart, hostEnd)) +
                "</span>" +
                escapeHtml(s.slice(hostEnd))
            );
        }
    } catch (_) {}
    return escapeHtml(s);
}

// 外部地址弹窗
function externalUrlModal(url, opts) {
    opts = opts || {};
    var urlAttr = escapeHtml(url);
    var modal = showModal(
        '<div class="flex flex-col">' +
            '<div class="flex items-center justify-between gap-4 pl-2 pb-2.5 mb-2.5 border-b border-bord-light shrink-0">' +
            '<div class="min-w-0">' +
            '<div id="external-url-title" class="text-base font-bold">' +
            escapeHtml(window.t("links.title")) +
            "</div>" +
            (opts.text
                ? '<div class="text-xs text-sub mt-0.5 leading-relaxed">' +
                  opts.text +
                  "</div>"
                : "") +
            "</div>" +
            '<button type="button" onclick="closeModal(this.closest(\'.fixed\'))" aria-label="' +
            escapeHtml(window.t("common.close")) +
            '" class="modal-close"><img src="/assets/close.svg" alt="" draggable="false"></button>' +
            "</div>" +
            '<div class="flex items-center gap-2 min-w-0 rounded-control px-2 py-1.5 hover:bg-active transition-colors">' +
            '<span class="select-text text-[13px] text-text break-all min-w-0" title="' +
            urlAttr +
            '">' +
            highlightLinkHost(url) +
            "</span>" +
            "</div>" +
            '<div class="flex gap-2 mt-3">' +
            '<button type="button" data-url="' +
            urlAttr +
            '" data-autofocus onclick="copyButton(this)" class="flex-1 px-4 py-1.5 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text">' +
            escapeHtml(window.t("common.copy")) +
            "</button>" +
            '<button type="button" data-url="' +
            urlAttr +
            '" onclick="openUrl(this.dataset.url);closeModal(this.closest(\'.fixed\'))" class="flex-1 px-4 py-1.5 rounded-control bg-pink-solid text-white text-sm font-semibold cursor-pointer border-0 hover:opacity-90">' +
            escapeHtml(window.t("common.open")) +
            "</button>" +
            "</div>" +
            "</div>"
    );
    modal.firstElementChild.setAttribute(
        "aria-labelledby",
        "external-url-title"
    );
    return modal;
}

function openExternalUrl(url) {
    if (!url) return;
    externalUrlModal(url, { text: escapeHtml(window.t("links.hint")) });
}
