<script>
    import { onMount } from "svelte";
    import { imgFallback } from "../lib/img.js";

    const COL_ELO = "w-[108px] shrink-0";
    const COL_MY = "w-[72px] shrink-0";
    const COL_BGM = "w-[92px] shrink-0";
    const COL_ID = "w-[60px] shrink-0";

    const collator = new Intl.Collator("zh-Hans", {
        numeric: true,
        sensitivity: "base"
    });

    let stats = $state(null);
    let entries = $state([]);
    let noRating = $state([]);
    let orphans = $state([]);
    let myRates = $state({});
    let orphanNames = $state({});
    let sortKey = $state("elo");
    let sortDir = $state("desc");
    let narrow = $state(window.innerWidth < 800);
    let listEl = $state(null);

    const METRIC_KEYS = ["elo", "my", "score"];

    // 窄屏把当前排序列移到名称后面，保证标题和排序列同屏
    let colOrder = $derived.by(() => {
        if (!narrow) return { elo: 0, my: 0, score: 0, id: 0 };
        var rest = METRIC_KEYS.filter((k) => k !== sortKey);
        var out = { id: 4 };
        out[sortKey] = 1;
        out[rest[0]] = 2;
        out[rest[1]] = 3;
        return out;
    });
    let loading = $state(true);
    let error = $state("");
    let blocked = $state(false);

    let cards = $derived.by(() => {
        if (!stats) return [];
        const out = [];
        if (stats.data_entries) {
            const total =
                stats.data_entries.subjects +
                stats.data_entries.characters +
                stats.data_entries.persons;
            out.push({
                label: window.wb.t("stats.entriesLabel", { total: total }),
                value:
                    stats.data_entries.subjects +
                    " / " +
                    stats.data_entries.characters +
                    " / " +
                    stats.data_entries.persons,
                sub: window.wb.t("stats.subEntries")
            });
        }
        if (stats.images) {
            out.push({
                label: window.wb.t("stats.imagesLabel", {
                    total: stats.images.total || 0
                }),
                value:
                    stats.images.unique_subjects +
                    " / " +
                    stats.images.unique_characters +
                    " / " +
                    stats.images.unique_persons,
                sub: window.wb.t("stats.subEntries")
            });
        }
        if (stats.elo_scores != null) {
            out.push({
                label: window.wb.t("stats.eloLabel"),
                value: stats.elo_scores + " / " + stats.elo_comparisons,
                sub: window.wb.t("stats.eloSub")
            });
        }
        if (stats.trackers) {
            out.push({
                label: "Tracker",
                value: stats.trackers.length + " / " + stats.tracker_total,
                sub: window.wb.t("stats.trackerSub")
            });
        }
        return out;
    });

    let items = $derived.by(() => {
        const list = entries.concat(noRating);
        for (const o of orphans) {
            const cached = orphanNames[o.id];
            list.push({
                id: o.id,
                name: cached ? cached.name : undefined,
                name_cn: cached ? cached.name_cn : undefined,
                score: cached ? cached.score : undefined,
                rating: o.rating,
                rank_pct: o.rank_pct,
                _orphan: true
            });
        }
        return list;
    });

    function sortValue(it, key) {
        if (key === "elo") {
            if (it.rating == null || it.rating === 0 || it.rating === "")
                return null;
            return Number(it.rating);
        }
        if (key === "my") {
            const rate = myRates[it.id];
            if (rate == null || rate === 0 || rate === "") return null;
            return Number(rate);
        }
        if (key === "score") {
            if (it.score == null || it.score === 0 || it.score === "")
                return null;
            return Number(it.score);
        }
        return null;
    }

    let sorted = $derived.by(() => {
        const list = items.slice();
        const order = ["elo", "my", "score"];
        const keys = [sortKey].concat(
            order.filter(function (k) {
                return k !== sortKey;
            })
        );
        list.sort(function (a, b) {
            for (let k = 0; k < keys.length; k++) {
                const av = sortValue(a, keys[k]);
                const bv = sortValue(b, keys[k]);
                const am = av === null;
                const bm = bv === null;
                if (am && bm) continue;
                if (am) return 1;
                if (bm) return -1;
                if (av !== bv) {
                    return sortDir === "asc" ? av - bv : bv - av;
                }
            }
            const an = window.primaryName(a.name || "", a.name_cn || "");
            const bn = window.primaryName(b.name || "", b.name_cn || "");
            const d = collator.compare(an, bn);
            if (d !== 0) return d;
            return (a.id || 0) - (b.id || 0);
        });
        return list;
    });

    function sortBy(key) {
        if (sortKey === key) {
            sortDir = sortDir === "asc" ? "desc" : "asc";
        } else {
            sortKey = key;
            sortDir = "desc";
        }
        if (narrow && listEl) listEl.scrollLeft = 0;
    }

    function setOrphanName(id, value) {
        orphanNames = { ...orphanNames, [id]: value };
    }

    async function ensureOrphanNames() {
        const missing = orphans.filter((o) => !(o.id in orphanNames));
        await Promise.all(
            missing.map(async function (o) {
                try {
                    const s = await window.api("/v0/subjects/" + o.id);
                    setOrphanName(
                        o.id,
                        s && s.id
                            ? {
                                  name: s.name || "",
                                  name_cn: s.name_cn || "",
                                  score:
                                      s.rating && s.rating.score
                                          ? s.rating.score
                                          : null
                              }
                            : null
                    );
                } catch (_) {
                    setOrphanName(o.id, null);
                }
            })
        );
    }

    async function loadStats() {
        try {
            const s = await window.api("/v0/stats");
            if (s) stats = s;
        } catch (_) {}
    }

    async function load() {
        try {
            const data = (await window.apiFor("elo", "/v0/elo/ranking")) || {};
            entries = data && data.data ? data.data : [];
            noRating = data && data.no_rating ? data.no_rating : [];
            orphans = data && data.orphans ? data.orphans : [];
            myRates = {};
            if (window.USERNAME) {
                try {
                    const summary = await window.api(
                        "/v0/users/" +
                            window.USERNAME +
                            "/collections?view=summary"
                    );
                    if (summary && summary.data) {
                        const next = {};
                        for (let i = 0; i < summary.data.length; i++) {
                            const rate = Number(summary.data[i].rate);
                            if (rate > 0) {
                                next[summary.data[i].subject_id] = rate;
                            }
                        }
                        myRates = next;
                    }
                } catch (_) {}
            }
        } catch (_) {
            error = window.wb.t("common.loadFailed");
        }
        loading = false;
        ensureOrphanNames();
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
            if (!(await window.requireFeature("stats"))) {
                blocked = true;
                loading = false;
                return;
            }
            loadStats();
            load();
        })();
    });
</script>

{#snippet sortHeader(label, key, cls, short, order)}
    <div
        class="{cls} py-1.5 md:py-0 text-center cursor-pointer select-none hover:text-text {sortKey ===
        key
            ? 'text-pink font-semibold'
            : ''}"
        style="order:{order}"
        data-sort-key={key}
        title={window.wb.t("stats.sortTip")}
        role="button"
        tabindex="0"
        onkeydown={(e) => {
            if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                sortBy(key);
            }
        }}
        onclick={() => sortBy(key)}
    >
        <span class="md:hidden">{short || label}</span><span
            class="hidden md:inline"
        >
            {label}
        </span>{sortKey === key ? (sortDir === "asc" ? " ↑" : " ↓") : ""}
    </div>
{/snippet}

{#snippet eloCell(rating, pct, cls, order)}
    <span
        class="{cls} {COL_ELO} flex justify-center gap-1 font-mono"
        style="order:{order}"
    >
        {#if rating && pct}
            <span class="flex-1 text-right font-mono">{rating}</span><span
                class="text-sub flex-1 text-right font-mono"
            >
                {pct}
            </span>
        {:else if pct}
            <span class="flex-1 text-right font-mono text-sub">{pct}</span>
        {:else}
            <span class="flex-1 text-right font-mono">{rating || "-"}</span>
        {/if}
    </span>
{/snippet}

{#if !blocked}
    <div class="fade-in">
        <div
            id="stats-dash"
            class="grid grid-cols-1 min-[500px]:grid-cols-2 min-[700px]:grid-cols-4 gap-3 mb-6 text-xs text-sub"
        >
            {#each cards as c}
                <div
                    class="w-full min-w-0 bg-surface border border-bord-light rounded-card p-3 flex items-center"
                >
                    <div class="min-w-0 flex-1">
                        <div class="text-sub truncate">{c.label}</div>
                        <div class="text-lg font-bold mt-1 truncate">
                            {c.value}
                        </div>
                        {#if c.sub}
                            <div class="text-xs text-sub mt-0.5 truncate">
                                {c.sub}
                            </div>
                        {/if}
                    </div>
                </div>
            {/each}
        </div>

        <div
            id="stats-list"
            class="thin-scroll overflow-x-auto"
            bind:this={listEl}
        >
            {#if loading}
                <div class="text-center py-20 text-sub">
                    <span class="spin"></span>{window.wb.t("common.loading")}
                </div>
            {:else if error}
                <div class="text-center py-20 text-sub">{error}</div>
            {:else}
                <div
                    class="flex items-center gap-4 px-3 py-1.5 text-xs text-sub border-b border-bord-light min-w-[620px]"
                >
                    <div class="w-10 shrink-0"></div>
                    <div class="flex-1 min-w-0">
                        {window.wb.t("stats.entriesHeading")}
                    </div>
                    {@render sortHeader(
                        window.wb.t("stats.eloLabel"),
                        "elo",
                        COL_ELO,
                        "ELO",
                        colOrder.elo
                    )}
                    {@render sortHeader(
                        window.wb.t("stats.myRating"),
                        "my",
                        COL_MY,
                        window.wb.t("stats.myShort"),
                        colOrder.my
                    )}
                    {@render sortHeader(
                        window.wb.t("stats.bgmRating"),
                        "score",
                        COL_BGM,
                        window.wb.t("stats.bgmShort"),
                        colOrder.score
                    )}
                    <div
                        class="{COL_ID} text-center"
                        style="order:{colOrder.id}"
                    >
                        ID
                    </div>
                </div>
                {#if !sorted.length}
                    <div class="text-center py-10 text-sub">
                        {window.wb.t("stats.noData")}
                    </div>
                {/if}
                {#each sorted as it, i (it.id + (it._orphan ? "-o" : ""))}
                    {@const bg =
                        i % 2 === 0 ? "bg-surface" : "bg-surface-raised"}
                    {@const eloCls =
                        sortKey === "elo"
                            ? "text-sm font-semibold"
                            : "text-sm text-sub"}
                    {@const myCls =
                        sortKey === "my"
                            ? "text-sm font-semibold"
                            : "text-sm text-sub"}
                    {@const bkgCls =
                        sortKey === "score"
                            ? "text-sm font-semibold"
                            : "text-sm text-sub"}
                    {#if it._orphan}
                        {@const entry = orphanNames[it.id]}
                        {@const ratingVal = it.rating
                            ? it.rating.toFixed(1)
                            : "1500"}
                        {@const pctVal =
                            it.rank_pct != null
                                ? it.rank_pct.toFixed(1) + "%"
                                : ""}
                        <div
                            id={"orphan-" + it.id}
                            class="flex items-center gap-4 px-3 py-1.5 border border-transparent {bg} min-w-[620px]"
                        >
                            <img
                                alt=""
                                src={window.img("subject", it.id, "grid")}
                                use:imgFallback={{
                                    kind: "subject",
                                    id: it.id,
                                    size: "grid"
                                }}
                                class="w-10 h-10 rounded object-cover bg-input shrink-0"
                            />
                            <div class="flex-1 min-w-0">
                                <div
                                    class="text-sm font-semibold truncate {entry &&
                                    entry.name
                                        ? ''
                                        : 'text-sub'}"
                                >
                                    {#if entry === undefined}
                                        {window.wb.t("stats.loadingEntry")}
                                    {:else if entry && entry.name}
                                        {window.primaryName(
                                            entry.name,
                                            entry.name_cn
                                        )}
                                    {:else}
                                        {window.wb.t("stats.noTitle")}
                                    {/if}
                                    {#if entry !== undefined && entry && entry.name}
                                        {#if window.subName(entry.name, entry.name_cn)}
                                            <div
                                                class="text-xs text-sub truncate"
                                            >
                                                {window.subName(
                                                    entry.name,
                                                    entry.name_cn
                                                )}
                                            </div>
                                        {/if}
                                    {:else if entry !== undefined}
                                        <div class="text-xs text-sub truncate">
                                            {window.wb.t("stats.readFailed")}
                                        </div>
                                    {/if}
                                </div>
                            </div>
                            {@render eloCell(
                                ratingVal,
                                pctVal,
                                eloCls,
                                colOrder.elo
                            )}
                            <span
                                class="{myCls} {COL_MY} text-center font-mono"
                                style="order:{colOrder.my}"
                            >
                                {myRates[it.id] || "-"}
                            </span>
                            <span
                                class="{bkgCls} {COL_BGM} text-center font-mono"
                                style="order:{colOrder.score}"
                            >
                                {entry && entry.score != null
                                    ? entry.score.toFixed(1)
                                    : "-"}
                            </span>
                            <span
                                class="text-xs text-sub {COL_ID} text-center font-mono"
                                style="order:{colOrder.id}"
                            >
                                #{it.id}
                            </span>
                        </div>
                    {:else}
                        {@const ratingVal = it.rating
                            ? typeof it.rating === "number"
                                ? it.rating.toFixed(1)
                                : it.rating
                            : ""}
                        {@const pctVal =
                            it.rank_pct != null
                                ? it.rank_pct.toFixed(1) + "%"
                                : ""}
                        <a
                            href={"/subject?id=" + it.id}
                            class="flex items-center gap-4 px-3 py-1.5 cursor-pointer hover:border-pink border border-transparent no-underline {bg} min-w-[620px]"
                        >
                            <img
                                alt=""
                                src={window.img("subject", it.id, "grid")}
                                use:imgFallback={{
                                    kind: "subject",
                                    id: it.id,
                                    size: "grid"
                                }}
                                class="w-10 h-10 rounded object-cover bg-input shrink-0"
                            />
                            <div class="flex-1 min-w-0">
                                <div class="text-sm font-semibold truncate">
                                    {window.primaryName(it.name, it.name_cn)}
                                    {#if window.subName(it.name, it.name_cn)}
                                        <div class="text-xs text-sub truncate">
                                            {window.subName(
                                                it.name,
                                                it.name_cn
                                            )}
                                        </div>
                                    {/if}
                                </div>
                            </div>
                            {@render eloCell(
                                ratingVal,
                                pctVal,
                                eloCls,
                                colOrder.elo
                            )}
                            <span
                                class="{myCls} {COL_MY} text-center font-mono"
                                style="order:{colOrder.my}"
                            >
                                {myRates[it.id] || "-"}
                            </span>
                            <span
                                class="{bkgCls} {COL_BGM} text-center font-mono"
                                style="order:{colOrder.score}"
                            >
                                {it.score ? it.score.toFixed(1) : "-"}
                            </span>
                            <span
                                class="text-xs text-sub {COL_ID} text-center font-mono"
                                style="order:{colOrder.id}"
                            >
                                #{it.id}
                            </span>
                        </a>
                    {/if}
                {/each}
            {/if}
        </div>
    </div>
{/if}
