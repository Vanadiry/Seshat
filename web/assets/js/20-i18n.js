// 多语言加载与文案替换
var I18N_LOCALE = "zh-CN";
var I18N_MESSAGES = {};

function flattenI18n(raw, prefix, out) {
    Object.keys(raw || {}).forEach(function (key) {
        if (key.charAt(0) === "_") return;
        var value = raw[key];
        var full = prefix ? prefix + "." + key : key;
        if (value && typeof value === "object" && !Array.isArray(value)) {
            flattenI18n(value, full, out);
        } else if (typeof value === "string") {
            out[full] = value;
        }
    });
}

function t(key, params) {
    var text = I18N_MESSAGES[key];
    if (text === undefined) return key;
    if (params) {
        text = text.replace(/\{(\w+)\}/g, function (match, name) {
            return Object.prototype.hasOwnProperty.call(params, name)
                ? String(params[name])
                : match;
        });
    }
    return text;
}
window.t = t;

function fetchLocaleFile(code) {
    return fetch("/locales/" + encodeURIComponent(code) + ".json").then(
        function (res) {
            if (!res.ok) throw new Error("locale " + code + ": " + res.status);
            return res.json();
        }
    );
}

window.i18nReady = (function () {
    var requested = window.SESHAT_LOCALE || "zh-CN";
    var loaded = requested;
    return fetchLocaleFile(requested)
        .catch(function () {
            loaded = "zh-CN";
            return fetchLocaleFile("zh-CN");
        })
        .then(function (data) {
            I18N_LOCALE = loaded;
            I18N_MESSAGES = {};
            flattenI18n(data, "", I18N_MESSAGES);
            document.documentElement.lang = loaded;
        })
        .catch(function () {
            I18N_LOCALE = loaded;
            I18N_MESSAGES = {};
        });
})();

// 兼容现有调用，动态读取语言文件
var MSG = {
    get configWarnBackendTitle() {
        return window.t("configWarn.backendTitle");
    },
    get configWarnBackendBody() {
        return window.t("configWarn.backendBody");
    },
    get configWarnFallbackTitle() {
        return window.t("configWarn.fallbackTitle");
    },
    get configWarnFallbackBody() {
        return window.t("configWarn.fallbackBody");
    },
    get configWarnBothTitle() {
        return window.t("configWarn.bothTitle");
    },
    get configWarnBothBody() {
        return window.t("configWarn.bothBody");
    },
    get configWarnFailedTitle() {
        return window.t("configWarn.failedTitle");
    },
    get configWarnFailedBody() {
        return window.t("configWarn.failedBody");
    },
    get btnCancel() {
        return window.t("common.cancel");
    },
    importCollDone: function (n) {
        return window.t("manage.importCollDone", { count: n });
    },
    confirmUserFetch: function () {
        return window.t("manage.confirmUserFetch", { user: window.USERNAME });
    },
    get confirmRebuildIndex() {
        return window.t("manage.confirmRebuildIndex");
    },
    confirmRebuildAll: function () {
        return window.t("manage.confirmRebuildAll", {
            home: window.SESHAT_HOME || "~/.vSoft/Seshat"
        });
    },
    get errInvalidTrackerName() {
        return window.t("errors.invalidTrackerName");
    },
    get errUserFetchFailed() {
        return window.t("errors.userFetchFailed");
    },
    get errNoUsername() {
        return window.t("errors.noUsername");
    },
    get progressConnecting() {
        return window.t("progress.connect");
    },
    get progressDone() {
        return window.t("progress.done");
    },
    get infoboxGender() {
        return window.t("linkify.gender");
    },
    get infoboxBloodType() {
        return window.t("linkify.bloodType");
    },
    get infoboxBirthday() {
        return window.t("linkify.birthday");
    },
    get bloodTypeMap() {
        return { 1: "A", 2: "B", 3: "AB", 4: "O" };
    },
    get epTypes() {
        return {
            0: window.t("enum.ep0"),
            1: window.t("enum.ep1"),
            2: window.t("enum.ep2"),
            3: window.t("enum.ep3"),
            4: window.t("enum.ep4"),
            5: window.t("enum.ep5"),
            6: window.t("enum.ep6")
        };
    },
    get subjectTypes() {
        return {
            1: window.t("enum.subject1"),
            2: window.t("enum.subject2"),
            3: window.t("enum.subject3"),
            4: window.t("enum.subject4"),
            6: window.t("enum.subject6")
        };
    },
    get genderMap() {
        return {
            male: window.t("enum.genderMale"),
            female: window.t("enum.genderFemale")
        };
    },
    get careerMap() {
        return {
            actor: window.t("enum.careerActor"),
            artist: window.t("enum.careerArtist"),
            illustrator: window.t("enum.careerIllustrator"),
            producer: window.t("enum.careerProducer"),
            seiyu: window.t("enum.careerSeiyu"),
            writer: window.t("enum.careerWriter")
        };
    }
};
