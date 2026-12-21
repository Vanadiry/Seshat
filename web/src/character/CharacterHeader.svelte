<script>
    import { characterState } from "./state.js";

    let state = $derived($characterState);
    let infoOpen = $state(false);
    let infoMounted = $state(false);
    let infoClosing = $state(false);
    let infoTimer = 0;

    const MENU_ID = "detail-name";

    function setInfoOpen(open) {
        clearTimeout(infoTimer);
        if (open) {
            infoClosing = false;
            infoMounted = true;
            infoOpen = true;
            window.dispatchEvent(
                new CustomEvent("seshat-menu", { detail: MENU_ID })
            );
            return;
        }
        if (!infoMounted) return;
        infoOpen = false;
        infoClosing = true;
        infoTimer = setTimeout(function () {
            infoClosing = false;
            infoMounted = false;
        }, 120);
    }

    $effect(() => {
        var onOther = function (e) {
            if (e.detail !== MENU_ID) setInfoOpen(false);
        };
        window.addEventListener("seshat-menu", onOther);
        return function () {
            window.removeEventListener("seshat-menu", onOther);
        };
    });

    function sub() {
        return window.subName(state.character.name, state.cn);
    }

    function toggleInfo(e) {
        e.stopPropagation();
        setInfoOpen(!infoOpen);
    }

    $effect(() => {
        if (!infoOpen) return;
        var close = function (e) {
            var t = e.target;
            if (t instanceof Element && t.closest("#detail-name-btn")) return;
            if (t instanceof Element && t.closest("#detail-info")) return;
            setInfoOpen(false);
        };
        var onResize = function () {
            if (window.innerWidth >= 800) setInfoOpen(false);
        };
        var onKey = function (e) {
            if (e.key === "Escape") setInfoOpen(false);
        };
        document.addEventListener("click", close);
        window.addEventListener("resize", onResize);
        document.addEventListener("keydown", onKey);
        return function () {
            document.removeEventListener("click", close);
            window.removeEventListener("resize", onResize);
            document.removeEventListener("keydown", onKey);
        };
    });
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
                class="md:hidden flex items-center gap-1 min-w-0 max-w-full px-0 py-1 border-0 bg-transparent text-text cursor-pointer"
                aria-expanded={infoOpen}
                aria-controls="detail-info"
            >
                <span class="truncate text-xl font-bold">
                    {window.primaryName(state.character.name, state.cn)}
                </span>
                <img
                    src="/assets/svg/chevron-down.svg"
                    alt=""
                    draggable="false"
                    class="w-3.5 h-3.5 shrink-0 transition-transform icon-svg-muted"
                    style="transform:{infoOpen ? 'rotate(180deg)' : ''}"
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

        {#if infoMounted}
            <div
                id="detail-info"
                class="md:hidden absolute left-0 right-0 top-full z-50 px-4 pt-1 {infoClosing
                    ? 'nav-menu-closing'
                    : 'nav-menu-open'}"
            >
                <div
                    class="bg-surface-raised border border-bord rounded-card shadow-overlay px-3 py-2 text-xs"
                >
                    {#if sub()}
                        <div class="flex gap-2">
                            <span class="text-sub shrink-0">
                                {window.PREFER_LANG === "chinese"
                                    ? window.wb.t("common.originalName")
                                    : window.wb.t("common.chineseName")}
                            </span>
                            <span class="select-text break-all">{sub()}</span>
                        </div>
                    {/if}
                    <div class="flex gap-2 mt-1">
                        <span class="text-sub shrink-0">ID</span>
                        <span class="select-text">{state.character.id}</span>
                    </div>
                </div>
            </div>
        {/if}
    </div>
{/if}
