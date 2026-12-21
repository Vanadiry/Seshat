<script>
    import { onMount } from "svelte";
    import SectionTitle from "../subject/SectionTitle.svelte";

    const API_BASE = window.BACKEND_URL || "/api";

    const TYPE_LABELS = {
        subjects: window.wb.t("search.typeSubjects"),
        characters: window.wb.t("search.typeCharacters"),
        persons: window.wb.t("search.typePersons"),
        tags: window.wb.t("search.typeTags")
    };
    const TYPE_LINKS = {
        subjects: "/subject?id=",
        characters: "/character?id=",
        persons: "/person?id="
    };
    const TYPE_IMAGES = {
        subjects: "subject",
        characters: "character",
        persons: "person"
    };

    let keyword = $state("");
    let started = $state(false);
    let searching = $state(false);
    let noResults = $state(false);
    let sections = $state([]);
    let currentKeyword = $state("");
    let tagsVisible = $state(true);
    let typeChecks = $state({
        subjects: true,
        characters: true,
        persons: false,
        tags: false
    });

    let abort = null;
    let seq = 0;

    let selectedTypes = $derived(
        ["subjects", "characters", "persons", "tags"].filter(function (t) {
            if (t === "tags" && !tagsVisible) return false;
            return typeChecks[t];
        })
    );

    function toggleType(type, event) {
        if (!typeChecks[type] && selectedTypes.length <= 1) {
            if (event && event.currentTarget) {
                event.currentTarget.checked = true;
            }
            return;
        }
        typeChecks = { ...typeChecks, [type]: !typeChecks[type] };
        seq++;
        if (abort) {
            abort.abort();
            abort = null;
        }
    }

    async function searchType(type, q, signal) {
        var body = { keyword: q };
        if (type === "subjects") body.filter = { type: [2] };
        var resp = await fetch(API_BASE + "/v0/search/" + type, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body),
            signal: signal
        });
        if (!resp.ok) throw new Error("search failed");
        var d = await resp.json();
        if (!d || !Array.isArray(d.data)) throw new Error("bad response");
        return {
            data: d.data,
            total: typeof d.total === "number" ? d.total : d.data.length
        };
    }

    async function doSearch() {
        var q = keyword.trim();
        if (!q) return;
        var types = selectedTypes;
        if (!types.length) return;
        started = true;
        searching = true;
        noResults = false;
        sections = [];
        if (abort) abort.abort();
        var ctl = new AbortController();
        abort = ctl;
        var mySeq = ++seq;
        var settled = await Promise.allSettled(
            types.map(function (type) {
                return searchType(type, q, ctl.signal);
            })
        );
        if (mySeq !== seq) return;
        var next = [];
        for (var i = 0; i < settled.length; i++) {
            var type = types[i];
            var r = settled[i];
            if (r.status === "fulfilled") {
                if (r.value.data.length) {
                    next.push({
                        type: type,
                        data: r.value.data,
                        total: r.value.total
                    });
                }
            } else if (!r.reason || r.reason.name !== "AbortError") {
                next.push({ type: type, error: true });
            }
        }
        sections = next;
        noResults = next.length === 0;
        currentKeyword = q;
        searching = false;
    }

    function sectionCount(section) {
        return section.total > section.data.length
            ? "500+"
            : String(section.total);
    }

    function resultMedia(type, id) {
        return (
            '<img src="' +
            window.wb.escapeAttr(window.img(type, id, "grid")) +
            '" alt="" draggable="false" data-fallback-kind="' +
            window.wb.escapeAttr(type) +
            '" data-fallback-id="' +
            window.wb.escapeAttr(id) +
            '">'
        );
    }

    function bindResultImages(node) {
        function run() {
            node.querySelectorAll("img[data-fallback-kind]").forEach(
                function (img) {
                    if (img.dataset.fallbackReady) return;
                    img.dataset.fallbackReady = "1";
                    window.attachImgFallback(
                        img,
                        img.dataset.fallbackKind,
                        Number(img.dataset.fallbackId),
                        "grid"
                    );
                }
            );
        }
        run();
        const observer = new MutationObserver(run);
        observer.observe(node, { childList: true, subtree: true });
        return {
            destroy() {
                observer.disconnect();
            }
        };
    }

    function resultCard(type, it, q) {
        if (type === "tags") {
            return window.wb.card({
                href: "/tag?tag=" + encodeURIComponent(it.name),
                title: it.name,
                subtitle: window.wb.t("search.countEntries", {
                    count: it.count
                }),
                highlight: q,
                lineChars: 40,
                bordered: true,
                className: "fade-in wb-hover-border cursor-pointer"
            });
        }
        const primary = window.primaryName(it.name, it.name_cn);
        const sub = window.subName(it.name, it.name_cn);
        let detail;
        if (
            it.match &&
            (it.match.field === "infobox" || it.match.field === "summary")
        ) {
            detail =
                (it.match.field === "summary"
                    ? window.wb.t("search.summary")
                    : it.match.key || window.wb.t("search.info")) +
                "：" +
                (it.match.text || "");
        }
        return window.wb.card({
            href: TYPE_LINKS[type] + it.id,
            media: resultMedia(TYPE_IMAGES[type], it.id),
            title: primary,
            subtitle: sub || undefined,
            detail: detail,
            trailing: "#" + it.id,
            highlight: q,
            lines: { detail: 1 },
            lineChars: 40,
            bordered: true,
            className: "fade-in wb-hover-border cursor-pointer"
        });
    }

    onMount(function () {
        (async function () {
            await window.capabilitiesReady();
            if (window.resolve("tags") === "hidden") {
                tagsVisible = false;
                typeChecks = { ...typeChecks, tags: false };
            }
            var q = new URLSearchParams(location.search).get("q");
            if (q) {
                keyword = q;
                doSearch();
            }
        })();
    });
</script>


<div id="search-area" style="margin-top:{started ? '0' : '25vh'}">
    <div class="flex items-stretch gap-2">
        <!-- svelte-ignore a11y_autofocus -->
        <input
            id="q"
            placeholder={window.wb.t("search.placeholder")}
            class="wb-input wb-input-lg flex-1 min-w-0"
            autofocus
            bind:value={keyword}
            onkeydown={(e) => {
                if (e.key === "Enter") doSearch();
            }}
        />
        <button
            type="button"
            onclick={doSearch}
            class="bg-pink-solid text-white font-semibold cursor-pointer border-0 hover:opacity-90 shrink-0 h-10 rounded-control"
            style="width: 72px"
        >
            {window.wb.t("nav.search")}
        </button>
    </div>
    <div
        id="search-types"
        class="mt-3 flex flex-wrap items-center justify-center gap-x-5 gap-y-2 text-sm text-sub"
    >
        {#each [["subjects", window.wb.t("search.typeSubjects")], ["characters", window.wb.t("search.typeCharacters")], ["persons", window.wb.t("search.typePersons")], ["tags", window.wb.t("search.typeTags")]] as [key, label]}
            <label
                class="flex items-center gap-1.5 py-1.5 cursor-pointer select-none {key ===
                    'tags' && !tagsVisible
                    ? 'hidden'
                    : ''}"
            >
                <input
                    type="checkbox"
                    checked={typeChecks[key]}
                    onchange={(e) => toggleType(key, e)}
                    class="cursor-pointer"
                    style="accent-color: var(--c-pink)"
                />
                {label}
            </label>
        {/each}
    </div>
</div>

<div id="results" class="mt-6" use:bindResultImages>
    {#if searching}
        <div class="text-center py-10 text-sub">
            <span class="spin"></span>{window.wb.t("search.searching")}
        </div>
    {:else if noResults}
        <div class="text-center py-16 text-sub">
            {window.wb.t("search.noResults")}
        </div>
    {:else}
        {#each sections as section}
            <div class="mb-6">
                {#if section.error}
                    <SectionTitle text={TYPE_LABELS[section.type]} />
                    <div class="text-center py-6 text-sub">
                        {window.wb.t("search.error")}
                    </div>
                {:else}
                    <SectionTitle
                        text={TYPE_LABELS[section.type]}
                        extra={'<span class="text-xs text-sub">(' +
                            sectionCount(section) +
                            ")</span>"}
                    />
                    <div class="flex flex-col gap-1">
                        {#each section.data as it (it.id != null ? it.id : it.name)}
                            {@html resultCard(section.type, it, currentKeyword)}
                        {/each}
                    </div>
                {/if}
            </div>
        {/each}
    {/if}
</div>
