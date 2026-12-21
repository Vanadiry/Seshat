<script>
    import { BADGE_TONES } from "./badge.js";

    let {
        text = "",
        tone = "primary",
        className = "",
        id = undefined,
        title = undefined
    } = $props();

    let toneClass = $derived(BADGE_TONES[tone] || BADGE_TONES.primary);
</script>

{#if text}
    <span
        {id}
        {title}
        class="inline-flex items-center px-1.5 py-px rounded text-[11px] leading-4 font-semibold shrink-0 {toneClass} {className}"
    >
        {text}
    </span>
{/if}
