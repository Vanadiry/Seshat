<script>
    let {
        text = "",
        onMore = null,
        onAll = null,
        moreLabel = "",
        allLabel = "",
        id = undefined,
        class: className = "mt-6"
    } = $props();
</script>

<div
    {id}
    class="{className} flex flex-col items-center gap-2 text-center md:flex-row md:justify-center"
>
    {#if text}
        <span class="text-xs leading-[1.6] text-sub">{text}</span>
    {/if}
    {#if onMore || onAll}
        <span class="flex items-center gap-2">
            {#if onMore}
                <button
                    type="button"
                    onclick={onMore}
                    class="wb-btn wb-btn-outline wb-btn-xs"
                    style="--wb-control-bg:transparent"
                >
                    {moreLabel || window.wb.t("common.showMore")}
                </button>
            {/if}
            {#if onAll}
                <button
                    type="button"
                    onclick={onAll}
                    class="wb-btn wb-btn-outline wb-btn-xs"
                    style="--wb-control-bg:transparent"
                >
                    {allLabel || window.wb.t("common.showAll")}
                </button>
            {/if}
        </span>
    {/if}
</div>
