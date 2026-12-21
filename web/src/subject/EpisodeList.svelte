<script>
    let { eps = [] } = $props();

    let main = $derived(
        eps
            .filter((e) => (e.type || 0) === 0)
            .sort((a, b) => (a.sort || 0) - (b.sort || 0))
    );
    let sp = $derived(
        eps
            .filter((e) => (e.type || 0) !== 0)
            .sort((a, b) => {
                var ta = a.type || 0,
                    tb = b.type || 0;
                if (ta !== tb) return ta - tb;
                return (a.sort || 0) - (b.sort || 0);
            })
    );

    function epLabel(e) {
        if ((e.type || 0) === 0) {
            return String(Math.floor(e.sort || e.ep || 0)).padStart(2, "0");
        }
        if (!(e.type >= 0 && e.type <= 6)) return "";
        var key = "enum.ep" + e.type;
        var label = window.wb.t(key);
        return label === key ? "" : label;
    }

    function epDesc(e) {
        if (!e.desc) return "";
        return window
            .linkifyPerson(e.desc)
            .replace(/\r\n|\n|\\n|\\r\\n/g, "<br>");
    }

    function epPairs(list) {
        var out = [];
        for (var i = 0; i < list.length; i += 2) {
            out.push([list[i], list[i + 1] || null]);
        }
        return out;
    }
</script>

{#snippet card(e)}
    <div class="border-t border-bord-light py-3 flex gap-2">
        <span class="text-pink text-sm font-bold w-8 shrink-0">
            {epLabel(e)}
        </span>
        <div class="flex-1 min-w-0">
            <div class="font-semibold text-[14px]">
                {window.primaryName(e.name || "", e.name_cn || "")}
            </div>
            {#if window.subName(e.name || "", e.name_cn || "")}
                <div class="text-xs text-sub">
                    {window.subName(e.name || "", e.name_cn || "")}
                </div>
            {/if}
            <div class="text-xs text-sub mt-1">
                {e.airdate
                    ? window.wb.t("subject.airDate", { date: e.airdate })
                    : ""}{e.airdate && e.duration ? "，" : ""}{e.duration
                    ? window.wb.t("subject.duration", { duration: e.duration })
                    : ""}
            </div>
            {#if e.desc}
                <div class="text-[13px] text-sub mt-1 leading-relaxed">
                    {@html epDesc(e)}
                </div>
            {/if}
        </div>
    </div>
{/snippet}

<div class="select-text fade-in">
    {#if !eps.length}
        <div class="text-center py-10 text-sub">
            {window.wb.t("subject.noEpisodes")}
        </div>
    {:else}
        {#if main.length}
            <div class="mb-6">
                <div class="text-sm text-sub font-semibold mb-3">
                    {window.wb.t("subject.mainEpisodes", {
                        count: main.length
                    })}
                </div>
                {#each epPairs(main) as pair}
                    <div class="flex flex-col md:flex-row md:gap-4">
                        <div class="flex-1 min-w-0">
                            {@render card(pair[0])}
                        </div>
                        <div class="flex-1 min-w-0">
                            {#if pair[1]}{@render card(pair[1])}{/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}

        {#if sp.length}
            <div class="mb-6">
                <div class="text-sm text-sub font-semibold mb-3">
                    {window.wb.t("subject.spEpisodes", { count: sp.length })}
                </div>
                {#each epPairs(sp) as pair}
                    <div class="flex flex-col md:flex-row md:gap-4">
                        <div class="flex-1 min-w-0">
                            {@render card(pair[0])}
                        </div>
                        <div class="flex-1 min-w-0">
                            {#if pair[1]}{@render card(pair[1])}{/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    {/if}
</div>
