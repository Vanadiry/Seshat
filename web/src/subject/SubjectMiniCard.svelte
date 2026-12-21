<script>
    import { imgFallback } from "../lib/img.js";

    let {
        kind = "subject",
        id,
        title = "",
        subtitle = "",
        relation = "",
        aspect = "1/1",
        imgClass = "object-cover",
        lines = 1
    } = $props();

    let href = $derived(
        (kind === "character" ? "/character?id=" : "/subject?id=") + id
    );
</script>

<div
    tabindex="0"
    role="link"
    data-href={href}
    onkeydown={(e) => window.cardKeyNav(e)}
    onclick={() => (location.href = href)}
    class="wb-hover-lift shrink-0 w-[96px] cursor-pointer rounded-control"
>
    <div
        class="relative rounded-control overflow-hidden bg-surface"
        style="aspect-ratio:{aspect}"
    >
        <img
            alt=""
            src={window.img(kind, id, "small")}
            use:imgFallback={{ kind: kind, id: id, size: "small" }}
            class="w-full h-full {imgClass}"
        />
        {#if relation}
            <span
                class="absolute top-1 right-1 bg-black/60 text-white px-1.5 py-0.5 rounded text-[10px] font-semibold"
            >
                {relation}
            </span>
        {/if}
    </div>
    <div class="mt-1.5 px-0.5">
        <div
            class="text-[13px] font-semibold {lines > 1
                ? 'wb-card-clamp'
                : 'truncate'}"
            style={lines > 1 ? "--wb-card-lines:" + lines : ""}
        >
            {title}
        </div>
        {#if subtitle}
            <div class="text-[11px] text-sub truncate">{subtitle}</div>
        {/if}
    </div>
</div>
