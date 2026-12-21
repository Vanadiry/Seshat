<script>
    import PosterCard from "../lib/PosterCard.svelte";
    import Pager from "../lib/Pager.svelte";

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
            {window.wb.t("common.noData")}
        </div>
    {:else}
        {#each visible as s}
            <PosterCard item={s} showSubtitle={false} />
        {/each}
    {/if}
</div>

<Pager
    id="pager"
    text={items.length <= 100
        ? window.wb.t("tag.total", { count: items.length })
        : window.wb.t("tag.showing", {
              shown: visible.length,
              total: items.length
          })}
    onMore={items.length > 100 && visible.length < items.length
        ? () => (showing += 100)
        : null}
    onAll={items.length > 100 && visible.length < items.length
        ? () => (showing = items.length)
        : null}
/>
