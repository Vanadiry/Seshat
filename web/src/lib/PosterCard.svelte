<script>
    import { imgFallback } from "./img.js";

    let { item, showSubtitle = true } = $props();

    let scoreText = $derived.by(() => {
        if (item._my || item.score) {
            if (item._my && item.score) {
                return (
                    window.wb.t("home.scoreLabel") +
                    " " +
                    item.score.toFixed(1) +
                    "｜" +
                    item._my
                );
            }
            if (item._my) {
                return window.wb.t("home.scoreLabel") + " " + item._my;
            }
            return window.wb.t("home.scoreLabel") + " " + item.score.toFixed(1);
        }
        if (item.rating && item.rating.score) {
            return (
                window.wb.t("home.scoreLabel") +
                " " +
                item.rating.score.toFixed(1)
            );
        }
        return "";
    });

    let scoreTitle = $derived(
        item._my && item.score
            ? window.wb.t("home.comboTitle")
            : item._my
              ? window.wb.t("home.myTitle")
              : window.wb.t("home.communityTitle")
    );
</script>

<a
    href={"/subject?id=" + item.id}
    class="fade-in block no-underline bg-surface rounded-card overflow-hidden cursor-pointer border border-bord wb-hover-lift wb-hover-border"
>
    <div class="relative">
        <img
            alt=""
            src={window.img("subject", item.id, "small")}
            loading="lazy"
            use:imgFallback={{
                kind: "subject",
                id: item.id,
                size: "small"
            }}
            class="w-full object-cover bg-surface"
            style="aspect-ratio:1/1.414"
        />
        {#if item._elo || item._coll}
            <div class="absolute top-1 right-1 flex flex-col items-end gap-0.5">
                {#if item._elo}
                    <span
                        class="bg-elo-bg text-elo-text px-1.5 py-px rounded text-[10px] font-semibold"
                    >
                        ELO {item._elo}
                    </span>
                {/if}
                {#if item._coll}
                    {@html window.collBadge(item._coll)}
                {/if}
            </div>
        {/if}
    </div>
    <div class="p-2.5">
        <div class="text-sm font-semibold truncate">
            {window.primaryName(item.name, item.name_cn)}
        </div>
        {#if showSubtitle}
            <div
                class="text-xs text-sub truncate mt-0.5 {window.subName(
                    item.name,
                    item.name_cn
                )
                    ? ''
                    : 'invisible'}"
            >
                {window.subName(item.name, item.name_cn) || " "}
            </div>
        {/if}
        <div class="text-xs text-sub mt-1 flex gap-1.5 items-center truncate">
            {#if scoreText}
                <span
                    class="bg-pink-solid text-white px-1.5 py-px rounded-chip text-[12px] font-bold shrink-0"
                    title={scoreTitle}
                >
                    {scoreText}
                </span>
            {/if}
            {#if item.platform}
                <span
                    class="bg-pink-bg text-pink px-1.5 py-px rounded-chip text-[12px] shrink-0"
                >
                    {item.platform}
                </span>
            {/if}
            {#if item.date}
                <span class="text-sub text-[12px] shrink-0">
                    {item.date.slice(0, 4)}
                </span>
            {/if}
        </div>
    </div>
</a>
