<script>
    import PosterCard from "../lib/PosterCard.svelte";

    let { items = [] } = $props();

    let showing = $state(100);
    let visible = $derived(items.slice(0, showing));
</script>

<div
    id="grid"
    class="grid grid-cols-1 min-[300px]:grid-cols-2 min-[600px]:grid-cols-[repeat(auto-fill,minmax(min(175px,calc((100%_-_2rem)/3)),1fr))] gap-4"
>
    {#if !items.length}
        <div class="col-span-full text-center py-20 text-sub">
            {window.wb.t("tag.noData")}
        </div>
    {:else}
        {#each visible as s}
            <PosterCard item={s} showSubtitle={false} />
        {/each}
    {/if}
</div>

<div id="pager" class="mt-6 text-center">
    {#if items.length <= 100}
        <span
            class="block mb-2 md:inline md:mb-0 text-xs leading-[1.6] text-sub"
        >
            {window.wb.t("tag.total", { count: items.length })}
        </span>
    {:else}
        <span
            class="block mb-2 md:inline md:mb-0 text-xs leading-[1.6] text-sub"
        >
            {window.wb.t("tag.showing", {
                shown: visible.length,
                total: items.length
            })}
        </span>
        {#if visible.length < items.length}
            <button
                type="button"
                onclick={() => (showing += 100)}
                class="md:ml-3 px-3 py-2.5 md:py-1 rounded-control border border-bord bg-transparent text-sub text-xs cursor-pointer hover:bg-active hover:text-text"
            >
                {window.wb.t("common.showMore")}
            </button>
            <button
                type="button"
                onclick={() => (showing = items.length)}
                class="md:ml-2 px-3 py-2.5 md:py-1 rounded-control border border-bord bg-transparent text-sub text-xs cursor-pointer hover:bg-active hover:text-text"
            >
                {window.wb.t("common.showAll")}
            </button>
        {/if}
    {/if}
</div>
