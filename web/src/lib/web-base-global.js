import * as wb from "@vanadiry/web-base";

wb.configure({
    locale: window.SESHAT_LOCALE || document.documentElement.lang || "zh-CN",
    assetsBase: "/assets",
    icons: {
        close: "svg/close.svg"
    },
    t(key, params) {
        return window.t ? window.t(key, params) : key;
    },
    openUrl(url) {
        if (window.openUrl) window.openUrl(url);
        else window.open(url, "_blank", "noopener");
    }
});

window.wb = wb;
window.createToast = wb.createToast;
window.showError = wb.showError;
window.showWarn = wb.showWarn;
window.showInfo = wb.showInfo;
window.showSuccess = wb.showSuccess;
window.showLoading = wb.showLoading;
