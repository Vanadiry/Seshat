<script>
    import { epTypeMeta } from "./episodeTypes.js";

    let { type = 0, label = "" } = $props();

    let color = $derived(
        type === 0 ? "var(--wb-primary)" : epTypeMeta(type).color
    );
</script>

<span class="w-8 shrink-0 text-sm font-bold" style="color:{color}">
    {label}
</span>
