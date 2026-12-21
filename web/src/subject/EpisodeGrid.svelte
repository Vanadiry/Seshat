<script>
    let { eps = [] } = $props();

    let pinned = $state(null);
    let hovered = $state(null);

    let cells = [];
    let tips = [];
    let tipX = $state(0);
    let tipW = $state(260);
    let tipBelow = $state(false);

    function isOpen(index) {
        return pinned === index || (pinned === null && hovered === index);
    }

    function toggle(index) {
        pinned = pinned === index ? null : index;
        hovered = null;
    }

    function tipTransition() {
        var reduce = window.prefersReducedMotion
            ? window.prefersReducedMotion()
            : false;
        var offset = tipBelow ? -4 : 4;
        return {
            duration: reduce ? 0 : 150,
            css: function (t) {
                return (
                    "opacity:" +
                    t +
                    ";transform:translateY(" +
                    (1 - t) * offset +
                    "px)"
                );
            }
        };
    }

    // 提示框宽度受限，并水平夹在视口内；上方空间不足时改为向下展开，
    // 避免被滚动容器顶部（顶栏下方）裁切
    function place(index, target) {
        var el = target || cells[index];
        if (!el) return;
        var r = el.getBoundingClientRect();
        var vw = document.documentElement.clientWidth;
        var w = Math.min(260, vw - 32);
        var left = r.left + r.width / 2 - w / 2;
        left = Math.max(16, Math.min(left, vw - w - 16));
        var tip = tips[index];
        var h = tip ? tip.offsetHeight : 0;
        var page = document.getElementById("page-scroll");
        var topBound = page ? page.getBoundingClientRect().top : 0;
        var below = r.top - 6 - h < topBound + 4;
        tipW = w;
        tipX = left - r.left;
        if (tipBelow !== below) tipBelow = below;
    }

    let active = $derived(pinned !== null ? pinned : hovered);

    $effect(() => {
        if (active === null) return;
        place(active);
    });

    $effect(() => {
        if (active === null) return;
        var onResize = function () {
            place(active);
        };
        window.addEventListener("resize", onResize);
        return function () {
            window.removeEventListener("resize", onResize);
        };
    });

    $effect(() => {
        if (pinned === null) return;
        var onDocClick = function (e) {
            var t = e.target;
            if (t instanceof Element && t.closest(".ep-cell")) return;
            pinned = null;
        };
        document.addEventListener("click", onDocClick);
        return function () {
            document.removeEventListener("click", onDocClick);
        };
    });

    const epCls = {
        0: "bg-surface-alt text-sub",
        1: "bg-tier-gold-bg text-tier-gold",
        2: "bg-tier-blue-bg text-tier-blue",
        3: "bg-tier-purple-bg text-tier-purple",
        4: "bg-tier-green-bg text-tier-green",
        5: "bg-pink-bg text-pink",
        6: "bg-surface-alt text-sub"
    };
    const sepCls = {
        1: "text-tier-gold",
        2: "text-tier-blue",
        3: "text-tier-purple",
        4: "text-tier-green",
        5: "text-pink",
        6: "text-sub"
    };

    function sepStyle(type) {
        var gap = "gap-1",
            text = "text-[9px]";
        if (type >= 1 && type <= 3) {
            gap = "gap-1.5";
            text = "text-[14px]";
        } else if (type === 4 || type === 6) {
            gap = "gap-1";
            text = "text-[12px]";
        } else if (type === 5) {
            gap = "gap-0.5";
            text = "text-[10px]";
        }
        return { gap: gap, text: text };
    }

    function epTypeLabel(type) {
        if (!(type >= 0 && type <= 6)) return "";
        var key = "enum.ep" + type;
        var label = window.wb.t(key);
        return label === key ? "" : label;
    }

    let rows = $derived.by(() => {
        var sorted = eps.slice().sort(function (a, b) {
            var ta = a.type || 0,
                tb = b.type || 0;
            if (ta !== tb) return ta - tb;
            return (a.sort || 0) - (b.sort || 0);
        });
        var out = [];
        var lastType = -1;
        for (var i = 0; i < sorted.length; i++) {
            var e = sorted[i];
            var t = e.type || 0;
            if (t !== lastType && t !== 0) {
                out.push({
                    kind: "sep",
                    type: t,
                    label: epTypeLabel(t)
                });
            }
            lastType = t;
            var epNum = String(Math.floor(e.sort || e.ep || 0));
            out.push({
                kind: "ep",
                num: epNum.padStart(2, "0"),
                epNum: epNum,
                cls: epCls[t] || "bg-surface-alt text-sub",
                name: window.primaryName(e.name || "", e.name_cn || ""),
                sub: window.subName(e.name || "", e.name_cn || ""),
                typeLabel: epTypeLabel(t),
                airdate: e.airdate,
                duration: e.duration
            });
        }
        return out;
    });
</script>

{#if rows.length}
    <div class="flex flex-wrap gap-1.5">
        {#each rows as row, index}
            {#if row.kind === "sep"}
                {@const st = sepStyle(row.type)}
                <span
                    class="w-9 h-9 md:w-8 md:h-8 flex items-center pl-0 font-semibold cursor-default {st.gap} {st.text} {sepCls[
                        row.type
                    ] || 'text-sub'}"
                >
                    <span class="border-l border-current h-7"></span>{row.label}
                </span>
            {:else}
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div
                    class="relative ep-cell"
                    bind:this={cells[index]}
                    onmouseenter={(e) => {
                        place(index, e.currentTarget);
                        hovered = index;
                    }}
                    onmouseleave={() => {
                        if (hovered === index) hovered = null;
                    }}
                >
                    <span
                        tabindex="0"
                        role="button"
                        class="ep-num w-9 h-9 md:w-8 md:h-8 flex items-center justify-center rounded text-xs font-semibold cursor-pointer {row.cls} {pinned ===
                        index
                            ? 'ring-1 ring-pink'
                            : ''}"
                        onclick={(e) => {
                            e.stopPropagation();
                            place(index);
                            toggle(index);
                        }}
                        onkeydown={(e) => {
                            if (e.key === "Enter" || e.key === " ") {
                                e.preventDefault();
                                place(index);
                                toggle(index);
                            }
                        }}
                    >
                        {row.num}
                    </span>
                    {#if isOpen(index)}
                        <div
                            bind:this={tips[index]}
                            transition:tipTransition
                            class="absolute ep-tip z-[60] {tipBelow
                                ? 'top-full mt-1.5'
                                : 'bottom-full mb-1.5'}"
                            style="left:{tipX}px;width:{tipW}px"
                        >
                            <div
                                class="select-text bg-surface-raised border border-bord-strong rounded-control px-3 py-2 text-xs shadow-overlay relative"
                            >
                                <div
                                    class="flex items-start justify-between gap-2"
                                >
                                    <div class="text-sub">
                                        {window.wb.t("subject.episodeTip", {
                                            ep: row.epNum,
                                            type: row.typeLabel
                                        })}
                                    </div>
                                    {#if pinned === index}
                                        <button
                                            type="button"
                                            aria-label={window.wb.t(
                                                "common.close"
                                            )}
                                            class="inline-flex items-center justify-center w-5 h-5 -my-1 -mr-1 shrink-0 rounded-control border-0 bg-transparent cursor-pointer hover:bg-active"
                                            onclick={(e) => {
                                                e.stopPropagation();
                                                pinned = null;
                                            }}
                                        >
                                            <img
                                                src="/assets/svg/close.svg"
                                                alt=""
                                                draggable="false"
                                                class="w-3.5 h-3.5 icon-svg-muted"
                                            />
                                        </button>
                                    {/if}
                                </div>
                                <div class="text-sm font-semibold mt-1">
                                    {row.name}
                                </div>
                                {#if row.sub}
                                    <div class="text-sub mt-0.5">{row.sub}</div>
                                {/if}
                                {#if row.airdate}
                                    <div class="text-sub mt-1">
                                        {window.wb.t("subject.airDate", {
                                            date: row.airdate
                                        })}
                                    </div>
                                {/if}
                                {#if row.duration}
                                    <div class="text-sub">
                                        {window.wb.t("subject.duration", {
                                            duration: row.duration
                                        })}
                                    </div>
                                {/if}
                            </div>
                        </div>
                    {/if}
                </div>
            {/if}
        {/each}
    </div>
{/if}
