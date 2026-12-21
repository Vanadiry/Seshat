<script>
    import { onMount } from "svelte";
    import { get } from "svelte/store";
    import TrackerPicker from "./TrackerPicker.svelte";
    import {
        API_BASE,
        trackers,
        trackersLoaded,
        fetchIds,
        fetchSource,
        fetchJson,
        fetchImages,
        fetchTrackerIds,
        loadTrackers,
        splitIDs,
        splitList
    } from "./store.js";

    let visible =
        window.resolve("fetch") !== "hidden" &&
        window.resolve("task") !== "hidden";

    let manualTrackers = $state("");
    let trackerStatus = $state("");

    let showNames = $derived($fetchSource === "tracker_names");
    let showIds = $derived($fetchSource === "ids");

    async function ensureTrackers() {
        trackerStatus = window.t("common.loading");
        await loadTrackers(false);
        trackerStatus = "";
    }

    function setSource(value) {
        fetchSource.set(value);
        if (value === "tracker_names") ensureTrackers();
    }

    function onTracker(id, checked) {
        const next = { ...$fetchTrackerIds };
        if (checked) next[id] = true;
        else delete next[id];
        fetchTrackerIds.set(next);
    }

    function buildBody() {
        const source = $fetchSource;
        const body = {
            source: source,
            json: $fetchJson,
            images: $fetchImages
        };
        if (source === "tracker_names") {
            const names = [];
            const seen = {};
            const selected = Object.keys($fetchTrackerIds);
            for (let i = 0; i < selected.length; i++) {
                if (!seen[selected[i]]) {
                    seen[selected[i]] = true;
                    names.push(selected[i]);
                }
            }
            const manual = splitList(manualTrackers);
            for (let i = 0; i < manual.length; i++) {
                if (!seen[manual[i]]) {
                    seen[manual[i]] = true;
                    names.push(manual[i]);
                }
            }
            if (!names.length) {
                window.showError(window.t("fetch.noTracker"));
                return null;
            }
            for (let i = 0; i < names.length; i++) {
                if (!/^[a-zA-Z0-9_-]+$/.test(names[i])) {
                    window.showError(window.MSG.errInvalidTrackerName);
                    return null;
                }
            }
            const index = {};
            for (const t of $trackers) index[t.id] = t;
            if ($trackersLoaded) {
                const missing = names.filter((n) => !index[n]);
                if (missing.length) {
                    window.showError(
                        window.t("fetch.trackerNotFound", {
                            names: missing.join(
                                window.t("common.listSeparator")
                            )
                        })
                    );
                    return null;
                }
                const empty = names.filter(
                    (n) => index[n] && index[n].count === 0
                );
                if (empty.length) {
                    window.showError(
                        window.t("fetch.trackerEmptyList", {
                            names: empty.join(window.t("common.listSeparator"))
                        })
                    );
                    return null;
                }
            }
            body.names = names;
        }
        if (source === "ids") {
            body.ids = splitIDs($fetchIds);
            if (!body.ids.length) {
                window.showError(window.t("fetch.animeIDEmpty"));
                return null;
            }
        }
        return body;
    }

    function summary(body) {
        const lines = [
            window.t("fetch.sourceLabel", {
                value: {
                    tracker_new: window.t("fetch.sourceNew"),
                    tracker_all: window.t("fetch.sourceAll"),
                    tracker_names: window.t("fetch.sourceNames"),
                    ids: window.t("fetch.sourceIDs"),
                    local: window.t("fetch.sourceLocal")
                }[body.source]
            })
        ];
        if (body.names && body.names.length) {
            lines.push(
                "Tracker：" + body.names.join(window.t("common.listSeparator"))
            );
        }
        if (body.ids && body.ids.length) {
            lines.push(
                "ID：" + body.ids.join(window.t("common.listSeparator"))
            );
        }
        lines.push(
            window.t("fetch.jsonLabel", {
                value:
                    body.json === "fill"
                        ? window.t("fetch.jsonFill")
                        : window.t("fetch.jsonOverwrite")
            })
        );
        lines.push(
            window.t("fetch.imagesLabel", {
                value: {
                    none: window.t("fetch.imagesNone"),
                    fill: window.t("fetch.imagesFill"),
                    overwrite: window.t("fetch.imagesOverwrite")
                }[body.images]
            })
        );
        lines.push("");
        lines.push(window.t("fetch.confirmFetch"));
        return lines.join("\n");
    }

    async function startFetch(body) {
        const res = await fetch(API_BASE + "/v0/fetch", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body)
        });
        const d = await window.readJSON(res);
        if (!res.ok || !d) {
            window.showError(window.errText(d, res.status));
            return;
        }
        if (d.task_id) window.startProgress(d.task_id);
        else window.showInfo(window.t("fetch.nothingToProcess"));
    }

    function requestFetch() {
        const body = buildBody();
        if (!body) return;
        window.confirmDialog(
            summary(body),
            function () {
                startFetch(body);
            },
            { title: window.t("fetch.title"), okText: window.t("fetch.ok") }
        );
    }

    async function addTrackers() {
        const names = splitList(manualTrackers);
        if (!names.length) {
            window.showError(window.t("fetch.trackerIDEmpty"));
            return;
        }
        for (let i = 0; i < names.length; i++) {
            if (!/^[a-zA-Z0-9_-]+$/.test(names[i])) {
                window.showError(window.MSG.errInvalidTrackerName);
                return;
            }
        }
        window.confirmDialog(
            window.t("fetch.confirmCreateTrackers", {
                names: names.join(window.t("common.listSeparator"))
            }),
            async function () {
                let created = 0,
                    existed = 0,
                    failed = 0;
                for (let i = 0; i < names.length; i++) {
                    const r = await fetch(API_BASE + "/v0/tracker/create", {
                        method: "POST",
                        headers: { "Content-Type": "application/json" },
                        body: JSON.stringify({ id: names[i] })
                    });
                    if (r.ok) created++;
                    else if (r.status === 409) existed++;
                    else failed++;
                }
                if (failed > 0) {
                    window.showWarn(
                        window.t("fetch.addedWarn", {
                            created: created,
                            existed: existed,
                            failed: failed
                        })
                    );
                } else {
                    window.showSuccess(
                        window.t("fetch.addedDone", { created: created }) +
                            (existed > 0
                                ? window.t("fetch.addedExisting", {
                                      existed: existed
                                  })
                                : "")
                    );
                }
                manualTrackers = "";
                await loadTrackers(true);
            },
            {
                title: window.t("fetch.createTitle"),
                okText: window.t("fetch.createOk")
            }
        );
    }

    onMount(function () {
        if (showNames) ensureTrackers();
    });
</script>

{#if visible}
    <section class="mb-8 md:mb-0">
        <div class="wb-section-title mb-3">
            <span class="wb-section-bar" aria-hidden="true"></span>
            <h2 class="wb-section-title-label">{window.t("fetch.heading")}</h2>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.t("fetch.sourceHeading")}
        </div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_new"
                    checked={$fetchSource === "tracker_new"}
                    onchange={() => setSource("tracker_new")}
                    class="radio-pink"
                />
                {window.t("fetch.sourceNew")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_all"
                    checked={$fetchSource === "tracker_all"}
                    onchange={() => setSource("tracker_all")}
                    class="radio-pink"
                />
                {window.t("fetch.sourceAll")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_names"
                    checked={$fetchSource === "tracker_names"}
                    onchange={() => setSource("tracker_names")}
                    class="radio-pink"
                />
                {window.t("fetch.sourceNames")}
            </label>
            {#if showNames}
                <div class="ml-6 flex flex-col gap-2">
                    <TrackerPicker
                        selected={$fetchTrackerIds}
                        onchange={onTracker}
                        emptyHint={window.t("fetch.trackerEmptyHint")}
                        status={trackerStatus}
                    />
                    <div class="flex items-stretch gap-2">
                        <input
                            value={manualTrackers}
                            oninput={(e) =>
                                (manualTrackers = e.currentTarget.value)}
                            placeholder={window.t("fetch.trackerPlaceholder")}
                            class="h-10 flex-1 px-3 py-2 rounded-control border border-bord bg-input text-sm"
                        />
                        <button
                            type="button"
                            onclick={addTrackers}
                            title={window.t("fetch.addTracker")}
                            aria-label={window.t("fetch.addTracker")}
                            class="h-10 w-10 shrink-0 rounded-control border border-bord bg-transparent text-sub text-lg leading-none cursor-pointer hover:bg-active hover:text-text flex items-center justify-center"
                        >
                            +
                        </button>
                    </div>
                </div>
            {/if}
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="ids"
                    checked={$fetchSource === "ids"}
                    onchange={() => setSource("ids")}
                    class="radio-pink"
                />
                {window.t("fetch.sourceIDs")}
            </label>
            {#if showIds}
                <div class="ml-6">
                    <input
                        value={$fetchIds}
                        oninput={(e) => fetchIds.set(e.currentTarget.value)}
                        placeholder={window.t("fetch.idsPlaceholder")}
                        class="h-10 w-full px-3 py-2 rounded-control border border-bord bg-input text-sm"
                    />
                </div>
            {/if}
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="local"
                    checked={$fetchSource === "local"}
                    onchange={() => setSource("local")}
                    class="radio-pink"
                />
                {window.t("fetch.sourceLocal")}
            </label>
        </div>

        <div class="text-xs text-sub mb-2">{window.t("fetch.jsonHeading")}</div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-json"
                    value="fill"
                    checked={$fetchJson === "fill"}
                    onchange={() => fetchJson.set("fill")}
                    class="radio-pink"
                />
                {window.t("fetch.jsonFill")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-json"
                    value="overwrite"
                    checked={$fetchJson === "overwrite"}
                    onchange={() => fetchJson.set("overwrite")}
                    class="radio-pink"
                />
                {window.t("fetch.jsonOverwrite")}
            </label>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.t("fetch.imagesHeading")}
        </div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="none"
                    checked={$fetchImages === "none"}
                    onchange={() => fetchImages.set("none")}
                    class="radio-pink"
                />
                {window.t("fetch.imagesNone")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="fill"
                    checked={$fetchImages === "fill"}
                    onchange={() => fetchImages.set("fill")}
                    class="radio-pink"
                />
                {window.t("fetch.jsonFill")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="overwrite"
                    checked={$fetchImages === "overwrite"}
                    onchange={() => fetchImages.set("overwrite")}
                    class="radio-pink"
                />
                {window.t("fetch.imagesOverwrite")}
            </label>
        </div>

        <button
            type="button"
            onclick={requestFetch}
            class="h-10 w-full px-4 py-2 rounded-control bg-pink-solid text-white text-sm font-semibold cursor-pointer border-0 hover:opacity-90"
        >
            {window.t("fetch.ok")}
        </button>
    </section>
{/if}
