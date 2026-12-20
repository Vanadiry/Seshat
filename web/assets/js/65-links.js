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

// 复制按钮反馈：短暂替换为成功或失败提示，1.5 秒后还原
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

// 第三方许可弹窗
var _licensesPromise = null;
function loadLicenses() {
    if (!_licensesPromise) {
        _licensesPromise = fetch("/assets/licenses.json").then(function (r) {
            if (!r.ok) throw new Error("HTTP " + r.status);
            return r.json();
        });
    }
    return _licensesPromise;
}

async function openLicensesModal() {
    var data;
    try {
        data = await loadLicenses();
    } catch (e) {
        _licensesPromise = null;
        window.showError(window.t("links.licenseLoadFailed"));
        return;
    }
    var items = Array.isArray(data && data.licenses) ? data.licenses : [];
    var body = items.length
        ? items
              .map(function (it) {
                  var textKeys = Array.isArray(it.licenseText)
                      ? it.licenseText
                      : it.licenseText
                        ? [it.licenseText]
                        : [];
                  var textBlocks = "";
                  textKeys.forEach(function (key) {
                      var licenseText = data.texts && data.texts[key];
                      if (!licenseText) return;
                      textBlocks +=
                          '<div class="rounded-control border border-bord-mid bg-bg overflow-hidden">' +
                          '<div class="p-3 text-xs text-sub leading-relaxed whitespace-pre-wrap select-text max-h-48 overflow-y-auto">' +
                          escapeHtml(licenseText) +
                          "</div>" +
                          "</div>";
                  });
                  var hasText = !!textBlocks;
                  var source = it.source || it.url || "";
                  var content =
                      '<div class="flex-1 min-w-0">' +
                      '<div class="flex items-center gap-1.5 min-w-0">' +
                      (source
                          ? '<button type="button" data-url="' +
                            escapeHtml(source) +
                            '" onclick="' +
                            (hasText
                                ? "event.preventDefault();event.stopPropagation();"
                                : "") +
                            'externalUrlModal(this.dataset.url)" class="truncate text-sm text-text hover:text-pink hover:underline cursor-pointer border-0 bg-transparent p-0">' +
                            escapeHtml(it.name || "") +
                            "</button>"
                          : '<span class="truncate text-sm text-text">' +
                            escapeHtml(it.name || "") +
                            "</span>") +
                      (it.author
                          ? '<span class="shrink-0 text-xs text-sub">' +
                            escapeHtml(
                                window.t("links.author", {
                                    author: it.author
                                })
                            ) +
                            "</span>"
                          : "") +
                      "</div>" +
                      (it.subline
                          ? '<div class="mt-1 text-xs text-sub leading-relaxed break-words">' +
                            escapeHtml(it.subline) +
                            "</div>"
                          : "") +
                      "</div>" +
                      '<span class="shrink-0 text-xs text-sub">' +
                      escapeHtml(it.license || "") +
                      "</span>" +
                      (hasText
                          ? '<span class="license-chevron shrink-0 text-sub"></span>'
                          : "");
                  if (!hasText) {
                      return (
                          '<div class="license-item border-b border-bord-light last:border-0">' +
                          '<div class="flex items-center gap-3 px-2 py-2.5">' +
                          content +
                          "</div>" +
                          "</div>"
                      );
                  }
                  return (
                      '<details class="license-item border-b border-bord-light last:border-0">' +
                      '<summary class="flex items-center gap-3 px-2 py-2.5 rounded-control cursor-pointer list-none hover:bg-active transition-colors">' +
                      content +
                      "</summary>" +
                      '<div class="px-2 pb-3 flex flex-col gap-2">' +
                      textBlocks +
                      "</div>" +
                      "</details>"
                  );
              })
              .join("")
        : '<div class="text-xs text-sub px-2 py-2">' +
          escapeHtml(window.t("links.noLicenses")) +
          "</div>";

    showModal(
        '<div class="flex flex-col flex-1 min-h-0">' +
            '<div class="flex items-center justify-between gap-4 pl-2 pb-2.5 mb-2.5 border-b border-bord-light shrink-0">' +
            '<div class="min-w-0">' +
            '<div class="text-base font-bold">' +
            escapeHtml(window.t("settings.thirdPartyLicenses")) +
            "</div>" +
            '<div class="text-xs text-sub truncate mt-0.5">' +
            escapeHtml(window.t("links.licensesSubtitle")) +
            "</div>" +
            "</div>" +
            '<button type="button" onclick="closeModal(this.closest(\'.fixed\'))" aria-label="' +
            escapeHtml(window.t("common.close")) +
            '" class="modal-close"><img src="/assets/svg/close.svg" alt="" draggable="false"></button>' +
            "</div>" +
            '<div class="flex-1 min-h-0 overflow-y-auto">' +
            body +
            "</div>" +
            "</div>",
        true,
        { fill: true }
    );
}
window.openLicensesModal = openLicensesModal;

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
            '" class="modal-close"><img src="/assets/svg/close.svg" alt="" draggable="false"></button>' +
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
