<script>
    import { onDestroy, tick } from "svelte";
    import DangerButton from "./DangerButton.svelte";
    import { API_BASE } from "./store.js";

    let eloVisible = window.resolve("elo") !== "hidden";
    let orphanVisible = window.resolve("orphans") !== "hidden";
    let orphanBusy = $state("");
    let orphanOpen = $state(false);
    let orphanOverlay = $state(null);
    let orphanTimer = 0;
    let orphanSeq = 0;
    let orphanScanAbort = null;

    async function showOrphanBusy(text) {
        const seq = ++orphanSeq;
        clearTimeout(orphanTimer);
        orphanBusy = text;
        orphanOpen = false;
        await tick();
        if (orphanOverlay) orphanOverlay.getBoundingClientRect();
        requestAnimationFrame(function () {
            if (seq === orphanSeq) orphanOpen = true;
        });
    }

    function clearOrphanBusy() {
        orphanSeq++;
        orphanOpen = false;
        clearTimeout(orphanTimer);
        orphanTimer = setTimeout(function () {
            if (!orphanOpen) orphanBusy = "";
        }, 200);
    }

    onDestroy(function () {
        clearTimeout(orphanTimer);
    });

    function confirmRebuildAllText() {
        return window.wb.t("manage.confirmRebuildAll", {
            home: window.SESHAT_HOME || "~/.vSoft/Seshat"
        });
    }

    function rebuildIndex() {
        window.confirmDialog(
            window.wb.t("danger.confirmRebuildIndex"),
            window.doFetchIndex,
            {
                title: window.wb.t("progress.rebuildIndex"),
                okText: window.wb.t("danger.rebuild"),
                danger: true
            }
        );
    }

    function rebuildElo() {
        window.confirmDialog(
            window.wb.t("danger.confirmRebuildElo"),
            window.doRebuildELO,
            {
                title: window.wb.t("danger.rebuildElo"),
                okText: window.wb.t("danger.rebuild"),
                danger: true
            }
        );
    }

    function stopOrphanScan() {
        const controller = orphanScanAbort;
        orphanScanAbort = null;
        if (controller) controller.abort();
        clearOrphanBusy();
    }

    function cleanOrphans() {
        window.confirmDialog(
            window.wb.t("danger.cleanOrphansPreScan"),
            startOrphanScan,
            {
                title: window.wb.t("progress.cleanOrphans"),
                okText: window.wb.t("danger.cleanOrphansStartScan")
            }
        );
    }

    async function startOrphanScan() {
        const controller = new AbortController();
        orphanScanAbort = controller;
        await showOrphanBusy(window.wb.t("danger.cleanOrphansScanning"));
        if (controller.signal.aborted) return;
        try {
            const res = await fetch(API_BASE + "/v0/orphans/preview", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: "{}",
                signal: controller.signal
            });
            const d = await window.readJSON(res);
            if (orphanScanAbort === controller) orphanScanAbort = null;
            clearOrphanBusy();
            if (!res.ok || !d) {
                window.showError(window.errText(d, res.status));
                return;
            }
            const keys = [
                "subjects",
                "subject_images",
                "characters",
                "character_images",
                "character_photos",
                "persons",
                "person_images",
                "person_photos",
                "album_json",
                "empty_dirs",
                "temp_files"
            ];
            if (!keys.some((k) => Number(d[k]) > 0)) {
                window.showInfo(window.wb.t("danger.cleanOrphansNone"));
                return;
            }
            const msg = window.wb.t("danger.cleanOrphansConfirm", d);
            window.confirmDialog(
                msg,
                async function () {
                    try {
                        const r = await fetch(API_BASE + "/v0/orphans/clean", {
                            method: "POST",
                            headers: { "Content-Type": "application/json" },
                            body: "{}"
                        });
                        const rd = await window.readJSON(r);
                        if (!r.ok || !rd) {
                            window.showError(window.errText(rd, r.status));
                            return;
                        }
                        if (rd.task_id) window.startProgress(rd.task_id);
                    } catch (e) {
                        window.showError(
                            e && e.message ? e.message : String(e)
                        );
                    }
                },
                {
                    title: window.wb.t("progress.cleanOrphans"),
                    okText: window.wb.t("danger.cleanOrphansOk"),
                    danger: true
                }
            );
        } catch (e) {
            if (orphanScanAbort === controller) orphanScanAbort = null;
            clearOrphanBusy();
            if (e && e.name === "AbortError") return;
            window.showError(e && e.message ? e.message : String(e));
        }
    }

    async function rebuildAll() {
        try {
            const d = await window.api("/v0/tracker");
            let msg = confirmRebuildAllText().replace(/。$/, "");
            if (d && typeof d.total === "number") {
                msg += window.wb.t("danger.trackerCount", { count: d.total });
            }
            msg += window.wb.t("danger.irreversible");
            window.confirmDialog(msg, window.doDeepRebuild, {
                title: window.wb.t("progress.rebuildAll"),
                okText: window.wb.t("progress.rebuildAll"),
                danger: true
            });
        } catch (_) {
            window.confirmDialog(
                confirmRebuildAllText().replace(/[.。]$/, "") +
                    window.wb.t("danger.irreversible"),
                window.doDeepRebuild,
                {
                    title: window.wb.t("progress.rebuildAll"),
                    okText: window.wb.t("progress.rebuildAll"),
                    danger: true
                }
            );
        }
    }
</script>

<section class="mb-8">
    <div
        class="wb-section-title mb-3"
        style="--wb-section-bar-color:var(--wb-danger);--wb-section-title-color:var(--wb-danger)"
    >
        <span class="wb-section-bar" aria-hidden="true"></span>
        <h2 class="wb-section-title-label">
            {window.wb.t("danger.heading")}
        </h2>
    </div>
    <p class="text-xs text-sub mb-3">{window.wb.t("danger.hint")}</p>
    <div class="flex flex-col gap-2">
        <DangerButton
            label={window.wb.t("progress.rebuildIndex")}
            onConfirm={rebuildIndex}
        />
        {#if eloVisible}
            <DangerButton
                label={window.wb.t("danger.rebuildElo")}
                onConfirm={rebuildElo}
            />
        {/if}
        {#if orphanVisible}
            <DangerButton
                label={window.wb.t("progress.cleanOrphans")}
                onConfirm={cleanOrphans}
            />
        {/if}
        <DangerButton
            label={window.wb.t("progress.rebuildAll")}
            onConfirm={rebuildAll}
        />
    </div>
</section>

{#if orphanBusy}
    <div
        class="progress-overlay progress-overlay-topbar z-20"
        style="--wb-progress-top:var(--topbar-h);opacity:{orphanOpen ? 1 : 0}"
    >
        <div
            class="progress-card"
            role="status"
            aria-live="polite"
            tabindex="-1"
            style="opacity:{orphanOpen ? 1 : 0};transform:scale({orphanOpen
                ? 1
                : 0.95})"
        >
            <p class="progress-title">
                {window.wb.t("progress.cleanOrphans")}
            </p>
            <p class="progress-status flex items-center justify-center gap-2">
                <span class="spin"></span>{orphanBusy}
            </p>
            <button
                type="button"
                onclick={stopOrphanScan}
                class="wb-btn wb-btn-danger-outline progress-cancel"
            >
                {window.wb.t("manage.abortTask")}
            </button>
        </div>
    </div>
{/if}
