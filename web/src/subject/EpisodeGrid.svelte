<script>
    import { onDestroy } from "svelte";

    let { eps = [] } = $props();

    function epTip(row) {
        const lines = [
            window.wb.t("subject.episodeTip", {
                ep: row.epNum,
                type: row.typeLabel
            })
        ];
        if (row.airdate) {
            lines.push(window.wb.t("subject.airDate", { date: row.airdate }));
        }
        if (row.duration) {
            lines.push(
                window.wb.t("subject.duration", { duration: row.duration })
            );
        }
        const header = window.wb.tooltipHeader({
            title: row.name,
            subtitle: row.sub
        });
        const body = lines
            .map(function (line) {
                return "<div>" + window.wb.escapeHtml(line) + "</div>";
            })
            .join("");
        return (
            (header ? header + window.wb.tooltipDivider() : "") +
            window.wb.tooltipBody(body)
        );
    }

    function showEpTip(e, row) {
        window.wb.showTooltip({ target: e.currentTarget }, epTip(row));
    }

    function toggleEpTip(e, row) {
        window.wb.pinTooltip({ target: e.currentTarget }, epTip(row));
    }

    onDestroy(function () {
        window.wb.closeTooltip();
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
                <span
                    tabindex="0"
                    role="button"
                    class="ep-num w-9 h-9 md:w-8 md:h-8 flex items-center justify-center rounded text-xs font-semibold cursor-pointer {row.cls}"
                    onmouseenter={(e) => showEpTip(e, row)}
                    onmouseleave={() => window.wb.hideTooltip()}
                    onfocus={(e) => showEpTip(e, row)}
                    onblur={() => window.wb.hideTooltip()}
                    onclick={(e) => {
                        e.stopPropagation();
                        toggleEpTip(e, row);
                    }}
                    onkeydown={(e) => {
                        if (e.key === "Enter" || e.key === " ") {
                            e.preventDefault();
                            toggleEpTip(e, row);
                        }
                    }}
                >
                    {row.num}
                </span>
            {/if}
        {/each}
    </div>
{/if}
