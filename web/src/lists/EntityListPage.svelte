<script>
    import { imgFallback } from "../lib/img.js";

    let { kind = "character", unit = window.wb.t("lists.characterUnit") } =
        $props();

    let items = $state([]);
    let loading = $state(true);
    let error = $state("");
    let showing = $state(100);

    let visible = $derived(items.slice(0, showing));
    let path = $derived(kind === "person" ? "/person?id=" : "/character?id=");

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
            <a
                href={path + c.id}
                class="fade-in flex items-center gap-3 bg-surface rounded-control overflow-hidden cursor-pointer border border-bord hover:border-pink hover:-translate-y-0.5 transition-all h-[72px] no-underline"
            >
                <img
                    alt=""
                    src={window.img(kind, c.id, "grid")}
                    loading="lazy"
                    use:imgFallback={{
                        kind: kind,
                        id: c.id,
                        size: "grid"
                    }}
                    class="w-[72px] h-[72px] object-cover bg-surface shrink-0"
                />
                <div class="flex-1 min-w-0 pr-3 py-1">
                    <div class="text-sm font-semibold truncate">
                        {window.primaryName(c.name, c.name_cn)}
                    </div>
                    {#if window.subName(c.name, c.name_cn)}
                        <div class="text-xs text-sub truncate mt-0.5">
                            {window.subName(c.name, c.name_cn)}
                        </div>
                    {/if}
                </div>
            </a>
        {/each}
    </div>
    <div id="pager" class="mt-6 text-center">
        {#if items.length <= 100}
            <span
                class="block mb-2 md:inline md:mb-0 text-xs leading-[1.6] text-sub"
            >
                {window.wb.t("lists.characterCount", { count: items.length })}
                {unit}
            </span>
        {:else}
            <span
                class="block mb-2 md:inline md:mb-0 text-xs leading-[1.6] text-sub"
            >
                {window.wb.t("lists.characterShowing", {
                    shown: visible.length,
                    total: items.length
                })}
                {unit}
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
{/if}
