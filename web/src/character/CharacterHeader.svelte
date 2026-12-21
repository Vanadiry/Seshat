<script>
    import { characterState } from "./state.js";

    let state = $derived($characterState);
    const MENU_ID = "detail-name";

    function sub() {
        return window.subName(state.character.name, state.cn);
    }

    function tooltipHtml() {
        if (!state.character) return "";
        var rows = [];
        var subName = sub();
        if (subName) {
            var label =
                window.PREFER_LANG === "chinese"
                    ? window.wb.t("common.originalName")
                    : window.wb.t("common.chineseName");
            rows.push(
                '<div class="flex gap-2"><span class="text-sub shrink-0">' +
                    window.escapeHtml(label) +
                    '</span><span class="select-text break-all">' +
                    window.escapeHtml(subName) +
                    "</span></div>"
            );
        }
        rows.push(
            '<div class="flex gap-2' +
                (rows.length ? " mt-1" : "") +
                '"><span class="text-sub shrink-0">ID</span><span class="select-text">' +
                window.escapeHtml(String(state.character.id)) +
                "</span></div>"
        );
        return window.wb.tooltipBody(
            '<div class="detail-info-tooltip">' + rows.join("") + "</div>"
        );
    }

    $effect(() => {
        var onOther = function (e) {
            if (e.detail !== MENU_ID) window.wb.closeTooltip();
        };
        window.addEventListener("seshat-menu", onOther);
        return function () {
            window.removeEventListener("seshat-menu", onOther);
            window.wb.closeTooltip();
        };
    });

    function toggleInfo(e) {
        e.preventDefault();
        e.stopPropagation();
        var html = tooltipHtml();
        if (!html) return;
        window.dispatchEvent(
            new CustomEvent("seshat-menu", { detail: MENU_ID })
        );
        window.wb.pinTooltip({ target: e.currentTarget }, html);
    }
</script>

{#if state.character}
    <div class="relative">
        <div class="wb-topbar-inner">
            <a
                href="/characters"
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
            {#if window.isRemote("/v0/characters/" + state.id)}
                {@html window.globeIcon("w-6 h-6")}
            {/if}
            {#if state.character.nsfw}
                <span
                    class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-warn-bg text-warn shrink-0"
                >
                    NSFW
                </span>
            {/if}

            <!-- 窄屏：名称按钮，点击显示次要名称和 ID -->
            <button
                id="detail-name-btn"
                type="button"
                onclick={toggleInfo}
                class="detail-title-trigger md:hidden flex items-center gap-1 min-w-0 max-w-full px-0 py-1 border-0 bg-transparent text-text cursor-pointer"
            >
                <span class="truncate text-xl font-bold">
                    {window.primaryName(state.character.name, state.cn)}
                </span>
                <img
                    src="/assets/svg/chevron-down.svg"
                    alt=""
                    draggable="false"
                    class="detail-title-chevron w-3.5 h-3.5 shrink-0 transition-transform icon-svg-muted"
                />
            </button>

            <span
                class="hidden md:inline select-text text-xl font-bold truncate"
            >
                {window.primaryName(state.character.name, state.cn)}
            </span>
            {#if sub()}
                <span
                    class="select-text text-sm text-sub truncate hidden md:inline"
                >
                    {sub()}
                </span>
            {/if}
            <span
                class="hidden md:inline select-text text-xs text-sub ml-auto shrink-0"
            >
                ID: {state.character.id}
            </span>
        </div>
    </div>
{/if}
