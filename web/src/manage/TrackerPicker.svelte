<script>
    import { trackers, trackerLabel } from "./store.js";

    let { selected = {}, onchange, emptyHint = "", status = "" } = $props();

    let sorted = $derived(
        $trackers.slice().sort(function (a, b) {
            if (a.type !== b.type) return a.type === "manual" ? -1 : 1;
            const an = trackerLabel(a);
            const bn = trackerLabel(b);
            if (an !== bn) return an.localeCompare(bn, "zh-Hans-CN");
            return a.id.localeCompare(b.id);
        })
    );

    let count = $derived(Object.keys(selected).length);
    let available = $derived(sorted.some((t) => t.count > 0));

    let statusText = $derived.by(() => {
        if (status) return status;
        if (!sorted.length) {
            return window.wb.t("tracker.none", { hint: emptyHint });
        }
        if (!available) {
            return window.wb.t("tracker.noneAvailable", { hint: emptyHint });
        }
        return window.wb.t("tracker.selected", { count: count });
    });
</script>

<div class="text-xs text-sub mb-1">{statusText}</div>
<div class="thin-scroll flex flex-col gap-1.5 max-h-60 overflow-y-auto pr-1">
    {#each sorted as t}
        <label
            class="wb-card wb-card-row wb-card-row-content wb-card-bordered min-h-10 min-w-0 text-sm {t.count >
            0
                ? 'wb-hover-highlight cursor-pointer'
                : 'opacity-50'}"
            style="--wb-card-border-color:var(--wb-bord)"
        >
            <input
                type="checkbox"
                value={t.id}
                checked={!!selected[t.id]}
                disabled={t.count <= 0}
                onchange={(e) => onchange(t.id, e.currentTarget.checked)}
                class="wb-checkbox shrink-0"
            />
            <span class="wb-card-main flex items-center gap-2 min-w-0">
                <span class="truncate min-w-0">{trackerLabel(t)}</span>
                {#if t.name && t.name !== t.id}
                    <span class="text-xs text-sub font-mono shrink-0">
                        {t.id}
                    </span>
                {/if}
            </span>
            <span class="ml-auto text-xs text-sub text-right shrink-0">
                {t.count > 0
                    ? window.wb.t("tracker.entries", { count: t.count })
                    : window.wb.t("tracker.empty")}
            </span>
            <span class="w-7 md:w-8 text-right text-xs text-sub shrink-0">
                {t.type === "auto"
                    ? window.wb.t("tracker.auto")
                    : window.wb.t("tracker.manual")}
            </span>
        </label>
    {/each}
</div>
