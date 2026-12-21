<script>
    import { epTypeMeta } from "./episodeTypes.js";

    let { type = 0, label = "" } = $props();

    let meta = $derived(epTypeMeta(type));
</script>

<span
    class="wb-section-title w-8 h-8 shrink-0 cursor-default"
    style="--wb-section-bar-width:1px;--wb-section-bar-height:28px;--wb-section-bar-color:{meta.color};--wb-section-title-color:{meta.color};--wb-section-title-size:{meta.size};--wb-section-title-gap:{meta.gap}"
>
    <span class="wb-section-bar" aria-hidden="true"></span>
    <span class="wb-section-title-label">{label}</span>
</span>
