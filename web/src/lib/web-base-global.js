import * as wb from "@vanadiry/web-base";

wb.configure({
  locale: window.SESHAT_LOCALE || document.documentElement.lang || "zh-CN",
  assetsBase: "/assets",
  icons: {
    close: "svg/close.svg"
  },
  tooltip: {
    pinnable: true
  },
  theme: {
    storageKey: "theme",
    colorStorageKey: "theme_color",
    defaultMode: "auto",
    defaultColor: "default",
    colors: ["default", "miku"]
  },
  t(key) {
    return key;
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

window.lockScroll = wb.lockScroll;
window.unlockScroll = wb.unlockScroll;
window.modalFocusables = wb.modalFocusables;
window.modalCloseButton = wb.modalCloseButton;
window.modalHeader = wb.modalHeader;
window.modalBody = wb.modalBody;
window.modalFooter = wb.modalFooter;
window.modalDivider = wb.modalDivider;
window.createModal = wb.createModal;
window.showModal = wb.showModal;
window.closeModal = wb.closeModal;
window.confirmDialog = wb.confirmDialog;
window.confirmAction = wb.confirmAction;
window.showLightbox = wb.showLightbox;

window.copyToClipboard = wb.copyToClipboard;
window.copyButton = wb.copyButton;
window.highlightLink = wb.highlightLink;
window.highlightLinkHost = wb.highlightLinkHost;
window.modalLinkRow = wb.modalLinkRow;
window.externalUrlModal = wb.externalUrlModal;
window.openExternalUrl = wb.openExternalUrl;

window.loadLicenses = wb.loadLicenses;
window.clearLicensesCache = wb.clearLicensesCache;
window.openLicensesModal = wb.openLicensesModal;

window.initTopbarBehavior = wb.initTopbarBehavior;
window.collapseTopbar = wb.collapseTopbar;
window.expandTopbar = wb.expandTopbar;
window.toggleTopbar = wb.toggleTopbar;
window.collapseAllTopbars = wb.collapseAllTopbars;
window.expandAllTopbars = wb.expandAllTopbars;
window.toggleAllTopbars = wb.toggleAllTopbars;
window.isTopbarCollapsed = wb.isTopbarCollapsed;

window.initLoadBar = wb.initLoadBar;
window.beginLoading = wb.beginLoading;
window.endLoading = wb.endLoading;
window.withLoading = wb.withLoading;

window.initTheme = wb.initTheme;
window.setThemePreference = wb.setThemePreference;
window.getThemePreference = wb.getThemePreference;
window.setThemeColorPreference = wb.setThemeColorPreference;
window.getThemeColorPreference = wb.getThemeColorPreference;
window.disposeTheme = wb.disposeTheme;

window.initI18n = wb.initI18n;
window.loadLocale = wb.loadLocale;
window.fetchLocaleFile = wb.fetchLocaleFile;
window.setI18nMessages = wb.setI18nMessages;
window.getI18nReady = wb.getI18nReady;
window.getLocale = wb.getLocale;
window.flattenI18n = wb.flattenI18n;

window.showTooltip = wb.showTooltip;
window.hideTooltip = wb.hideTooltip;
window.pinTooltip = wb.pinTooltip;
window.closeTooltip = wb.closeTooltip;
window.isTooltipPinned = wb.isTooltipPinned;
window.tooltipTitle = wb.tooltipTitle;
window.tooltipSubtitle = wb.tooltipSubtitle;
window.tooltipHeader = wb.tooltipHeader;
window.tooltipBody = wb.tooltipBody;
window.tooltipDivider = wb.tooltipDivider;
window.tooltipLinkRow = wb.tooltipLinkRow;

window.bindFloatingCard = wb.bindFloatingCard;
window.bindHoldConfirm = wb.bindHoldConfirm;
window.cardDivider = wb.cardDivider;
window.cardSection = wb.cardSection;

wb.initTheme();
