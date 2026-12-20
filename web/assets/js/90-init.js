// 页面底部初始化
if (window.i18nReady) {
    window.i18nReady.then(showConfigWarn);
} else {
    showConfigWarn();
}
