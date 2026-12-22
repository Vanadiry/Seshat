<script>
    import { onMount } from "svelte";
    import { imgFallback } from "../lib/img.js";
    import Pager from "../lib/Pager.svelte";
    import SectionTitle from "../subject/SectionTitle.svelte";
    import Badge from "../lib/Badge.svelte";

    const API_BASE = window.BACKEND_URL || "/api";

    let pair = $state(null);
    let pkState = $state("idle");
    let loading = $state(true);
    let refreshing = $state(false);
    let switching = $state(false);
    let message = $state("");
    let blocked = $state(false);
    let narrow = $state(window.innerWidth < 800);

    let history = $state([]);
    let historyLoading = $state(true);
    let histShowing = $state(10);
    let names = $state({});

    function sideID(side) {
        return pair[side === "left" ? 0 : 1].id;
    }

    async function loadPair() {
        message = "";
        if (!pair) loading = true;
        const previous = pair;
        refreshing = true;
        try {
            const data = await window.api("/v0/elo/pair");
            if (!data || data.length < 2) {
                pair = null;
                message = window.wb.t("rating.needPair");
            } else {
                const changed =
                    previous &&
                    (previous[0].id !== data[0].id ||
                        previous[1].id !== data[1].id ||
                        pkState !== "idle");
                if (changed) {
                    switching = true;
                    await new Promise(function (resolve) {
                        setTimeout(resolve, 150);
                    });
                    pkState = "idle";
                    pair = data;
                    switching = false;
                } else {
                    pair = data;
                }
            }
        } catch (_) {
            pair = null;
            message = window.wb.t("common.loadFailed");
        } finally {
            loading = false;
            refreshing = false;
            switching = false;
        }
    }

    function setName(id, value) {
        names = { ...names, [id]: value };
    }

    async function ensureNames() {
        const visible = history.slice(0, histShowing);
        const missing = [];
        const seen = {};
        for (const row of visible) {
            for (const id of [row.winner, row.loser]) {
                if (!(id in names) && !seen[id]) {
                    seen[id] = true;
                    missing.push(id);
                }
            }
        }
        await Promise.all(
            missing.map(async function (id) {
                try {
                    const s = await window.api("/v0/subjects/" + id);
                    setName(
                        id,
                        s && s.id
                            ? { name: s.name || "", name_cn: s.name_cn || "" }
                            : null
                    );
                } catch (_) {
                    setName(id, null);
                }
            })
        );
    }

    async function loadHistory() {
        if (!history.length) historyLoading = true;
        try {
            const data = await window.api("/v0/elo/history");
            history = data && data.data ? data.data.slice().reverse() : [];
            histShowing = Math.min(10, history.length);
        } catch (_) {
            history = [];
            histShowing = 0;
        }
        historyLoading = false;
        await ensureNames();
    }

    function showMoreHistory() {
        histShowing = Math.min(histShowing + 10, history.length);
        ensureNames();
    }

    async function handlePK(side) {
        if (!pair || refreshing) return;
        if (pkState === "idle") {
            pkState = side;
            return;
        }
        if (pkState !== side) {
            pkState = "idle";
            return;
        }
        const winner = sideID(side);
        const loserSide = side === "left" ? "right" : "left";
        const loser = sideID(loserSide);
        try {
            await fetch(API_BASE + "/v0/elo/compare", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ winner: winner, loser: loser })
            });
        } catch (_) {}
        await Promise.all([loadPair(), loadHistory()]);
    }

    function dateText(t) {
        const d = new Date(t);
        return (
            d.getFullYear() +
            "-" +
            String(d.getMonth() + 1).padStart(2, "0") +
            "-" +
            String(d.getDate()).padStart(2, "0")
        );
    }

    function timeText(t) {
        const d = new Date(t);
        return (
            String(d.getHours()).padStart(2, "0") +
            ":" +
            String(d.getMinutes()).padStart(2, "0") +
            ":" +
            String(d.getSeconds()).padStart(2, "0")
        );
    }

    onMount(function () {
        var mq = window.matchMedia("(max-width: 799px)");
        var update = function () {
            narrow = mq.matches;
        };
        update();
        mq.addEventListener("change", update);
        return function () {
            mq.removeEventListener("change", update);
        };
    });

    onMount(function () {
        (async function () {
            if (!(await window.requireFeature("elo"))) {
                blocked = true;
                loading = false;
                historyLoading = false;
                return;
            }
            loadPair();
            loadHistory();
        })();
    });
</script>

{#snippet sideCard(id, label)}
    {const entry = $derived(names[id])}
    {const name = $derived(
        entry === undefined ? "" : entry && entry.name ? entry.name : ""
    )}
    {const nameCN = $derived(entry && entry.name_cn ? entry.name_cn : "")}
    <a
        href={"/subject?id=" + id}
        class="wb-hover-highlight flex min-w-0 items-center gap-3 overflow-hidden rounded-control py-1 px-3 no-underline md:self-stretch md:px-2 {label ===
        window.wb.t('rating.lose')
            ? 'opacity-65 hover:opacity-100 md:opacity-100'
            : ''}"
    >
        <span
            class="w-6 shrink-0 text-center text-xs font-semibold text-sub md:hidden"
        >
            {label}
        </span>
        <span class="wb-card-media shrink-0" style="--wb-card-media-size:32px">
            <img
                alt=""
                src={window.img("subject", id, "grid")}
                {@attach imgFallback({ kind: "subject", id: id, size: "grid" })}
            />
        </span>
        <div class="wb-card-main">
            <div class="wb-card-title">
                {entry === undefined
                    ? window.wb.t("common.loading")
                    : name
                      ? window.primaryName(name, nameCN)
                      : window.wb.t("common.untitled")}
            </div>
            {#if entry !== undefined && name && window.subName(name, nameCN)}
                <div class="wb-card-subtitle">
                    {window.subName(name, nameCN)}
                </div>
            {/if}
        </div>
        <span class="wb-card-trailing">#{id}</span>
    </a>
{/snippet}

{#if !blocked}
    <div class="fade-in">
        <div
            class="wb-section-title mb-4"
            style="--wb-section-title-gap: 0.75rem"
        >
            <span class="wb-section-bar" aria-hidden="true"></span>
            <span class="wb-section-title-label">
                {window.wb.t("rating.title")}
            </span>
            <button
                type="button"
                onclick={loadPair}
                disabled={refreshing}
                class="wb-btn wb-btn-outline wb-btn-xs ml-2"
                style="--wb-control-bg:transparent"
            >
                {window.wb.t("rating.refresh")}
            </button>
        </div>

        {#if loading}
            <div id="pk-loading" class="text-center py-20 text-sub">
                {window.wb.t("common.loading")}
            </div>
        {:else if !pair}
            <div id="pk-loading" class="text-center py-20 text-sub">
                {message}
            </div>
        {:else}
            <div
                id="pk-area"
                class={[
                    "flex gap-2 mb-6 transition-opacity duration-150",
                    switching ? "opacity-0" : refreshing ? "opacity-60" : "",
                    { "pk-picked": pkState !== "idle" }
                ]}
                style="min-height: 240px"
            >
                {#each ["left", "right"] as side, i (pair[i].id + ":" + side)}
                    {const item = $derived(pair[i])}
                    {const winner = $derived(pkState === side)}
                    {const loser = $derived(
                        pkState !== "idle" && pkState !== side
                    )}
                    <div
                        id={"pk-" + side}
                        class={[
                            "wb-card wb-card-bordered flex-1 min-w-0 flex flex-col items-center justify-center cursor-pointer relative h-[298px]",
                            narrow && winner && "pk-glow",
                            narrow && loser && "pk-loser",
                            { shrunk: !narrow && loser }
                        ]}
                        style="--wb-card-bg:var(--wb-surface);{narrow
                            ? ''
                            : 'flex: ' +
                              (winner ? '1.2' : loser ? '0 0 200px' : '1')}"
                        tabindex="0"
                        role="button"
                        aria-label={window.wb.t("rating.selectSide", {
                            side:
                                side === "left"
                                    ? window.wb.t("rating.left")
                                    : window.wb.t("rating.right")
                        })}
                        onkeydown={(e) => {
                            if (e.key === "Enter" || e.key === " ") {
                                e.preventDefault();
                                handlePK(side);
                            }
                        }}
                        onclick={() => handlePK(side)}
                    >
                        <div
                            id={"pk-" + side + "-img"}
                            class="relative shrink-0 rounded-control overflow-hidden bg-input w-[85%] max-w-[160px] md:w-[140px] md:max-w-none"
                            style="aspect-ratio: 1/1.414"
                        >
                            <img
                                alt=""
                                id={"pk-" + side + "-img-el"}
                                src={window.img("subject", item.id, "medium")}
                                {@attach imgFallback({
                                    kind: "subject",
                                    id: item.id,
                                    size: "grid"
                                })}
                                class="w-full h-full object-cover"
                            />
                            <Badge
                                id={"pk-" + side + "-id"}
                                text={"#" + item.id}
                                tone="dark"
                                className="absolute top-1 right-1"
                            />
                        </div>
                        <div
                            id={"pk-" + side + "-name"}
                            class="text-sm font-semibold mt-3 text-center truncate w-full"
                        >
                            {window.primaryName(item.name, item.name_cn)}
                        </div>
                        {#if window.subName(item.name, item.name_cn)}
                            <div
                                id={"pk-" + side + "-sub"}
                                class="text-xs text-sub mt-0.5 text-center truncate w-full"
                            >
                                {window.subName(item.name, item.name_cn)}
                            </div>
                        {/if}
                        <div
                            id={"pk-" + side + "-confirm"}
                            class={[
                                "confirm-bar absolute top-0 left-0 right-0 h-[40%] flex items-start justify-center",
                                { show: winner }
                            ]}
                        >
                            <span class="text-pink font-semibold text-sm">
                                {narrow
                                    ? window.wb.t("rating.confirm")
                                    : window.wb.t("rating.confirmWinner")}
                            </span>
                        </div>
                        <div class="cancel-hint">
                            {window.wb.t("rating.cancelHint")}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}

        <SectionTitle text={window.wb.t("rating.history")} outer="mb-3" />

        {#if historyLoading}
            <div class="text-center py-10 text-sub">
                <span class="spin"></span>{window.wb.t("common.loading")}
            </div>
        {:else if history.length}
            <div id="history-area" class="-mx-6 md:mx-0">
                <div
                    class="hidden md:grid md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_84px] md:items-center md:gap-2 px-2 pb-1 text-xs text-sub font-semibold border-b border-bord-light"
                >
                    <div class="text-center">
                        {window.wb.t("rating.win")}
                    </div>
                    <div class="text-center">
                        {window.wb.t("rating.lose")}
                    </div>
                    <div class="text-center">
                        {window.wb.t("rating.time")}
                    </div>
                </div>
                {#each history.slice(0, histShowing) as row, i}
                    <div
                        class="flex flex-col border-b border-bord-light md:grid md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_84px] md:items-center md:gap-2 md:px-1 md:py-0.5 {i %
                            2 ===
                        0
                            ? 'bg-surface'
                            : 'bg-surface-alt'}"
                    >
                        {#if row.time}
                            <div
                                class="flex items-center gap-2 px-3 pt-1.5 pb-0.5 text-xs text-sub md:hidden"
                            >
                                <span>{dateText(row.time)}</span>
                                <span class="opacity-60">
                                    {timeText(row.time)}
                                </span>
                            </div>
                        {/if}
                        {@render sideCard(
                            row.winner,
                            window.wb.t("rating.win")
                        )}
                        {@render sideCard(
                            row.loser,
                            window.wb.t("rating.lose")
                        )}
                        {#if row.time}
                            <div
                                class="hidden md:flex flex-col items-center justify-center py-1"
                            >
                                <div class="text-xs text-sub">
                                    {dateText(row.time)}
                                </div>
                                <div class="text-xs text-sub">
                                    {timeText(row.time)}
                                </div>
                            </div>
                        {/if}
                    </div>
                {/each}
            </div>
            <Pager
                id="history-pager"
                class="mt-3"
                text={history.length > 10
                    ? window.wb.t("rating.showingRecords", {
                          shown: Math.min(histShowing, history.length),
                          total: history.length
                      })
                    : window.wb.t("rating.totalRecords", {
                          total: history.length
                      })}
                onMore={history.length > 10 && histShowing < history.length
                    ? showMoreHistory
                    : null}
                moreLabel={window.wb.t("rating.showMore")}
            />
        {:else}
            <div id="history-area">
                <div class="text-center py-6 text-sub">
                    {window.wb.t("rating.noRecords")}
                </div>
            </div>
            <div id="history-pager"></div>
        {/if}
    </div>
{/if}
