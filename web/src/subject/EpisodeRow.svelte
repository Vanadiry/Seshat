<script>
    import EpisodeLabel from "./EpisodeLabel.svelte";
    import { episodeLabel } from "./episodes.js";

    let { ep } = $props();

    let title = $derived(window.primaryName(ep.name || "", ep.name_cn || ""));
    let sub = $derived(window.subName(ep.name || "", ep.name_cn || ""));
    let meta = $derived.by(() => {
        const parts = [];
        if (ep.airdate) {
            parts.push(window.wb.t("subject.airDate", { date: ep.airdate }));
        }
        if (ep.duration) {
            parts.push(
                window.wb.t("subject.duration", { duration: ep.duration })
            );
        }
        return parts.join("，");
    });

    function epDesc(e) {
        if (!e.desc) return "";
        return window
            .linkifyURL(window.linkifyPerson(e.desc))
            .replace(/\r\n|\n|\\n|\\r\\n/g, "<br>");
    }
</script>

<div class="border-t border-bord-light py-3 flex gap-2">
    <EpisodeLabel type={ep.type || 0} label={episodeLabel(ep)} />
    <div class="flex-1 min-w-0">
        <div class="wb-card-title">{title}</div>
        {#if sub}
            <div class="wb-card-subtitle">{sub}</div>
        {/if}
        {#if meta}
            <div class="wb-card-detail">{meta}</div>
        {/if}
        {#if ep.desc}
            <div class="wb-card-detail select-text">
                {@html epDesc(ep)}
            </div>
        {/if}
    </div>
</div>
