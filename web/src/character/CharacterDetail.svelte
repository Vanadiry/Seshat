<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import KVBox from "../lib/KVBox.svelte";
    import AppearanceList from "./AppearanceList.svelte";
    import RatingCard from "../lib/RatingCard.svelte";
    import PhotoAlbum from "../lib/PhotoAlbum.svelte";
    import { imgFallback } from "../lib/img.js";

    let {
        character = {},
        cn = "",
        infoItems = [],
        appearances = []
    } = $props();

    let posterSrc = $derived(window.img("character", character.id, "large"));

    let remoteExtra = $derived(
        window.isRemote("/v0/characters/" + character.id)
            ? window.globeIcon("w-4 h-4")
            : ""
    );
</script>

{#snippet collectionGroup()}
    <div class="flex flex-col items-center">
        <div class="text-xs text-sub text-center">
            {window.wb.t("character.collection")}
        </div>
        <div class="flex items-baseline justify-center">
            <span class="text-2xl font-bold">
                {character.stat.collects}
            </span>
            <span class="text-xs text-sub ml-1">
                {window.wb.t("common.peopleCount")}
            </span>
        </div>
    </div>
{/snippet}

<div class="fade-in flex flex-col md:flex-row gap-6">
    <div class="w-full md:w-[260px] shrink-0">
        <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
        <img
            alt=""
            src={posterSrc}
            use:imgFallback={{
                kind: "character",
                id: character.id,
                size: "large"
            }}
            class="mx-auto w-auto max-w-[220px] max-h-[45vh] rounded-card cursor-pointer object-contain md:mx-0 md:w-full md:max-w-none md:max-h-none"
            tabindex="0"
            role="button"
            aria-label={window.wb.t("character.viewImage")}
            onkeydown={(e) => window.clickKeyNav(e)}
            onclick={() => window.showLightbox(posterSrc)}
        />
        <KVBox items={infoItems} />
    </div>

    <div class="flex-1 min-w-0 flex flex-col gap-5">
        {#if character.summary || (character.stat && character.stat.collects)}
            <div class="flex flex-col md:flex-row gap-4">
                <div class="flex-1 min-w-0">
                    {#if character.summary}
                        <SectionTitle text={window.wb.t("character.profile")} />
                        <p
                            class="select-text text-[14px] leading-relaxed text-sub"
                        >
                            {@html window.formatSummary(
                                window.escapeHtml(character.summary)
                            )}
                        </p>
                    {/if}
                </div>
                {#if character.stat && character.stat.collects}
                    <RatingCard groups={[collectionGroup]} />
                {/if}
            </div>
        {/if}

        {#if character.actors && character.actors.length}
            <div>
                <SectionTitle
                    text={window.wb.t("character.voiceActor")}
                    extra={remoteExtra}
                />
                <div class="flex flex-wrap gap-2">
                    {#each character.actors as a}
                        <a
                            href={"/person?id=" + a.id}
                            class="wb-btn wb-btn-xs wb-hover-border no-underline"
                            style="border-radius:var(--radius-pill)"
                        >
                            {a.name}
                        </a>
                    {/each}
                </div>
            </div>
        {/if}

        <PhotoAlbum kind="characters" id={character.id} />

        <AppearanceList items={appearances} id={character.id} />
    </div>
</div>
