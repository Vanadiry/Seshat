<script>
    let items = $state([]);
    let loading = $state(true);
    let blocked = $state(false);
    let error = $state("");
    let showing = $state(200);

    let visible = $derived(items.slice(0, showing));

    async function load() {
        try {
            if (!(await window.requireFeature("tags"))) {
                blocked = true;
                loading = false;
                return;
            }
            const res = await window.apiFor("tags", "/v0/tags");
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
{:else if blocked}
    <div></div>
{:else if error}
    <div class="text-center py-20 text-sub">
        {window.wb.t("common.renderError", { detail: error })}
    </div>
{:else if !items.length}
    <span class="text-sub text-sm">{window.wb.t("lists.noTags")}</span>
{:else}
    <div class="fade-in">
        <div id="tags" class="flex flex-wrap gap-2">
            {#each visible as t}
                <a
                    href={"/tag?tag=" + encodeURIComponent(t.name)}
                    class="no-underline bg-surface border border-bord rounded-control px-3 py-2 md:py-1.5 text-sm hover:border-pink hover:-translate-y-0.5 transition-all"
                >
                    <span class="text-text">{t.name}</span><small
                        class="text-sub ml-1.5"
                    >
                        {t.count}
                    </small>
                </a>
            {/each}
        </div>
        <div id="pager" class="mt-6 text-center">
            {#if items.length <= 200}
                <span class="block mb-2 md:inline md:mb-0 text-xs text-sub">
                    {window.wb.t("lists.tagsTotal", { count: items.length })}
                </span>
            {:else}
                <span class="block mb-2 md:inline md:mb-0 text-xs text-sub">
                    {window.wb.t("lists.tagsShowing", {
                        shown: visible.length,
                        total: items.length
                    })}
                </span>
                {#if visible.length < items.length}
                    <button
                        type="button"
                        onclick={() => (showing += 200)}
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
    </div>
{/if}
