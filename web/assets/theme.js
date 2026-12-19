!(function () {
    var pref = localStorage.getItem("theme") || "auto";
    var media = window.matchMedia("(prefers-color-scheme: light)");
    function isLight(theme) {
        return theme === "light" || (theme === "auto" && media.matches);
    }
    function apply(theme) {
        document.documentElement.classList.toggle("light", isLight(theme));
    }
    window.setThemePreference = function (theme, persist) {
        pref = theme || "auto";
        if (persist) localStorage.setItem("theme", pref);
        apply(pref);
    };
    window.getThemePreference = function () {
        return pref;
    };
    media.addEventListener("change", function () {
        if (window.getThemePreference() === "auto") apply("auto");
    });
    apply(pref);
})();
