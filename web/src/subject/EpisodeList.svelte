<script>
    import SectionTitle from "./SectionTitle.svelte";
    import EpisodeRow from "./EpisodeRow.svelte";
    import { mainEpisodes, specialEpisodes } from "./episodes.js";

    let { eps = [] } = $props();

    let main = $derived(mainEpisodes(eps));
    let sp = $derived(specialEpisodes(eps));

    function epPairs(list) {
        var out = [];
        for (var i = 0; i < list.length; i += 2) {
            out.push([list[i], list[i + 1] || null]);
        }
        return out;
    }
</script>

<div class="select-text fade-in">
    {#if !eps.length}
        <div class="text-center py-10 text-sub">
            {window.wb.t("subject.noEpisodes")}
        </div>
    {:else}
        {#if main.length}
            <div class="mb-6">
                <SectionTitle
                    text={window.wb.t("subject.mainEpisodes", {
                        count: main.length
                    })}
                    outer="mb-3"
                />
                {#each epPairs(main) as pair}
                    <div class="flex flex-col md:flex-row md:gap-4">
                        <div class="flex-1 min-w-0">
                            <EpisodeRow ep={pair[0]} />
                        </div>
                        <div class="flex-1 min-w-0">
                            {#if pair[1]}<EpisodeRow ep={pair[1]} />{/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}

        {#if sp.length}
            <div class="mb-6">
                <SectionTitle
                    text={window.wb.t("subject.spEpisodes", {
                        count: sp.length
                    })}
                    outer="mb-3"
                />
                {#each epPairs(sp) as pair}
                    <div class="flex flex-col md:flex-row md:gap-4">
                        <div class="flex-1 min-w-0">
                            <EpisodeRow ep={pair[0]} />
                        </div>
                        <div class="flex-1 min-w-0">
                            {#if pair[1]}<EpisodeRow ep={pair[1]} />{/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    {/if}
</div>
