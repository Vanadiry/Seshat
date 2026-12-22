<script>
    import { imgFallback } from "../lib/img.js";
    import Badge from "../lib/Badge.svelte";
    import ActorChip from "./ActorChip.svelte";

    let { c } = $props();

    let href = $derived("/character?id=" + c.id);
    let info = $derived.by(() => {
        var out = [];
        if (c.gender) {
            out.push(window.wb.t("subject.gender", { value: c.gender }));
        }
        if (c.infobox) {
            try {
                var parsed = JSON.parse(c.infobox);
                for (var i = 0; i < parsed.length; i++) {
                    if (parsed[i].key === "生日" || parsed[i].key === "身高") {
                        out.push(parsed[i].value);
                    }
                }
            } catch (_) {}
        }
        return out;
    });
</script>

<div class="border-t border-bord-light" style="height:104px">
    <div class="flex items-center gap-3 h-full">
        <a
            {href}
            aria-label={c.name}
            class="group/img relative shrink-0 rounded-control overflow-hidden bg-surface"
            style="width:80px;aspect-ratio:1/1"
        >
            <img
                alt=""
                src={window.img("character", c.id, "small")}
                {@attach imgFallback({
                    kind: "character",
                    id: c.id,
                    size: "small"
                })}
                class="w-full h-full object-cover object-top bg-surface"
            />
            <span
                aria-hidden="true"
                class="pointer-events-none absolute inset-0 bg-scrim-soft opacity-0 transition-opacity duration-150 group-hover/img:opacity-100 group-focus-visible/img:opacity-100"
            ></span>
        </a>
        <div class="flex-1 min-w-0 py-2 ml-1">
            <div class="flex items-center gap-2 min-w-0">
                <a
                    {href}
                    class="font-semibold text-sm text-text inline-block min-w-0 truncate no-underline transition-colors hover:text-pink focus-visible:text-pink"
                >
                    {c.name}
                </a>
                <Badge text={c.relation} tone="primary" />
            </div>
            {#if info.length}
                <div
                    class="flex flex-wrap items-center gap-x-2 gap-y-0.5 mt-0.5"
                >
                    {#each info as text}
                        <span class="text-xs text-sub">{text}</span>
                    {/each}
                </div>
            {/if}
            {#if c.actors && c.actors.length}
                <div
                    class="flex gap-3 overflow-x-auto mt-2 thin-scroll"
                    style="max-width:100%"
                >
                    {#each c.actors as a}
                        <ActorChip actor={a} />
                    {/each}
                </div>
            {/if}
        </div>
    </div>
</div>
