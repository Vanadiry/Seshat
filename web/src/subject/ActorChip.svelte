<script>
    import { imgFallback } from "../lib/img.js";

    let { actor } = $props();
</script>

<div
    tabindex="0"
    role="link"
    data-href={"/person?id=" + actor.id}
    onkeydown={(e) => window.cardKeyNav(e)}
    onclick={(e) => {
        e.stopPropagation();
        location.href = "/person?id=" + actor.id;
    }}
    class="actor-chip group/actor flex items-center gap-2 cursor-pointer shrink-0 rounded-control"
>
    <span class="wb-card-media shrink-0" style="--wb-card-media-size:32px">
        <img
            alt=""
            src={window.img("person", actor.id, "grid")}
            use:imgFallback={{
                kind: "person",
                id: actor.id,
                size: "grid"
            }}
        />
    </span>
    <div class="shrink-0">
        <div
            class="text-[13px] font-semibold transition-colors group-hover/actor:text-pink"
        >
            {actor.name}
        </div>
        <div class="wb-card-subtitle">CV</div>
    </div>
</div>
