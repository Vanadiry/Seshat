<script>
    import { onDestroy, onMount } from "svelte";
    import StatsRow from "./StatsRow.svelte";
    import { COL_ELO, COL_MY, COL_BGM, COL_ID } from "./columns.js";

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
    let mapW = $state(0);
    let mapH = $state(0);
    let hoverKey = $state("");
    let hoverRowKey = $state("");
    let pinnedKey = $state("");
    let footerRowW = $state(0);
    let footerW1 = $state(0);
    let footerW2 = $state(0);
    let footerW3 = $state(0);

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

    let hasNewStats = $derived(
        !!(
            stats &&
            stats.subjects &&
            stats.characters &&
            stats.persons &&
            stats.subjects.images &&
            stats.characters.images &&
            stats.persons.images
        )
    );

    let highlightKey = $derived(hoverKey || pinnedKey);

    let footerLayout = $derived.by(() => {
        const total = footerW1 + footerW2 + footerW3;
        const free = Math.max(0, footerRowW - total);
        const gap = total > 0 && footerRowW > 0 ? free / 6 : 0;
        return {
            gap,
            line1: footerW1 + gap * 2,
            line2: footerW1 + footerW2 + gap * 4
        };
    });

    function num(v) {
        const n = Number(v);
        return Number.isFinite(n) ? n : 0;
    }

    function formatNumber(v) {
        return num(v).toLocaleString();
    }

    function formatTime(v) {
        if (!v) return "";
        const d = new Date(v);
        if (Number.isNaN(d.getTime())) return String(v);
        return d.toLocaleString();
    }

    function formatBytes(v) {
        const b = num(v);
        if (b <= 0) return "0 MB";
        if (b >= 1e9) return (b / 1e9).toFixed(2) + " GB";
        return (b / 1e6).toFixed(2) + " MB";
    }

    function formatPercent(part, total) {
        const t = num(total);
        const p = t > 0 ? (num(part) * 100) / t : 0;
        if (p <= 0) return "0%";
        if (p < 0.1) return "<0.1%";
        if (p >= 10) return Math.round(p) + "%";
        return p.toFixed(1) + "%";
    }

    function hoverTile(key) {
        hoverKey = key;
        hoverRowKey = key;
    }

    function hoverRow(row) {
        hoverKey = row.parentKey;
        hoverRowKey = row.key;
    }

    function clearHover() {
        hoverKey = "";
        hoverRowKey = "";
    }

    function rowCellsHtml(label, sizeText, percentText, countText) {
        return (
            "<span>" +
            window.wb.escapeHtml(label || "") +
            "</span>" +
            '<span style="text-align:right;font-family:monospace">' +
            window.wb.escapeHtml(sizeText || "") +
            "</span>" +
            '<span style="text-align:right;font-family:monospace">' +
            window.wb.escapeHtml(percentText || "") +
            "</span>" +
            '<span style="text-align:right;font-family:monospace">' +
            window.wb.escapeHtml(countText || "") +
            "</span>"
        );
    }

    function sectionTitleCellHtml(label) {
        return (
            '<div style="grid-column:1 / -1;color:var(--wb-text);font-weight:600;margin-top:6px">' +
            window.wb.escapeHtml(label) +
            "</div>"
        );
    }

    function dividerCellHtml() {
        return '<div style="grid-column:1 / -1;height:1px;background:var(--wb-divider);margin:4px 0"></div>';
    }

    function segmentCellsHtml(segments) {
        return segments
            .map(function (seg) {
                return rowCellsHtml(
                    seg.label,
                    formatBytes(seg.bytes),
                    seg.percentText,
                    window.wb.t("stats.filesCount", {
                        count: formatNumber(seg.files)
                    })
                );
            })
            .join("");
    }

    function itemTipHtml(item) {
        const gridStyle =
            "display:grid;grid-template-columns:minmax(48px,max-content) minmax(88px,max-content) minmax(56px,max-content) minmax(104px,max-content);column-gap:16px;row-gap:2px;align-items:baseline;line-height:1.4;font-size:12px";
        const wrapStart =
            '<div class="stats-storage-tip" style="width:max-content;max-width:calc(100vw - 64px)">' +
            '<div class="wb-tooltip-header">' +
            window.wb.tooltipTitle(item.label) +
            "</div>" +
            '<div style="height:1px;background:var(--wb-divider);margin:8px 0"></div>';
        if (item.sectionTitle) {
            let cells = "";
            cells += sectionTitleCellHtml(item.sectionTitle);
            if (item.segments && item.segments.length) {
                cells += segmentCellsHtml(item.segments);
            }
            if (item.album) {
                cells += dividerCellHtml();
                cells += sectionTitleCellHtml(item.album.label);
                if (item.album.segments && item.album.segments.length) {
                    cells += segmentCellsHtml(item.album.segments);
                }
            }
            const content =
                '<div style="' + gridStyle + '">' + cells + "</div>";
            return wrapStart + window.wb.tooltipBody(content) + "</div>";
        }
        const content =
            '<div style="font-size:12px;line-height:1.4">' +
            '<div style="display:flex;justify-content:space-between;gap:12px;font-family:monospace">' +
            "<span>" +
            window.wb.escapeHtml(formatBytes(item.bytes)) +
            "</span><span>" +
            window.wb.escapeHtml(item.percentText) +
            "</span></div>" +
            '<div style="margin-top:2px">' +
            window.wb.escapeHtml(item.detail || item.countLine) +
            "</div></div>";
        return wrapStart + window.wb.tooltipBody(content) + "</div>";
    }

    function trackerTipHtml() {
        const rows = (stats.trackers || [])
            .map(function (tr) {
                return (
                    '<div style="display:flex;justify-content:space-between;gap:17px;margin-top:3px">' +
                    "<span>" +
                    window.wb.escapeHtml(tr.name) +
                    "</span>" +
                    '<span style="text-align:right;font-family:monospace">' +
                    window.wb.escapeHtml(formatNumber(tr.count)) +
                    "</span></div>"
                );
            })
            .join("");
        return (
            '<div class="stats-storage-tip" style="width:max-content;max-width:calc(100vw - 64px)">' +
            '<div class="wb-tooltip-header">' +
            window.wb.tooltipTitle(window.wb.t("stats.trackerLabel")) +
            "</div>" +
            '<div style="height:1px;background:var(--wb-divider);margin:6px 0"></div>' +
            window.wb.tooltipBody(rows) +
            "</div>"
        );
    }

    function showTrackerTip(e) {
        if (window.wb.isTooltipPinned()) return;
        window.wb.showTooltip({ target: e.currentTarget }, trackerTipHtml());
    }

    function showItemTip(e, item) {
        if (window.wb.isTooltipPinned()) return;
        window.wb.showTooltip({ target: e.currentTarget }, itemTipHtml(item));
    }

    function toggleItemTip(e, item) {
        e.stopPropagation();
        const same = pinnedKey === item.key;
        const wasPinned = window.wb.isTooltipPinned();
        window.wb.pinTooltip({ target: e.currentTarget }, itemTipHtml(item));
        pinnedKey = wasPinned && same ? "" : item.key;
    }

    function hideTip() {
        window.wb.hideTooltip();
    }

    function measureText(text, mono, size) {
        let width = 0;
        for (const ch of String(text || "")) {
            const code = ch.codePointAt(0);
            if (code > 255) width += size;
            else if (mono) width += size * 0.62;
            else width += size * 0.58;
        }
        return width;
    }

    function tileContentWidth(node) {
        return Math.max(0, node.pxW - 20);
    }

    function tileContentHeight(node) {
        return Math.max(0, node.pxH - 16);
    }

    function showTileLabel(node) {
        return (
            tileContentHeight(node) >= 16 &&
            measureText(node.item.label, false, 12) <= tileContentWidth(node)
        );
    }

    function tileAvailableHeight(node) {
        const used = showTileLabel(node) ? 18 : 0;
        return Math.max(0, tileContentHeight(node) - used);
    }

    function showTilePercent(node) {
        return (
            tileAvailableHeight(node) >= 14 &&
            measureText(node.item.percentText, true, 14) <=
                tileContentWidth(node)
        );
    }

    function showTileSize(node) {
        return (
            showTilePercent(node) &&
            tileAvailableHeight(node) >= 30 &&
            measureText(
                window.wb.t("stats.occupies", {
                    size: formatBytes(node.item.bytes)
                }),
                false,
                12
            ) <= tileContentWidth(node)
        );
    }

    function showTileCount(node) {
        return (
            showTileSize(node) &&
            tileAvailableHeight(node) >= 46 &&
            measureText(node.item.countLine, false, 12) <=
                tileContentWidth(node)
        );
    }

    let cards = $derived.by(() => {
        if (!stats) return [];
        if (hasNewStats) {
            const subj = stats.subjects;
            const chars = stats.characters;
            const pers = stats.persons;
            const entityTotal =
                num(subj.count) + num(chars.count) + num(pers.count);
            const normalFiles =
                num(subj.images.files) +
                num(chars.images.files) +
                num(pers.images.files);
            const albumFiles =
                num(chars.albums && chars.albums.photos.files) +
                num(pers.albums && pers.albums.photos.files);
            const totalFiles = normalFiles + albumFiles;
            const totalIds =
                num(subj.images.ids) +
                num(chars.images.ids) +
                num(pers.images.ids) +
                num(chars.albums && chars.albums.photos.ids) +
                num(pers.albums && pers.albums.photos.ids);
            const trackers = stats.trackers || [];
            return [
                {
                    label: window.wb.t("stats.entitiesLabel", {
                        total: entityTotal
                    }),
                    value:
                        num(subj.count) +
                        " / " +
                        num(chars.count) +
                        " / " +
                        num(pers.count),
                    sub: window.wb.t("stats.entitiesSubNew")
                },
                {
                    label: window.wb.t("stats.imagesLabel", {
                        total: formatNumber(totalFiles)
                    }),
                    value: formatNumber(totalFiles),
                    sub: window.wb.t("stats.imagesSubNew", {
                        ids: formatNumber(totalIds),
                        album: formatNumber(albumFiles)
                    })
                },
                {
                    label: window.wb.t("stats.eloLabel"),
                    value:
                        num(stats.elo_scores) +
                        " / " +
                        num(stats.elo_comparisons),
                    sub: window.wb.t("stats.eloSub")
                },
                {
                    label: window.wb.t("stats.trackerLabel"),
                    value: trackers.length + " / " + num(stats.tracker_total),
                    sub: window.wb.t("stats.trackerSub")
                }
            ];
        }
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
                label: window.wb.t("stats.trackerLabel"),
                value: stats.trackers.length + " / " + stats.tracker_total,
                sub: window.wb.t("stats.trackerSub")
            });
        }
        return out;
    });

    function sizeTitle(key) {
        if (key === "large") return window.wb.t("stats.sizeLarge");
        if (key === "grid") return window.wb.t("stats.sizeGrid");
        return window.wb.t("stats.sizeSmall");
    }

    function sizeColor(key) {
        if (key === "large") return "var(--wb-primary)";
        if (key === "grid") return "var(--wb-tier-blue)";
        return "var(--wb-tier-green)";
    }

    const FLEX_GROW_SCALE = 100;

    function layoutTreemap(items, w0, h0) {
        const list = items
            .filter((it) => num(it.value) > 0)
            .sort((a, b) => num(b.value) - num(a.value));
        const total = list.reduce((acc, it) => acc + num(it.value), 0);
        if (!list.length || total <= 0 || w0 <= 0 || h0 <= 0) return null;

        function worstAspect(row, rowSum, side, remSum, remArea) {
            if (rowSum <= 0 || side <= 0 || remSum <= 0 || remArea <= 0)
                return Infinity;
            const thickness = ((rowSum / remSum) * remArea) / side;
            if (thickness <= 0) return Infinity;
            let worst = 0;
            for (const it of row) {
                const len = ((num(it.value) / remSum) * remArea) / thickness;
                const ratio =
                    len > thickness
                        ? len / thickness
                        : thickness / Math.max(0.0001, len);
                if (ratio > worst) worst = ratio;
            }
            return worst;
        }

        const strips = [];
        let x = 0,
            y = 0,
            w = w0,
            h = h0,
            remSum = total,
            idx = 0;
        while (idx < list.length) {
            const horiz = w >= h;
            const side = horiz ? h : w;
            const remArea = w * h;
            const row = [list[idx]];
            let rowSum = num(list[idx++].value);
            while (idx < list.length) {
                const cand = list[idx];
                const curW = worstAspect(row, rowSum, side, remSum, remArea);
                row.push(cand);
                if (
                    worstAspect(
                        row,
                        rowSum + num(cand.value),
                        side,
                        remSum,
                        remArea
                    ) <= curW
                ) {
                    rowSum += num(cand.value);
                    idx++;
                } else {
                    row.pop();
                    break;
                }
            }
            if (remSum < rowSum) remSum = rowSum;
            const frac =
                remSum > 0 ? Math.max(0, Math.min(1, rowSum / remSum)) : 0;
            const leaves = new Array(row.length);
            if (horiz) {
                const stripW = w * frac;
                let cy = y;
                for (let i = 0; i < row.length; i++) {
                    const it = row[i];
                    const lw = num(it.value) / rowSum;
                    const ih = h * lw;
                    leaves[i] = {
                        kind: "leaf",
                        weight: lw,
                        item: it,
                        pxW: stripW,
                        pxH: ih
                    };
                    cy += ih;
                }
                x += stripW;
                w = Math.max(0, w - stripW);
            } else {
                const stripH = h * frac;
                let cx = x;
                for (let i = 0; i < row.length; i++) {
                    const it = row[i];
                    const lw = num(it.value) / rowSum;
                    const iw = w * lw;
                    leaves[i] = {
                        kind: "leaf",
                        weight: lw,
                        item: it,
                        pxW: iw,
                        pxH: stripH
                    };
                    cx += iw;
                }
                y += stripH;
                h = Math.max(0, h - stripH);
            }
            const stripNode =
                leaves.length === 1
                    ? leaves[0]
                    : {
                          kind: "split",
                          dir: horiz ? "col" : "row",
                          weight: 1,
                          children: leaves
                      };
            strips.push({
                dir: horiz ? "row" : "col",
                rowSum,
                node: stripNode
            });
            remSum -= rowSum;
        }

        const suffix = new Array(strips.length);
        let acc = 0;
        for (let i = strips.length - 1; i >= 0; i--) {
            acc += strips[i].rowSum;
            suffix[i] = acc;
        }

        function buildSplit(start, parentWeight) {
            const dir = strips[start].dir;
            let end = start + 1;
            while (end < strips.length && strips[end].dir === dir) end++;
            const groupTotal = suffix[start];
            const children = [];
            for (let i = start; i < end; i++) {
                const node = strips[i].node;
                node.weight = strips[i].rowSum / groupTotal;
                children.push(node);
            }
            if (end < strips.length) {
                children.push(buildSplit(end, suffix[end] / groupTotal));
            }
            if (children.length === 1) {
                children[0].weight = parentWeight;
                return children[0];
            }
            return { kind: "split", dir, weight: parentWeight, children };
        }

        const root = buildSplit(0, 1);
        decorateTree(root);
        return root;
    }

    function decorateTree(node) {
        node.flexGrow = Math.max(1e-4, node.weight * FLEX_GROW_SCALE);
        if (node.kind === "split") {
            for (const child of node.children) decorateTree(child);
        }
    }

    function nodeStyle(node, parentDir) {
        if (parentDir === "row") {
            return `flex-grow:${node.flexGrow};flex-basis:0;height:100%;min-width:0;min-height:0;`;
        }
        if (parentDir === "col") {
            return `flex-grow:${node.flexGrow};flex-basis:0;width:100%;min-width:0;min-height:0;`;
        }
        return "width:100%;height:100%;min-width:0;min-height:0;";
    }

    let storageModel = $derived.by(() => {
        if (!hasNewStats) return null;
        const defs = [
            {
                key: "subjects",
                d: stats.subjects,
                entriesLabel: "stats.subjectEntries",
                imagesLabel: "stats.subjectImages",
                imageSectionLabel: "stats.subjectEntryImages",
                albumsLabel: null,
                jsonColor: "var(--wb-primary)",
                imageColor: "var(--wb-tier-gold)"
            },
            {
                key: "characters",
                d: stats.characters,
                entriesLabel: "stats.characterEntries",
                imagesLabel: "stats.characterImages",
                imageSectionLabel: "stats.characterEntryImages",
                albumsLabel: "stats.characterAlbums",
                jsonColor: "var(--wb-tier-blue)",
                imageColor: "var(--wb-tier-purple)"
            },
            {
                key: "persons",
                d: stats.persons,
                entriesLabel: "stats.personEntries",
                imagesLabel: "stats.personImages",
                imageSectionLabel: "stats.personEntryImages",
                albumsLabel: "stats.personAlbums",
                jsonColor: "var(--wb-tier-green)",
                imageColor: "var(--wb-warning)"
            }
        ];
        const totalBytes = defs.reduce(
            (sum, def) => sum + num(def.d && def.d.storage_bytes),
            0
        );
        const mapItems = [];
        const jsonRows = [];
        const imageRows = [];
        const makeSegments = (pairs) => {
            const segs = pairs
                .map((p) => ({
                    key: p.key,
                    label: sizeTitle(p.key),
                    bytes: num(p.bytes),
                    files: num(p.files),
                    color: sizeColor(p.key)
                }))
                .filter((s) => s.bytes > 0);
            segs.forEach((s) => {
                s.percentText = formatPercent(s.bytes, totalBytes);
                s.barWidth =
                    (totalBytes > 0
                        ? Math.min(100, (s.bytes * 100) / totalBytes)
                        : 0
                    ).toFixed(2) + "%";
            });
            return segs;
        };
        const makeRow = (row) => ({
            ...row,
            percentText: formatPercent(row.bytes, totalBytes),
            barWidth:
                (totalBytes > 0
                    ? Math.min(100, (num(row.bytes) * 100) / totalBytes)
                    : 0
                ).toFixed(2) + "%",
            valueText: formatBytes(row.bytes)
        });
        for (const def of defs) {
            const d = def.d || {};
            const jsonBytes = num(d.json_storage_bytes);
            if (jsonBytes > 0) {
                const label = window.wb.t(def.entriesLabel);
                const detail = window.wb.t("stats.entryTooltipDetail", {
                    entities: formatNumber(num(d.count)),
                    relations: formatNumber(num(d.relations))
                });
                const countLine = window.wb.t("stats.tileEntityRelations", {
                    entities: formatNumber(num(d.count)),
                    relations: formatNumber(num(d.relations))
                });
                const row = makeRow({
                    key: def.key + "-json",
                    parentKey: def.key + "-json",
                    depth: 0,
                    label,
                    bytes: jsonBytes,
                    detail,
                    color: def.jsonColor
                });
                jsonRows.push(row);
                mapItems.push({
                    key: row.key,
                    label,
                    bytes: row.bytes,
                    percentText: row.percentText,
                    barWidth: row.barWidth,
                    color: row.color,
                    detail,
                    countLine
                });
            }

            const img = d.images || {};
            const by = img.by_size || {};
            const byBytes = img.by_size_bytes || {};
            const albums = d.albums || null;
            const ap = (albums && albums.photos) || {};
            const apBy = ap.by_size || {};
            const apByBytes = ap.by_size_bytes || {};
            const normalFiles = num(img.files);
            const albumFiles = num(ap.files);
            const normalBytes =
                num(img.storage_bytes) ||
                num(byBytes.large) + num(byBytes.grid) + num(byBytes.small);
            const albumBytes =
                num(ap.storage_bytes) ||
                num(apByBytes.large) +
                    num(apByBytes.grid) +
                    num(apByBytes.small);
            const imageBytes = normalBytes + albumBytes;
            if (imageBytes <= 0) continue;

            const imageLabel = window.wb.t(def.imagesLabel);
            const totalFiles = normalFiles + albumFiles;
            const imageDetail =
                albumBytes > 0 || albumFiles > 0
                    ? window.wb.t("stats.normalAlbumFiles", {
                          normal: formatNumber(normalFiles),
                          album: formatNumber(albumFiles)
                      })
                    : window.wb.t("stats.filesCount", {
                          count: formatNumber(totalFiles)
                      });
            const imageSegments = makeSegments([
                {
                    key: "large",
                    bytes: num(byBytes.large),
                    files: num(by.large)
                },
                {
                    key: "grid",
                    bytes: num(byBytes.grid),
                    files: num(by.grid)
                },
                {
                    key: "small",
                    bytes: num(byBytes.small),
                    files: num(by.small)
                }
            ]);
            const imageCountLine = window.wb.t("stats.tileFileCount", {
                count: formatNumber(totalFiles)
            });
            const sectionCountLine = window.wb.t("stats.tileFileCount", {
                count: formatNumber(normalFiles)
            });
            const mainRow = makeRow({
                key: def.key + "-images",
                parentKey: def.key + "-images",
                depth: 0,
                label: imageLabel,
                bytes: imageBytes,
                detail: imageDetail,
                color: def.imageColor,
                segments: imageSegments
            });
            imageRows.push(mainRow);

            let albumInfo = null;
            if (
                def.albumsLabel &&
                (albumBytes > 0 || num(albums && albums.count) > 0)
            ) {
                const albumSegments = makeSegments([
                    {
                        key: "large",
                        bytes: num(apByBytes.large),
                        files: num(apBy.large)
                    },
                    {
                        key: "grid",
                        bytes: num(apByBytes.grid),
                        files: num(apBy.grid)
                    }
                ]);
                const albumDetail = window.wb.t("stats.albumRowDetail", {
                    count: formatNumber(num(albums && albums.count)),
                    photos: formatNumber(num(ap.ids))
                });
                albumInfo = {
                    label: window.wb.t(def.albumsLabel),
                    bytes: albumBytes,
                    percentText: formatPercent(albumBytes, totalBytes),
                    detail: albumDetail,
                    segments: albumSegments
                };
                imageRows.push(
                    makeRow({
                        key: def.key + "-albums",
                        parentKey: def.key + "-images",
                        depth: 1,
                        label: albumInfo.label,
                        bytes: albumBytes,
                        detail: albumDetail,
                        color: def.imageColor,
                        segments: albumSegments
                    })
                );
            }

            mapItems.push({
                key: mainRow.key,
                label: imageLabel,
                bytes: mainRow.bytes,
                percentText: mainRow.percentText,
                barWidth: mainRow.barWidth,
                color: mainRow.color,
                detail: imageDetail,
                countLine: imageCountLine,
                sectionTitle: window.wb.t(def.imageSectionLabel),
                sectionBytes: normalBytes,
                sectionPercentText: formatPercent(normalBytes, totalBytes),
                sectionCountLine,
                segments: imageSegments,
                album: albumInfo
            });
        }

        return { totalBytes, mapItems, jsonRows, imageRows };
    });

    let mapItems = $derived(storageModel ? storageModel.mapItems : []);
    let totalStorageBytes = $derived(
        storageModel ? storageModel.totalBytes : 0
    );

    let mapTree = $derived.by(() => {
        if (!mapItems.length) return null;
        const w = mapW > 0 ? mapW : 480;
        const h = mapH > 0 ? mapH : 96;
        const total = mapItems.reduce((sum, it) => sum + num(it.bytes), 0);
        const minShare = w < 560 ? 0.09 : 0.04;
        const minValue = total * minShare;
        const items = mapItems.map((it) => ({
            ...it,
            value: Math.max(num(it.bytes), minValue > 0 ? minValue : 1)
        }));
        return layoutTreemap(items, w, h);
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

    onMount(function () {
        const onDocClick = function () {
            setTimeout(function () {
                if (pinnedKey && !window.wb.isTooltipPinned()) {
                    pinnedKey = "";
                }
            }, 0);
        };
        document.addEventListener("click", onDocClick);
        return function () {
            document.removeEventListener("click", onDocClick);
        };
    });

    onDestroy(function () {
        window.wb.closeTooltip();
    });
</script>

{#snippet sortHeader(label, key, cls, short, order)}
    <div
        class="wb-hover-highlight {cls} py-1.5 md:py-0 text-center cursor-pointer select-none rounded-control hover:text-text {sortKey ===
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

{#snippet mapNode(node, parentDir)}
    {#if node.kind === "split"}
        <div
            class="flex min-h-0 min-w-0 {node.dir === 'row'
                ? 'flex-row'
                : 'flex-col'}"
            style={nodeStyle(node, parentDir)}
        >
            {#each node.children as child}
                {@render mapNode(child, node.dir)}
            {/each}
        </div>
    {:else}
        <div
            class="stats-storage-tile min-h-0 min-w-0 p-[2px] cursor-pointer"
            style={nodeStyle(node, parentDir)}
            role="button"
            tabindex="0"
            aria-label="{node.item.label}: {formatBytes(node.item.bytes)} {node
                .item.percentText}"
            onmouseenter={(e) => {
                hoverTile(node.item.key);
                showItemTip(e, node.item);
            }}
            onmouseleave={() => {
                clearHover();
                hideTip();
            }}
            onclick={(e) => toggleItemTip(e, node.item)}
            onkeydown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                    e.preventDefault();
                    toggleItemTip(e, node.item);
                }
            }}
        >
            <div
                class="flex h-full w-full min-w-0 flex-col justify-between overflow-hidden rounded-chip"
                style="padding:5px 7px;background:color-mix(in srgb, {node.item
                    .color} {highlightKey === node.item.key
                    ? 30
                    : 16}%, var(--wb-surface));border:1px solid color-mix(in srgb, {node
                    .item.color} {highlightKey === node.item.key
                    ? 72
                    : 28}%, var(--wb-surface));opacity:{highlightKey &&
                highlightKey !== node.item.key
                    ? 0.55
                    : 1}"
            >
                {#if showTileLabel(node)}
                    <div
                        class="min-w-0 whitespace-nowrap text-xs font-medium leading-tight"
                    >
                        {node.item.label}
                    </div>
                {/if}
                {#if showTilePercent(node)}
                    <div class="flex min-w-0 flex-col">
                        <div
                            class="whitespace-nowrap font-mono text-sm font-semibold leading-tight"
                        >
                            {node.item.percentText}
                        </div>
                        {#if showTileSize(node)}
                            <div
                                class="whitespace-nowrap font-mono text-xs leading-tight text-sub"
                            >
                                {window.wb.t("stats.occupies", {
                                    size: formatBytes(node.item.bytes)
                                })}
                            </div>
                        {/if}
                        {#if showTileCount(node)}
                            <div
                                class="whitespace-nowrap font-mono text-xs leading-tight text-sub"
                            >
                                {node.item.countLine}
                            </div>
                        {/if}
                    </div>
                {/if}
            </div>
        </div>
    {/if}
{/snippet}

{#if !blocked}
    <div class="fade-in">
        {#if hasNewStats && storageModel}
            <div class="flex flex-wrap items-end justify-between gap-2 mb-3">
                <div class="wb-section-title">
                    <span class="wb-section-bar" aria-hidden="true"></span>
                    <h2 class="wb-section-title-label">
                        {window.wb.t("stats.overview")}
                    </h2>
                </div>
                {#if stats.generated_at}
                    <span class="text-xs text-sub font-mono">
                        {window.wb.t("stats.generatedAt", {
                            time: formatTime(stats.generated_at)
                        })}
                    </span>
                {/if}
            </div>
            <div
                id="stats-dash"
                class="wb-card w-full min-w-0 mb-3"
                style="--wb-card-bg:var(--wb-surface);--wb-card-padding:0;border-radius:var(--radius-control)"
            >
                <div
                    class="h-[340px] min-[560px]:h-[200px] w-full overflow-hidden p-2"
                    bind:clientWidth={mapW}
                    bind:clientHeight={mapH}
                >
                    {#if mapTree}
                        {@render mapNode(mapTree, "")}
                    {:else}
                        <div
                            class="flex h-full items-center justify-center text-xs text-sub"
                        >
                            {window.wb.t("common.noData")}
                        </div>
                    {/if}
                </div>

                <div class="border-t border-bord-light px-4 py-2.5">
                    <div
                        class="stats-footer-outer"
                        bind:clientWidth={footerRowW}
                        style="--footer-gap:{footerLayout.gap}px;--footer-line-1:{footerLayout.line1}px;--footer-line-2:{footerLayout.line2}px"
                    >
                        <div
                            class="stats-footer-row flex flex-col gap-y-1 text-xs font-mono text-sub"
                        >
                            <span
                                class="whitespace-nowrap"
                                bind:clientWidth={footerW1}
                            >
                                {window.wb.t("stats.totalStorageLine", {
                                    size: formatBytes(totalStorageBytes)
                                })}
                            </span>
                            <span
                                class="whitespace-nowrap"
                                bind:clientWidth={footerW2}
                            >
                                {window.wb.t("stats.eloLine", {
                                    comparisons: formatNumber(
                                        stats.elo_comparisons
                                    ),
                                    participants: formatNumber(stats.elo_scores)
                                })}
                            </span>
                            <span
                                class="whitespace-nowrap"
                                bind:clientWidth={footerW3}
                                role="img"
                                aria-label={window.wb.t("stats.trackerLine", {
                                    trackers: (stats.trackers || []).length,
                                    total: formatNumber(stats.tracker_total)
                                })}
                                onmouseenter={(e) => showTrackerTip(e)}
                                onmouseleave={hideTip}
                            >
                                {window.wb.t("stats.trackerLine", {
                                    trackers: (stats.trackers || []).length,
                                    total: formatNumber(stats.tracker_total)
                                })}
                            </span>
                        </div>
                        <span
                            class="stats-footer-line stats-footer-line-1"
                            aria-hidden="true"
                        ></span>
                        <span
                            class="stats-footer-line stats-footer-line-2"
                            aria-hidden="true"
                        ></span>
                    </div>
                </div>
            </div>
        {:else if stats}
            <div class="wb-section-title mb-3">
                <span class="wb-section-bar" aria-hidden="true"></span>
                <h2 class="wb-section-title-label">
                    {window.wb.t("stats.overview")}
                </h2>
            </div>
            <div
                id="stats-dash"
                class="grid grid-cols-1 min-[500px]:grid-cols-2 min-[700px]:grid-cols-4 gap-3 mb-6 text-xs text-sub"
            >
                {#each cards as c}
                    <div
                        class="wb-card w-full min-w-0 flex items-center"
                        style="--wb-card-bg:var(--wb-surface);--wb-card-padding:0.75rem"
                    >
                        <div class="min-w-0 flex-1">
                            <div class="wb-card-subtitle">{c.label}</div>
                            <div class="text-lg font-bold mt-1 truncate">
                                {c.value}
                            </div>
                            {#if c.sub}
                                <div class="wb-card-subtitle mt-0.5">
                                    {c.sub}
                                </div>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}

        <div class="wb-section-title mb-3">
            <span class="wb-section-bar" aria-hidden="true"></span>
            <h2 class="wb-section-title-label">
                {window.wb.t("stats.rankingHeading")}
            </h2>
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
                        window.wb.t("subject.bangumiRating"),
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
                        {window.wb.t("common.noData")}
                    </div>
                {/if}
                {#each sorted as it, i (it.id + (it._orphan ? "-o" : ""))}
                    <StatsRow
                        {it}
                        index={i}
                        {sortKey}
                        {colOrder}
                        {myRates}
                        {orphanNames}
                    />
                {/each}
            {/if}
        </div>
    </div>
{/if}
