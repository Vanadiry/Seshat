<script>
    import { subjectState, switchTab, exportBundle } from "./state.js";
    import { onMount, tick } from "svelte";

    const tabs = [
        ["overview", window.wb.t("subject.tabOverview")],
        ["ep", window.wb.t("subject.tabEpisodes")],
        ["chars", window.wb.t("subject.tabCharacters")],
        ["persons", window.wb.t("subject.tabStaff")]
    ];

    let wideRow = $state(null);
    let wideActions = $state(null);
    let measureName = $state(null);
    let measureSub = $state(null);
    let measurePlatform = $state(null);
    let measurePlatformText = $state(null);
    let measureId = $state(null);
    let hideSub = $state(false);
    let hideId = $state(false);

    const MENU_ID = "detail-name";

    function neededWidth(nextHideSub, nextHideId) {
        var gap = 12;
        var showMenu = nextHideSub || nextHideId;
        var parts = [];
        var nameW = measureName ? measureName.getBoundingClientRect().width : 0;
        parts.push(nameW + (showMenu ? 18 : 0));
        if (!nextHideSub && measureSub) {
            parts.push(measureSub.getBoundingClientRect().width);
        }
        if (measurePlatform) {
            var platformEl =
                !nextHideSub && measureSub
                    ? measurePlatform
                    : measurePlatformText;
            parts.push(
                platformEl ? platformEl.getBoundingClientRect().width : 0
            );
        }
        if (!nextHideId && measureId) {
            parts.push(measureId.getBoundingClientRect().width);
        }
        parts.push(wideActions ? wideActions.getBoundingClientRect().width : 0);
        var total = 0;
        parts.forEach(function (w) {
            total += w;
        });
        return total + gap * (parts.length - 1);
    }

    function updateWideLayout() {
        if (!wideRow || window.innerWidth < 800) {
            hideSub = false;
            hideId = false;
            return;
        }
        var rowW = wideRow.clientWidth;
        var nextHideId = false;
        var nextHideSub = false;
        if (neededWidth(false, false) > rowW) {
            nextHideId = true;
            if (measureSub && neededWidth(false, true) > rowW) {
                nextHideSub = true;
            }
        }
        if (hideId !== nextHideId) hideId = nextHideId;
        if (hideSub !== nextHideSub) hideSub = nextHideSub;
    }

    onMount(function () {
        var onResize = function () {
            tick().then(updateWideLayout);
        };
        window.addEventListener("resize", onResize);
        tick().then(updateWideLayout);
        return function () {
            window.removeEventListener("resize", onResize);
        };
    });

    $effect(() => {
        var state = $subjectState;
        void state.subject;
        void state.counts;
        void state.tab;
        void state.showBundle;
        void state.exporting;
        void window.PREFER_LANG;
        void window.SESHAT_LOCALE;
        tick().then(updateWideLayout);
    });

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

    function tooltipHtml(withSub, withId) {
        var subject = $subjectState.subject;
        if (!subject) return "";
        var rows = [];
        var sub = window.subName(subject.name, subject.name_cn);
        if (withSub && sub) {
            var label =
                window.PREFER_LANG === "chinese"
                    ? window.wb.t("common.originalName")
                    : window.wb.t("common.chineseName");
            rows.push(
                '<div class="flex gap-2"><span class="text-sub shrink-0">' +
                    window.escapeHtml(label) +
                    '</span><span class="select-text break-all">' +
                    window.escapeHtml(sub) +
                    "</span></div>"
            );
        }
        if (withId) {
            rows.push(
                '<div class="flex gap-2' +
                    (rows.length ? " mt-1" : "") +
                    '"><span class="text-sub shrink-0">ID</span><span class="select-text">' +
                    window.escapeHtml(String($subjectState.sid)) +
                    "</span></div>"
            );
        }
        return rows.length
            ? window.wb.tooltipBody(
                  '<div class="detail-info-tooltip">' + rows.join("") + "</div>"
              )
            : "";
    }

    function showWideInfo(e) {
        var html = tooltipHtml(hideSub, hideId);
        if (html) window.wb.showTooltip({ target: e.currentTarget }, html);
    }

    function hideWideInfo() {
        window.wb.hideTooltip();
    }

    function toggleWideInfo(e) {
        e.preventDefault();
        e.stopPropagation();
        var html = tooltipHtml(hideSub, hideId);
        if (!html) return;
        window.dispatchEvent(
            new CustomEvent("seshat-menu", { detail: MENU_ID })
        );
        window.wb.pinTooltip({ target: e.currentTarget }, html);
    }

    function toggleMobileInfo(e) {
        e.preventDefault();
        e.stopPropagation();
        var html = tooltipHtml(true, true);
        if (!html) return;
        window.dispatchEvent(
            new CustomEvent("seshat-menu", { detail: MENU_ID })
        );
        window.wb.pinTooltip({ target: e.currentTarget }, html);
    }

    function goTab(key, e) {
        e.preventDefault();
        window.wb.closeTooltip();
        switchTab(key);
    }

    async function onExport() {
        await exportBundle();
    }
</script>

{#snippet exportButton(cls)}
    <button
        type="button"
        onclick={onExport}
        disabled={$subjectState.exporting}
        class="wb-btn wb-btn-underline {cls}"
        title={window.wb.t("subject.export")}
    >
        {window.wb.t("subject.exportButton")}
    </button>
{/snippet}

{#snippet tabItems(withId)}
    {#each tabs as [key, label]}
        {@const count = $subjectState.counts[key] || 0}
        <a
            href={"?id=" + $subjectState.sid + "&tab=" + key}
            id={withId ? "tab-" + key : undefined}
            onclick={(e) => goTab(key, e)}
            class="wb-btn wb-btn-underline {$subjectState.tab === key
                ? 'is-active'
                : ''}"
        >
            {label}{#if count && $subjectState.tab === key}
                ({count}){/if}
        </a>
    {/each}
{/snippet}

{#if $subjectState.subject}
    {@const subject = $subjectState.subject}
    {@const sub = window.subName(subject.name, subject.name_cn)}
    <div class="relative">
        <div class="wb-topbar-inner">
            <a
                href="/"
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
            {#if window.isRemote("/v0/subjects/" + $subjectState.sid)}
                {@html window.globeIcon("w-6 h-6")}
            {/if}
            {#if subject.nsfw}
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
                onclick={toggleMobileInfo}
                class="detail-title-trigger md:hidden flex items-center gap-1 min-w-0 max-w-full px-0 py-1 border-0 bg-transparent text-text cursor-pointer"
            >
                <span class="truncate text-xl font-bold">
                    {window.primaryName(subject.name, subject.name_cn)}
                </span>
                <img
                    src="/assets/svg/chevron-down.svg"
                    alt=""
                    draggable="false"
                    class="detail-title-chevron w-3.5 h-3.5 shrink-0 transition-transform icon-svg-muted"
                />
            </button>

            {#if subject.platform}
                <span class="md:hidden text-xs text-sub shrink-0">
                    {subject.platform}
                </span>
            {/if}

            <!-- 桌面：始终显示主要名称与平台，次要名称和 ID 按空间显示或收进下拉框 -->
            <div
                bind:this={wideRow}
                class="hidden md:flex flex-1 min-w-0 items-center gap-3"
            >
                {#if hideId || hideSub}
                    <button
                        id="detail-name-btn-wide"
                        type="button"
                        onclick={toggleWideInfo}
                        onmouseenter={showWideInfo}
                        onmouseleave={hideWideInfo}
                        onfocus={showWideInfo}
                        onblur={hideWideInfo}
                        class="detail-title-trigger flex items-center gap-1 shrink-0 px-0 py-1 border-0 bg-transparent text-text cursor-pointer"
                    >
                        <span
                            class="select-text text-xl font-bold whitespace-nowrap"
                        >
                            {window.primaryName(subject.name, subject.name_cn)}
                        </span>
                        <img
                            src="/assets/svg/chevron-down.svg"
                            alt=""
                            draggable="false"
                            class="detail-title-chevron w-3.5 h-3.5 shrink-0 transition-transform icon-svg-muted"
                        />
                    </button>
                {:else}
                    <span
                        class="select-text text-xl font-bold whitespace-nowrap shrink-0"
                    >
                        {window.primaryName(subject.name, subject.name_cn)}
                    </span>
                {/if}
                {#if !hideSub && sub}
                    <span
                        class="select-text text-sm text-sub whitespace-nowrap shrink-0"
                    >
                        {sub}
                    </span>
                {/if}
                {#if subject.platform}
                    <span class="flex items-center gap-3 shrink-0">
                        {#if !hideSub && sub}
                            <span class="text-sub text-xs">｜</span>
                        {/if}
                        <span class="text-xs text-sub">
                            {subject.platform}
                        </span>
                    </span>
                {/if}
                {#if !hideId}
                    <span class="flex items-center gap-3 shrink-0">
                        <span class="text-sub text-xs">｜</span>
                        <span class="select-text text-xs text-sub">
                            ID: {$subjectState.sid}
                        </span>
                    </span>
                {/if}
                <span
                    bind:this={wideActions}
                    class="flex gap-0 shrink-0 ml-auto"
                >
                    {@render tabItems(
                        true
                    )}{#if $subjectState.showBundle}{@render exportButton(
                            ""
                        )}{/if}
                </span>
            </div>
        </div>

        <!-- 宽屏布局测量（不可见） -->
        <div
            class="hidden md:flex pointer-events-none invisible absolute left-0 top-0 items-center gap-3 whitespace-nowrap"
            aria-hidden="true"
        >
            <span bind:this={measureName} class="text-xl font-bold">
                {window.primaryName(subject.name, subject.name_cn)}
            </span>
            {#if sub}
                <span bind:this={measureSub} class="text-sm">{sub}</span>
            {/if}
            {#if subject.platform}
                <span
                    bind:this={measurePlatform}
                    class="flex items-center gap-3"
                >
                    <span class="text-xs">｜</span>
                    <span bind:this={measurePlatformText} class="text-xs">
                        {subject.platform}
                    </span>
                </span>
            {/if}
            <span bind:this={measureId} class="flex items-center gap-3">
                <span class="text-xs">｜</span>
                <span class="text-xs">ID: {$subjectState.sid}</span>
            </span>
        </div>

        <!-- 窄屏：右侧按钮和 tab 移动到次要顶栏下面 -->
        <div class="md:hidden border-t border-bord-light">
            <div class="wb-topbar-inner" style="--topbar-h: 40px">
                <span class="flex-1 flex gap-0 min-w-0 overflow-x-auto">
                    {@render tabItems(
                        false
                    )}{#if $subjectState.showBundle}{@render exportButton(
                            ""
                        )}{/if}
                </span>
            </div>
        </div>
    </div>
{/if}
