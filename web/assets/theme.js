!(function () {
    var pref = localStorage.getItem("theme") || "auto";
    var color = localStorage.getItem("theme_color") || "default";
    var THEME_COLORS = {
        default: true,
        miku: true
    };
    var media = window.matchMedia("(prefers-color-scheme: light)");
    function isLight(theme) {
        return theme === "light" || (theme === "auto" && media.matches);
    }
    function apply(theme) {
        document.documentElement.classList.toggle("light", isLight(theme));
    }
    function applyColor(next) {
        color = THEME_COLORS[next] ? next : "default";
        document.documentElement.dataset.themeColor = color;
    }
    window.setThemePreference = function (theme, persist) {
        pref = theme || "auto";
        if (persist) localStorage.setItem("theme", pref);
        apply(pref);
    };
    window.getThemePreference = function () {
        return pref;
    };
    window.setThemeColorPreference = function (next, persist) {
        next = THEME_COLORS[next] ? next : "default";
        color = next;
        if (persist) localStorage.setItem("theme_color", color);
        applyColor(color);
    };
    window.getThemeColorPreference = function () {
        return color;
    };
    media.addEventListener("change", function () {
        if (window.getThemePreference() === "auto") apply("auto");
    });
    apply(pref);
    applyColor(color);
})();
