<script>
    import EntityCard from "./EntityCard.svelte";
    import Pager from "../lib/Pager.svelte";

    let { kind = "character", unit = window.wb.t("lists.characterUnit") } =
        $props();

    let items = $state([]);
    let loading = $state(true);
    let error = $state("");
    let showing = $state(100);

    let visible = $derived(items.slice(0, showing));

    async function load() {
        try {
            const res = await window.apiFor("lists", "/v0/" + kind + "s/list");
            items = res && Array.isArray(res.data) ? res.data : [];
        } catch (e) {
            error = e.message || window.wb.t("common.loadFailed");
        }
        loading = false;
    }

    load();
</script>

{#if loading}
    <div class="text-center py-20 text-sub"><span class="spin"></span></div>
{:else if error}
    <div class="text-center py-20 text-sub">
        {window.wb.t("common.renderError", { detail: error })}
    </div>
{:else if !items.length}
    <div
        class="grid grid-cols-1 min-[450px]:grid-cols-[repeat(auto-fill,minmax(min(220px,calc((100%_-_0.5rem)/2)),1fr))] gap-2"
    >
        <div class="col-span-full text-center py-20 text-sub">
            {window.wb.t("common.noData")}
        </div>
    </div>
{:else}
    <div
        id="grid"
        class="grid grid-cols-1 min-[450px]:grid-cols-[repeat(auto-fill,minmax(min(220px,calc((100%_-_0.5rem)/2)),1fr))] gap-2"
    >
        {#each visible as c}
            <EntityCard item={c} {kind} />
        {/each}
    </div>
    <Pager
        id="pager"
        text={items.length <= 100
            ? window.wb.t("lists.characterCount", { count: items.length }) +
              " " +
              unit
            : window.wb.t("lists.characterShowing", {
                  shown: visible.length,
                  total: items.length
              }) +
              " " +
              unit}
        onMore={items.length > 100 && visible.length < items.length
            ? () => (showing += 100)
            : null}
        onAll={items.length > 100 && visible.length < items.length
            ? () => (showing = items.length)
            : null}
    />
{/if}
