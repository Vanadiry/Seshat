<script>
    import { imgFallback } from "../lib/img.js";

    let { item, kind = "character" } = $props();

    let path = $derived(kind === "person" ? "/person?id=" : "/character?id=");
    let primary = $derived(window.primaryName(item.name, item.name_cn));
    let sub = $derived(window.subName(item.name, item.name_cn));
</script>

<a
    href={path + item.id}
    class="fade-in wb-card wb-card-row wb-card-bordered wb-hover-lift wb-hover-border overflow-hidden no-underline cursor-pointer"
    style="--wb-card-border-color:var(--wb-bord)"
>
    <div class="wb-card-row-content" style="padding:0 0.75rem 0 0">
        <span
            class="wb-card-media"
            style="--wb-card-media-size:72px;border-radius:0"
        >
            <img
                alt=""
                src={window.img(kind, item.id, "grid")}
                loading="lazy"
                {@attach imgFallback({
                    kind: kind,
                    id: item.id,
                    size: "grid"
                })}
            />
        </span>
        <div class="wb-card-main">
            <div class="wb-card-title">{primary}</div>
            {#if sub}
                <div class="wb-card-subtitle mt-0.5">{sub}</div>
            {/if}
        </div>
    </div>
</a>
