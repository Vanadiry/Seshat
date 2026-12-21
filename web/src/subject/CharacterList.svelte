<script>
    import CharacterCard from "./CharacterCard.svelte";

    let { chars = [] } = $props();

    let filter = $state("all");

    let relCounts = $derived.by(() => {
        var counts = {};
        for (var i = 0; i < chars.length; i++) {
            var rel = chars[i].relation || window.wb.t("character.other");
            counts[rel] = (counts[rel] || 0) + 1;
        }
        return counts;
    });

    let relKeys = $derived(Object.keys(relCounts));

    let visible = $derived(
        filter === "all"
            ? chars
            : chars.filter(
                  (c) =>
                      (c.relation || window.wb.t("character.other")) === filter
              )
    );

    function pairs(list) {
        var out = [];
        for (var i = 0; i < list.length; i += 2) {
            out.push([list[i], list[i + 1] || null]);
        }
        return out;
    }

    function selectFilter(rel) {
        filter = rel;
    }
</script>

<div class="select-text fade-in">
    {#if !chars.length}
        <div class="text-center py-10 text-sub">
            {window.wb.t("subject.noCharacters")}
        </div>
    {:else}
        <div class="flex flex-wrap gap-1.5 mb-3">
            <button
                type="button"
                onclick={() => selectFilter("all")}
                class="wb-btn wb-btn-xs {filter === 'all'
                    ? 'wb-btn-primary'
                    : ''}"
                style="border-radius:var(--radius-pill)"
            >
                {window.wb.t("subject.allCharacters", { count: chars.length })}
            </button>
            {#each relKeys as rel}
                <button
                    type="button"
                    onclick={() => selectFilter(rel)}
                    class="wb-btn wb-btn-xs {filter === rel
                        ? 'wb-btn-primary'
                        : ''}"
                    style="border-radius:var(--radius-pill)"
                >
                    {rel} ({relCounts[rel]})
                </button>
            {/each}
        </div>
        <div id="char-list">
            {#if !visible.length}
                <div class="text-center py-10 text-sub">
                    {window.wb.t("subject.noMatchingCharacters")}
                </div>
            {/if}
            {#each pairs(visible) as pair}
                <div class="flex flex-col md:flex-row md:gap-4">
                    <div class="flex-1 min-w-0">
                        <CharacterCard c={pair[0]} />
                    </div>
                    <div class="flex-1 min-w-0">
                        {#if pair[1]}<CharacterCard c={pair[1]} />{/if}
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>
