// 多语言加载与文案替换（使用 web-base i18n）
window.i18nReady = window.wb.initI18n(window.SESHAT_LOCALE || "zh-CN");
window.t = window.wb.t;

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
