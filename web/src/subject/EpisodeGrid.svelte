<script>
    import { onDestroy } from "svelte";
    import EpisodeTypeMarker from "./EpisodeTypeMarker.svelte";
    import { epTypeMeta } from "./episodeTypes.js";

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
        const header =
            row.name || row.sub
                ? '<div class="wb-tooltip-header select-text">' +
                  window.wb.tooltipTitle(row.name) +
                  window.wb.tooltipSubtitle(row.sub) +
                  "</div>"
                : "";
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
        if (window.wb.isTooltipPinned()) return;
        window.wb.showTooltip({ target: e.currentTarget }, epTip(row));
    }

    function toggleEpTip(e, row) {
        window.wb.pinTooltip({ target: e.currentTarget }, epTip(row));
    }

    onDestroy(function () {
        window.wb.closeTooltip();
    });

    function epStyle(type) {
        const meta = epTypeMeta(type);
        return (
            "background:" +
            meta.bg +
            ";color:" +
            meta.color +
            ";border-radius:0.25rem"
        );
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
                style: epStyle(t),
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
                <EpisodeTypeMarker type={row.type} label={row.label} />
            {:else}
                <span
                    tabindex="0"
                    role="button"
                    class="wb-btn wb-btn-square ep-num"
                    style={row.style}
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
