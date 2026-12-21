// Toast 由 web-base 运行时提供；这里保留依赖 Toast 的管理操作

async function doImportCollections() {
    var res = await fetch(API + "/v0/tracker/import-collections", {
        method: "POST"
    });
    var d = await readJSON(res);
    if (!res.ok) {
        showError(errText(d, res.status));
        return;
    }
    showSuccess(MSG.importCollDone(d.count));
    window.dispatchEvent(new Event("seshat:trackers-changed"));
}

async function doRebuildELO() {
    var res = await fetch(API + "/v0/elo/rebuild", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d || d.status !== "ok") {
        showError(window.t("manage.rebuildFailed"));
        return;
    }
    showSuccess(window.t("manage.rebuildEloDone", { count: d.count }));
}

async function doUserFetch() {
    var res = await fetch(API + "/v0/fetch/user", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(MSG.errUserFetchFailed + errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}

async function doDeepRebuild() {
    var res = await fetch(API + "/v0/fetch/deep", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ confirm_clean: true })
    });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}

async function doFetchIndex() {
    var res = await fetch(API + "/v0/fetch/index", { method: "POST" });
    var d = await readJSON(res);
    if (!res.ok || !d) {
        showError(errText(d, res.status));
        return;
    }
    if (d.task_id) startProgress(d.task_id);
}
