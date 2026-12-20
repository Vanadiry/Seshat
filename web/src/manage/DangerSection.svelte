<script>
    import DangerButton from "./DangerButton.svelte";

    let eloVisible = window.resolve("elo") !== "hidden";

    function rebuildIndex() {
        window.confirmDialog(
            window.t("danger.confirmRebuildIndex"),
            window.doFetchIndex,
            {
                title: window.t("danger.rebuildIndex"),
                okText: window.t("danger.rebuild"),
                danger: true
            }
        );
    }

    function rebuildElo() {
        window.confirmDialog(
            window.t("danger.confirmRebuildElo"),
            window.doRebuildELO,
            {
                title: window.t("danger.rebuildElo"),
                okText: window.t("danger.rebuild"),
                danger: true
            }
        );
    }

    async function rebuildAll() {
        try {
            const d = await window.api("/v0/tracker");
            let msg = window.MSG.confirmRebuildAll().replace(/。$/, "");
            if (d && typeof d.total === "number") {
                msg += window.t("danger.trackerCount", { count: d.total });
            }
            msg += window.t("danger.irreversible");
            window.confirmDialog(msg, window.doDeepRebuild, {
                title: window.t("danger.rebuildAll"),
                okText: window.t("danger.rebuildAll"),
                danger: true
            });
        } catch (_) {
            window.confirmDialog(
                window.MSG.confirmRebuildAll().replace(/[.。]$/, "") +
                    window.t("danger.irreversible"),
                window.doDeepRebuild,
                {
                    title: window.t("danger.rebuildAll"),
                    okText: window.t("danger.rebuildAll"),
                    danger: true
                }
            );
        }
    }
</script>

<section class="mb-8">
    <div class="flex items-center gap-2 mb-3">
        <span class="w-[3px] h-[18px] bg-[#dc2626] rounded-sm"></span>
        <h2 class="font-bold text-sm text-[#dc2626]">
            {window.t("danger.heading")}
        </h2>
    </div>
    <p class="text-xs text-sub mb-3">{window.t("danger.hint")}</p>
    <div class="flex flex-col gap-2">
        <DangerButton
            label={window.t("danger.rebuildIndex")}
            onConfirm={rebuildIndex}
        />
        {#if eloVisible}
            <DangerButton
                label={window.t("danger.rebuildElo")}
                onConfirm={rebuildElo}
            />
        {/if}
        <DangerButton
            label={window.t("danger.rebuildAll")}
            onConfirm={rebuildAll}
        />
    </div>
</section>
