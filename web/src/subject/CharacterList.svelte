<script>
    import { imgFallback } from "../lib/img.js";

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

    function charInfo(c) {
        var out = [];
        if (c.gender)
            out.push(window.wb.t("subject.gender", { value: c.gender }));
        if (c.infobox) {
            try {
                var info = JSON.parse(c.infobox);
                for (var i = 0; i < info.length; i++) {
                    if (info[i].key === "生日" || info[i].key === "身高") {
                        out.push(info[i].value);
                    }
                }
            } catch (_) {}
        }
        return out;
    }

    function selectFilter(rel) {
        filter = rel;
    }
</script>

{#snippet card(c)}
    <div
        class="card-hover-group border-t border-bord-light"
        style="height:128px"
    >
        <div class="flex items-center gap-3 h-full">
            <a
                href={"/character?id=" + c.id}
                aria-label={c.name}
                class="card-hover-link shrink-0 rounded overflow-hidden bg-surface"
                style="width:80px;aspect-ratio:1/1.414"
            >
                <img
                    alt=""
                    src={window.img("character", c.id, "small")}
                    use:imgFallback={{
                        kind: "character",
                        id: c.id,
                        size: "small"
                    }}
                    class="w-full h-full rounded object-cover object-top bg-surface"
                />
            </a>
            <div class="flex-1 min-w-0 py-2 ml-1">
                <a
                    href={"/character?id=" + c.id}
                    class="card-hover-link card-hover-name font-semibold text-[14px] text-text inline-block max-w-full truncate no-underline transition-colors"
                >
                    {c.name}
                </a>
                <div
                    class="flex flex-wrap items-center gap-x-2 gap-y-0.5 mt-0.5"
                >
                    <span
                        class="bg-pink-solid text-white px-1.5 py-px rounded text-[11px] font-semibold"
                    >
                        {c.relation}
                    </span>
                    {#each charInfo(c) as text}
                        <span class="text-[12px] text-sub">{text}</span>
                    {/each}
                </div>
                {#if c.actors && c.actors.length}
                    <div
                        class="flex gap-3 overflow-x-auto mt-2 thin-scroll"
                        style="max-width:100%"
                    >
                        {#each c.actors as a}
                            <div
                                tabindex="0"
                                role="link"
                                data-href={"/person?id=" + a.id}
                                onkeydown={(e) => window.cardKeyNav(e)}
                                class="group flex items-center gap-2 cursor-pointer shrink-0"
                                onclick={(e) => {
                                    e.stopPropagation();
                                    location.href = "/person?id=" + a.id;
                                }}
                            >
                                <img
                                    alt=""
                                    src={window.img("person", a.id, "grid")}
                                    use:imgFallback={{
                                        kind: "person",
                                        id: a.id,
                                        size: "grid"
                                    }}
                                    class="w-8 h-8 rounded-control object-cover bg-surface shrink-0"
                                />
                                <div class="shrink-0">
                                    <div
                                        class="text-[13px] font-semibold transition-colors group-hover:text-pink"
                                    >
                                        {a.name}
                                    </div>
                                    <div class="text-[11px] text-sub">CV</div>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
        </div>
    </div>
{/snippet}

<div class="select-text fade-in">
    {#if !chars.length}
        <div class="text-center py-10 text-sub">
            {window.wb.t("subject.noCharacters")}
        </div>
    {:else}
        <div class="flex flex-wrap gap-1.5 mb-3">
            <span
                tabindex="0"
                role="button"
                onkeydown={(e) => window.clickKeyNav(e)}
                onclick={() => selectFilter("all")}
                class="px-3 py-2.5 md:py-1 rounded-pill text-xs cursor-pointer {filter ===
                'all'
                    ? 'bg-pink-solid text-white'
                    : 'bg-surface-alt text-sub hover:text-text'}"
            >
                {window.wb.t("subject.allCharacters", { count: chars.length })}
            </span>
            {#each relKeys as rel}
                <span
                    tabindex="0"
                    role="button"
                    onkeydown={(e) => window.clickKeyNav(e)}
                    onclick={() => selectFilter(rel)}
                    class="px-3 py-2.5 md:py-1 rounded-pill text-xs cursor-pointer {filter ===
                    rel
                        ? 'bg-pink-solid text-white'
                        : 'bg-surface-alt text-sub hover:text-text'}"
                >
                    {rel} ({relCounts[rel]})
                </span>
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
                    <div class="flex-1 min-w-0">{@render card(pair[0])}</div>
                    <div class="flex-1 min-w-0">
                        {#if pair[1]}{@render card(pair[1])}{/if}
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>
