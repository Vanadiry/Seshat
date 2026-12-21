<script>
    import { tagState } from "./state.js";

    let state = $derived($tagState);
</script>

{#if state.tag}
    <div class="wb-topbar-inner">
        <a
            href="/tags"
            onclick={(e) => window.backNav(e)}
            class="wb-btn wb-btn-ghost wb-btn-square"
            style="border-radius: var(--radius-pill); border-color: var(--wb-border-control)"
            title={window.wb.t("common.back")}
            aria-label={window.wb.t("common.back")}
        >
            <span class="w-4 h-4 flex items-center justify-center">
                <img
                    src="/assets/svg/back.svg"
                    alt=""
                    draggable="false"
                    class="w-full h-full icon-svg-muted"
                />
            </span>
        </a>
        <span class="text-xl font-bold truncate">
            {window.wb.t("tag.prefix", { tag: state.tag })}
        </span>
    </div>
{/if}
