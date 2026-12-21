<script>
    import DangerButton from "./DangerButton.svelte";
    import { API_BASE } from "./store.js";

    let eloVisible = window.resolve("elo") !== "hidden";
    let orphanBusy = $state("");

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
                title: window.wb.t("danger.rebuildIndex"),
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

    async function cleanOrphans() {
        orphanBusy = window.wb.t("danger.cleanOrphansScanning");
        try {
            const res = await fetch(API_BASE + "/v0/orphans/preview", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: "{}"
            });
            const d = await window.readJSON(res);
            orphanBusy = "";
            if (!res.ok || !d) {
                window.showError(window.errText(d, res.status));
                return;
            }
            const msg = window.wb.t("danger.cleanOrphansConfirm", d);
            window.confirmDialog(
                msg,
                async function () {
                    orphanBusy = window.wb.t("danger.cleanOrphansCleaning");
                    try {
                        const r = await fetch(API_BASE + "/v0/orphans/clean", {
                            method: "POST",
                            headers: { "Content-Type": "application/json" },
                            body: "{}"
                        });
                        const rd = await window.readJSON(r);
                        orphanBusy = "";
                        if (!r.ok || !rd) {
                            window.showError(window.errText(rd, r.status));
                            return;
                        }
                        if (rd.task_id) window.startProgress(rd.task_id);
                    } catch (e) {
                        orphanBusy = "";
                        window.showError(
                            e && e.message ? e.message : String(e)
                        );
                    }
                },
                {
                    title: window.wb.t("danger.cleanOrphans"),
                    okText: window.wb.t("danger.cleanOrphansOk"),
                    danger: true
                }
            );
        } catch (e) {
            orphanBusy = "";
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
                title: window.wb.t("danger.rebuildAll"),
                okText: window.wb.t("danger.rebuildAll"),
                danger: true
            });
        } catch (_) {
            window.confirmDialog(
                confirmRebuildAllText().replace(/[.。]$/, "") +
                    window.wb.t("danger.irreversible"),
                window.doDeepRebuild,
                {
                    title: window.wb.t("danger.rebuildAll"),
                    okText: window.wb.t("danger.rebuildAll"),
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
            label={window.wb.t("danger.rebuildIndex")}
            onConfirm={rebuildIndex}
        />
        {#if eloVisible}
            <DangerButton
                label={window.wb.t("danger.rebuildElo")}
                onConfirm={rebuildElo}
            />
        {/if}
        <DangerButton
            label={window.wb.t("danger.cleanOrphans")}
            onConfirm={cleanOrphans}
        />
        <DangerButton
            label={window.wb.t("danger.rebuildAll")}
            onConfirm={rebuildAll}
        />
    </div>
</section>

{#if orphanBusy}
    <div
        class="progress-overlay progress-overlay-topbar z-20"
        style="--wb-progress-top:var(--topbar-h)"
    >
        <div
            class="progress-card"
            role="status"
            aria-live="polite"
            tabindex="-1"
        >
            <p class="progress-title">
                {window.wb.t("danger.cleanOrphans")}
            </p>
            <p class="progress-status flex items-center justify-center gap-2">
                <span class="spin"></span>{orphanBusy}
            </p>
        </div>
    </div>
{/if}
