<script>
    import SectionTitle from "./SectionTitle.svelte";
    import EpisodeGrid from "./EpisodeGrid.svelte";
    import RatingPanel from "./RatingPanel.svelte";
    import SubjectMiniCard from "./SubjectMiniCard.svelte";
    import { imgFallback } from "../lib/img.js";

    let {
        subject = {},
        infoItems = [],
        myRate = 0,
        myType = "",
        hasColl = false,
        eloInfo = null,
        eps = [],
        mainChars = [],
        rels = []
    } = $props();

    let posterSrc = $derived(window.img("subject", subject.id, "large"));

    let summaryHtml = $derived(
        window.formatSummary(
            window.escapeHtml(subject.summary) ||
                window.wb.t("subject.noSummary")
        )
    );

    let epExtra = $derived(
        (window.isRemote("/v0/episodes?subject_id=" + subject.id)
            ? window.globeIcon("w-4 h-4")
            : "") +
            '<span class="text-xs text-sub">(' +
            eps.length +
            ")</span>"
    );

    let charExtra = $derived(
        (window.isRemote("/v0/subjects/" + subject.id + "/characters")
            ? window.globeIcon("w-4 h-4")
            : "") +
            '<a href="javascript:switchTab(\'chars\')" class="text-pink text-xs ml-auto no-underline">' +
            window.wb.t("subject.moreCharacters") +
            "</a>"
    );

    let relExtra = $derived(
        window.isRemote("/v0/subjects/" + subject.id + "/subjects")
            ? window.globeIcon("w-4 h-4")
            : ""
    );

    let sortedRels = $derived.by(() => {
        var list = (rels || []).slice();
        function priority(relation) {
            if (relation.indexOf("前传") !== -1) return 0;
            if (relation.indexOf("续") !== -1) return 1;
            if (relation.indexOf("番外") !== -1) return 2;
            if (relation.indexOf("书") !== -1) return 3;
            if (relation.indexOf("游戏") !== -1) return 4;
            return 99;
        }
        list.sort(function (a, b) {
            var pa = priority(a.relation || ""),
                pb = priority(b.relation || "");
            if (pa !== pb) return pa - pb;
            var ra = a.relation || "",
                rb = b.relation || "";
            if (ra < rb) return -1;
            if (ra > rb) return 1;
            return 0;
        });
        return list;
    });
</script>

<div class="fade-in flex flex-col md:flex-row gap-6">
    <div class="w-full md:w-[260px] shrink-0">
        <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
        <img
            alt=""
            src={posterSrc}
            use:imgFallback={{ kind: "subject", id: subject.id, size: "large" }}
            class="mx-auto w-auto max-w-[220px] max-h-[45vh] rounded-card cursor-pointer object-contain md:mx-0 md:w-full md:max-w-none md:max-h-none"
            tabindex="0"
            role="button"
            aria-label={window.wb.t("common.viewImage")}
            onkeydown={(e) => window.clickKeyNav(e)}
            onclick={() => window.showLightbox(posterSrc)}
        />
        {#if infoItems.length}
            <div class="mt-3 flex flex-col gap-0.5">
                {#each infoItems as item}
                    <div
                        class="select-text py-1 border-b border-bord-light text-[14px]"
                        class:ml-4={item[2]}
                    >
                        <span class="text-sub">
                            {item[0] ? item[0] + ": " : ""}
                        </span><span>{@html String(item[1])}</span>
                    </div>
                {/each}
            </div>
        {/if}
    </div>

    <div class="flex-1 min-w-0 flex flex-col gap-5">
        <div class="flex flex-col md:flex-row gap-5">
            <div class="flex-1 min-w-0">
                {#if eps.length}
                    <div class="mb-4">
                        <SectionTitle
                            text={window.wb.t("subject.episodes")}
                            outer="mb-2"
                            extra={epExtra}
                        />
                        <EpisodeGrid {eps} />
                    </div>
                {/if}
                <SectionTitle
                    text={window.wb.t("subject.profile")}
                    outer="mb-2"
                />
                <p
                    class="select-text text-[14px] leading-relaxed text-sub mb-4"
                >
                    {@html summaryHtml}
                </p>
                {#if subject.tags && subject.tags.length}
                    <div class="mb-2">
                        <SectionTitle
                            text={window.wb.t("subject.tags")}
                            outer="mb-2"
                        />
                        <div class="flex flex-wrap gap-x-2 gap-y-1">
                            {#each subject.tags.slice(0, 20) as tag}
                                <a
                                    href={"/tag?tag=" +
                                        encodeURIComponent(tag.name)}
                                    class="wb-btn wb-btn-xs wb-hover-border no-underline"
                                    style="border-radius:var(--radius-pill)"
                                >
                                    {tag.name}<small class="text-xs text-sub">
                                        {tag.count}
                                    </small>
                                </a>
                            {/each}
                        </div>
                    </div>
                {/if}
            </div>

            <RatingPanel
                rating={subject.rating}
                {eloInfo}
                {myRate}
                {myType}
                {hasColl}
            />
        </div>

        {#if mainChars.length}
            <div>
                <SectionTitle
                    text={window.wb.t("subject.mainCharacters")}
                    extra={charExtra}
                />
                <div
                    class="-mx-6 px-6 md:mx-0 md:px-0 flex gap-3 overflow-x-auto pb-2 thin-scroll"
                    style="padding-top:4px"
                >
                    {#each mainChars as c}
                        <SubjectMiniCard
                            kind="character"
                            id={c.id}
                            title={window.primaryName(c.name || "", "")}
                            subtitle={c.actors && c.actors.length
                                ? "CV: " + c.actors[0].name
                                : ""}
                            relation={c.relation || ""}
                            aspect="1/1.414"
                            imgClass="object-cover object-top"
                        />
                    {/each}
                </div>
            </div>
        {/if}

        {#if sortedRels.length}
            <div>
                <SectionTitle
                    text={window.wb.t("subject.related")}
                    extra={relExtra}
                />
                <div
                    class="-mx-6 px-6 md:mx-0 md:px-0 flex items-start gap-3 overflow-x-auto pb-2 thin-scroll"
                    style="padding-top:4px"
                >
                    {#each sortedRels as r, i}
                        {#if i > 0 && r.relation !== sortedRels[i - 1].relation}
                            <div
                                class="border-l border-bord self-stretch shrink-0 -mx-1"
                            ></div>
                        {/if}
                        <SubjectMiniCard
                            kind="subject"
                            id={r.id}
                            title={r.name_cn || r.name || "#" + r.id}
                            relation={r.relation || ""}
                            aspect="1/1"
                            lines={3}
                        />
                    {/each}
                </div>
            </div>
        {/if}
    </div>
</div>
