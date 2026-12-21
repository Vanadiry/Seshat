<script>
    import DangerButton from "./DangerButton.svelte";

    let eloVisible = window.resolve("elo") !== "hidden";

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
            label={window.wb.t("danger.rebuildAll")}
            onConfirm={rebuildAll}
        />
    </div>
</section>
