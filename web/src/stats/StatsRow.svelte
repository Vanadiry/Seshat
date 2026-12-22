<script>
    import { imgFallback } from "../lib/img.js";
    import { COL_ELO, COL_MY, COL_BGM, COL_ID } from "./columns.js";

    let {
        it,
        index = 0,
        sortKey,
        colOrder,
        myRates = {},
        orphanNames = {}
    } = $props();

    let isOrphan = $derived(!!it._orphan);
    let entry = $derived(isOrphan ? orphanNames[it.id] : undefined);
    let bg = $derived(index % 2 === 0 ? "bg-surface" : "bg-surface-raised");

    let ratingVal = $derived.by(() => {
        if (isOrphan) return it.rating ? it.rating.toFixed(1) : "1500";
        if (!it.rating) return "";
        return typeof it.rating === "number" ? it.rating.toFixed(1) : it.rating;
    });
    let pctVal = $derived(
        it.rank_pct != null ? it.rank_pct.toFixed(1) + "%" : ""
    );
    let eloCls = $derived(
        sortKey === "elo" ? "text-sm font-semibold" : "text-sm text-sub"
    );
    let myCls = $derived(
        sortKey === "my" ? "text-sm font-semibold" : "text-sm text-sub"
    );
    let bkgCls = $derived(
        sortKey === "score" ? "text-sm font-semibold" : "text-sm text-sub"
    );
</script>

{#snippet eloCell(rating, pct, cls, order)}
    <span
        class="{cls} {COL_ELO} flex justify-center gap-1 font-mono"
        style="order:{order}"
    >
        {#if rating && pct}
            <span class="flex-1 text-right font-mono">{rating}</span>
            <span class="text-sub flex-1 text-right font-mono">
                {pct}
            </span>
        {:else if pct}
            <span class="flex-1 text-right font-mono text-sub">{pct}</span>
        {:else}
            <span class="flex-1 text-right font-mono">{rating || "-"}</span>
        {/if}
    </span>
{/snippet}

{#snippet rowContent()}
    <span class="wb-card-media shrink-0">
        <img
            alt=""
            src={window.img("subject", it.id, "grid")}
            {@attach imgFallback({
                kind: "subject",
                id: it.id,
                size: "grid"
            })}
        />
    </span>
    <div class="wb-card-main">
        {#if isOrphan}
            {#if entry === undefined}
                <div class="wb-card-title text-sub">
                    {window.wb.t("common.loading")}
                </div>
            {:else if entry && entry.name}
                <div class="wb-card-title">
                    {window.primaryName(entry.name, entry.name_cn)}
                </div>
                {#if window.subName(entry.name, entry.name_cn)}
                    <div class="wb-card-subtitle">
                        {window.subName(entry.name, entry.name_cn)}
                    </div>
                {/if}
            {:else}
                <div class="wb-card-title text-sub">
                    {window.wb.t("common.untitled")}
                </div>
                <div class="wb-card-subtitle">
                    {window.wb.t("stats.readFailed")}
                </div>
            {/if}
        {:else}
            <div class="wb-card-title">
                {window.primaryName(it.name, it.name_cn)}
            </div>
            {#if window.subName(it.name, it.name_cn)}
                <div class="wb-card-subtitle">
                    {window.subName(it.name, it.name_cn)}
                </div>
            {/if}
        {/if}
    </div>
    {@render eloCell(ratingVal, pctVal, eloCls, colOrder.elo)}
    <span
        class="{myCls} {COL_MY} text-center font-mono"
        style="order:{colOrder.my}"
    >
        {myRates[it.id] || "-"}
    </span>
    <span
        class="{bkgCls} {COL_BGM} text-center font-mono"
        style="order:{colOrder.score}"
    >
        {isOrphan
            ? entry && entry.score != null
                ? entry.score.toFixed(1)
                : "-"
            : it.score
              ? it.score.toFixed(1)
              : "-"}
    </span>
    <span
        class="text-xs text-sub {COL_ID} text-center font-mono"
        style="order:{colOrder.id}"
    >
        #{it.id}
    </span>
{/snippet}

{#if isOrphan}
    <div
        id={"orphan-" + it.id}
        class="wb-hover-border flex min-w-[620px] items-center gap-4 px-3 py-1.5 {bg}"
    >
        {@render rowContent()}
    </div>
{:else}
    <a
        href={"/subject?id=" + it.id}
        class="wb-hover-border flex min-w-[620px] cursor-pointer items-center gap-4 px-3 py-1.5 no-underline {bg}"
    >
        {@render rowContent()}
    </a>
{/if}
