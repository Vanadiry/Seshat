// 第三方许可弹窗（后续迁移到 web-base Disclosure）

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
