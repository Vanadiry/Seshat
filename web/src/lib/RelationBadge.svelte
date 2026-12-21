<script>
    let { text = "" } = $props();
</script>

{#if text}
    <span
        class="bg-pink-solid text-white px-1.5 py-px rounded-chip text-xs font-semibold shrink-0"
    >
        {text}
    </span>
{/if}
