// 渐入动画结束后移除 animation，避免持续形成 stacking context 遮挡悬浮层
document.addEventListener("animationend", function (e) {
    if (
        e.animationName === "imgFadeIn" &&
        e.target instanceof Element &&
        e.target.classList.contains("fade-in")
    ) {
        e.target.style.animation = "none";
    }
});

// 页面底部初始化
if (window.i18nReady) {
    window.i18nReady.then(showConfigWarn);
} else {
    showConfigWarn();
}
