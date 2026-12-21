<script>
    let { text = "", outer = "mb-3", extra = "", label = "" } = $props();
</script>

<div class="wb-section-title {outer}">
    <span class="wb-section-bar" aria-hidden="true"></span>
    <span class="wb-section-title-label {label}">{text}</span>
    {@html extra}
</div>
