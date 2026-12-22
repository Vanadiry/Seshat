<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import KVBox from "../lib/KVBox.svelte";
    import CreditList from "./CreditList.svelte";
    import RatingCard from "../lib/RatingCard.svelte";
    import Badge from "../lib/Badge.svelte";
    import PhotoAlbum from "../lib/PhotoAlbum.svelte";
    import { imgFallback } from "../lib/img.js";

    let {
        person = {},
        cn = "",
        infoItems = [],
        characters = [],
        subjects = []
    } = $props();

    let career = $derived.by(() => {
        var value = person.career;
        if (typeof value === "string") {
            try {
                value = JSON.parse(value);
            } catch (_) {
                value = [];
            }
        }
        return Array.isArray(value) ? value : [];
    });

    let hasLeft = $derived(career.length > 0 || !!person.summary);
    let hasCollects = $derived(!!(person.stat && person.stat.collects));

    let posterSrc = $derived(window.img("person", person.id, "large"));

    function careerLabel(value) {
        var raw = String(value || "");
        if (!raw) return "";
        var key = "enum.career" + raw.charAt(0).toUpperCase() + raw.slice(1);
        var label = window.wb.t(key);
        return label === key ? raw : label;
    }
</script>

{#snippet leftBlock()}
    {#if career.length}
        <SectionTitle text={window.wb.t("common.occupation")} />
        <div class="flex flex-wrap gap-1.5">
            {#each career as c}
                <Badge text={careerLabel(c)} tone="pink" />
            {/each}
        </div>
    {/if}
    {#if person.summary}
        <div class={career.length ? "mt-4" : ""}>
            <SectionTitle text={window.wb.t("common.profile")} />
            <p class="select-text text-[14px] leading-relaxed text-sub">
                {@html window.formatSummary(window.escapeHtml(person.summary))}
            </p>
        </div>
    {/if}
{/snippet}

{#snippet collectionGroup()}
    <div class="flex flex-col items-center">
        <div class="text-xs text-sub text-center">
            {window.wb.t("common.collection")}
        </div>
        <div class="flex items-baseline justify-center">
            <span class="text-2xl font-bold">
                {person.stat.collects}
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
            {@attach imgFallback({
                kind: "person",
                id: person.id,
                size: "large"
            })}
            class="mx-auto w-auto max-w-[220px] max-h-[45vh] rounded-card cursor-pointer object-contain md:mx-0 md:w-full md:max-w-none md:max-h-none"
            tabindex="0"
            role="button"
            aria-label={window.wb.t("common.viewImage")}
            onkeydown={(e) => window.clickKeyNav(e)}
            onclick={() => window.showLightbox(posterSrc)}
        />
        <KVBox items={infoItems} />
    </div>

    <div class="flex-1 min-w-0 flex flex-col gap-5">
        {#if hasLeft || hasCollects}
            <div class="flex flex-col md:flex-row gap-4">
                {#if hasLeft}
                    <div class="flex-1 min-w-0">
                        {@render leftBlock()}
                    </div>
                {/if}
                {#if hasCollects}
                    <RatingCard groups={[collectionGroup]} />
                {/if}
            </div>
        {/if}

        <PhotoAlbum kind="persons" id={person.id} />

        <CreditList
            items={characters}
            title={window.wb.t("common.roles")}
            kind="chars"
            id={person.id}
        />
        <CreditList
            items={subjects}
            title={window.wb.t("common.credits")}
            kind="subjects"
            id={person.id}
        />
    </div>
</div>
