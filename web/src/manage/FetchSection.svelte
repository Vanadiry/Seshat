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
        fetchCharacterAlbum,
        fetchPersonAlbum,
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
    let photosVisible = window.resolve("photos") !== "hidden";

    async function ensureTrackers() {
        trackerStatus = window.wb.t("common.loading");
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
            images: $fetchImages,
            character_album: photosVisible ? $fetchCharacterAlbum : "none",
            person_album: photosVisible ? $fetchPersonAlbum : "none"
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
                window.showError(window.wb.t("fetch.noTracker"));
                return null;
            }
            for (let i = 0; i < names.length; i++) {
                if (!/^[a-zA-Z0-9_-]+$/.test(names[i])) {
                    window.showError(window.wb.t("errors.invalidTrackerName"));
                    return null;
                }
            }
            const index = {};
            for (const t of $trackers) index[t.id] = t;
            if ($trackersLoaded) {
                const missing = names.filter((n) => !index[n]);
                if (missing.length) {
                    window.showError(
                        window.wb.t("fetch.trackerNotFound", {
                            names: missing.join(
                                window.wb.t("common.listSeparator")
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
                        window.wb.t("fetch.trackerEmptyList", {
                            names: empty.join(
                                window.wb.t("common.listSeparator")
                            )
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
                window.showError(window.wb.t("fetch.animeIDEmpty"));
                return null;
            }
        }
        return body;
    }

    function summary(body) {
        const lines = [
            window.wb.t("fetch.sourceLabel", {
                value: {
                    tracker_new: window.wb.t("fetch.sourceNew"),
                    tracker_all: window.wb.t("fetch.sourceAll"),
                    tracker_names: window.wb.t("fetch.sourceNames"),
                    ids: window.wb.t("fetch.sourceIDs"),
                    local: window.wb.t("fetch.sourceLocal")
                }[body.source]
            })
        ];
        if (body.names && body.names.length) {
            lines.push(
                "Tracker：" +
                    body.names.join(window.wb.t("common.listSeparator"))
            );
        }
        if (body.ids && body.ids.length) {
            lines.push(
                "ID：" + body.ids.join(window.wb.t("common.listSeparator"))
            );
        }
        lines.push(
            window.wb.t("fetch.jsonLabel", {
                value:
                    body.json === "fill"
                        ? window.wb.t("fetch.jsonFill")
                        : window.wb.t("fetch.jsonOverwrite")
            })
        );
        lines.push(
            window.wb.t("fetch.imagesLabel", {
                value: {
                    none: window.wb.t("fetch.imagesNone"),
                    fill: window.wb.t("fetch.imagesFill"),
                    overwrite: window.wb.t("fetch.imagesOverwrite")
                }[body.images]
            })
        );
        if (photosVisible) {
            lines.push(
                window.wb.t("fetch.characterAlbumLabel", {
                    value: {
                        none: window.wb.t("fetch.imagesNone"),
                        fill: window.wb.t("fetch.jsonFill"),
                        overwrite: window.wb.t("fetch.characterAlbumOverwrite")
                    }[body.character_album]
                })
            );
            lines.push(
                window.wb.t("fetch.personAlbumLabel", {
                    value: {
                        none: window.wb.t("fetch.imagesNone"),
                        fill: window.wb.t("fetch.jsonFill"),
                        overwrite: window.wb.t("fetch.imagesOverwrite")
                    }[body.person_album]
                })
            );
        }
        lines.push("");
        lines.push(window.wb.t("fetch.confirmFetch"));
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
        else window.showInfo(window.wb.t("fetch.nothingToProcess"));
    }

    function requestFetch() {
        const body = buildBody();
        if (!body) return;
        window.confirmDialog(
            summary(body),
            function () {
                startFetch(body);
            },
            {
                title: window.wb.t("fetch.title"),
                okText: window.wb.t("fetch.ok")
            }
        );
    }

    async function addTrackers() {
        const names = splitList(manualTrackers);
        if (!names.length) {
            window.showError(window.wb.t("fetch.trackerIDEmpty"));
            return;
        }
        for (let i = 0; i < names.length; i++) {
            if (!/^[a-zA-Z0-9_-]+$/.test(names[i])) {
                window.showError(window.wb.t("errors.invalidTrackerName"));
                return;
            }
        }
        window.confirmDialog(
            window.wb.t("fetch.confirmCreateTrackers", {
                names: names.join(window.wb.t("common.listSeparator"))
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
                        window.wb.t("fetch.addedWarn", {
                            created: created,
                            existed: existed,
                            failed: failed
                        })
                    );
                } else {
                    window.showSuccess(
                        window.wb.t("fetch.addedDone", { created: created }) +
                            (existed > 0
                                ? window.wb.t("fetch.addedExisting", {
                                      existed: existed
                                  })
                                : "")
                    );
                }
                manualTrackers = "";
                await loadTrackers(true);
            },
            {
                title: window.wb.t("fetch.createTitle"),
                okText: window.wb.t("fetch.createOk")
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
            <h2 class="wb-section-title-label">
                {window.wb.t("fetch.heading")}
            </h2>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.wb.t("fetch.sourceHeading")}
        </div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_new"
                    checked={$fetchSource === "tracker_new"}
                    onchange={() => setSource("tracker_new")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.sourceNew")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_all"
                    checked={$fetchSource === "tracker_all"}
                    onchange={() => setSource("tracker_all")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.sourceAll")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-source"
                    value="tracker_names"
                    checked={$fetchSource === "tracker_names"}
                    onchange={() => setSource("tracker_names")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.sourceNames")}
            </label>
            {#if showNames}
                <div class="ml-6 flex flex-col gap-2">
                    <TrackerPicker
                        selected={$fetchTrackerIds}
                        onchange={onTracker}
                        emptyHint={window.wb.t("fetch.trackerEmptyHint")}
                        status={trackerStatus}
                    />
                    <div class="flex items-stretch gap-2">
                        <input
                            value={manualTrackers}
                            oninput={(e) =>
                                (manualTrackers = e.currentTarget.value)}
                            placeholder={window.wb.t(
                                "fetch.trackerPlaceholder"
                            )}
                            class="wb-input flex-1 min-w-0"
                        />
                        <button
                            type="button"
                            onclick={addTrackers}
                            title={window.wb.t("fetch.addTracker")}
                            aria-label={window.wb.t("fetch.addTracker")}
                            class="wb-btn wb-btn-outline wb-btn-square shrink-0"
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
                    class="wb-radio"
                />
                {window.wb.t("fetch.sourceIDs")}
            </label>
            {#if showIds}
                <div class="ml-6">
                    <input
                        value={$fetchIds}
                        oninput={(e) => fetchIds.set(e.currentTarget.value)}
                        placeholder={window.wb.t("fetch.idsPlaceholder")}
                        class="wb-input w-full"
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
                    class="wb-radio"
                />
                {window.wb.t("fetch.sourceLocal")}
            </label>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.wb.t("fetch.jsonHeading")}
        </div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-json"
                    value="fill"
                    checked={$fetchJson === "fill"}
                    onchange={() => fetchJson.set("fill")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.jsonFill")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-json"
                    value="overwrite"
                    checked={$fetchJson === "overwrite"}
                    onchange={() => fetchJson.set("overwrite")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.jsonOverwrite")}
            </label>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.wb.t("fetch.imagesHeading")}
        </div>
        <div class="flex flex-col gap-2 mb-3">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="none"
                    checked={$fetchImages === "none"}
                    onchange={() => fetchImages.set("none")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.imagesNone")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="fill"
                    checked={$fetchImages === "fill"}
                    onchange={() => fetchImages.set("fill")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.jsonFill")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="fetch-images"
                    value="overwrite"
                    checked={$fetchImages === "overwrite"}
                    onchange={() => fetchImages.set("overwrite")}
                    class="wb-radio"
                />
                {window.wb.t("fetch.imagesOverwrite")}
            </label>
        </div>

        {#if photosVisible}
            <div class="text-xs text-sub mb-2">
                {window.wb.t("fetch.characterAlbumHeading")}
            </div>
            <div class="flex flex-col gap-2 mb-3">
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-character-album"
                        value="none"
                        checked={$fetchCharacterAlbum === "none"}
                        onchange={() => fetchCharacterAlbum.set("none")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.imagesNone")}
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-character-album"
                        value="fill"
                        checked={$fetchCharacterAlbum === "fill"}
                        onchange={() => fetchCharacterAlbum.set("fill")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.jsonFill")}
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-character-album"
                        value="overwrite"
                        checked={$fetchCharacterAlbum === "overwrite"}
                        onchange={() => fetchCharacterAlbum.set("overwrite")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.characterAlbumOverwrite")}
                </label>
            </div>

            <div class="text-xs text-sub mb-2">
                {window.wb.t("fetch.personAlbumHeading")}
            </div>
            <div class="flex flex-col gap-2 mb-3">
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-person-album"
                        value="none"
                        checked={$fetchPersonAlbum === "none"}
                        onchange={() => fetchPersonAlbum.set("none")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.imagesNone")}
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-person-album"
                        value="fill"
                        checked={$fetchPersonAlbum === "fill"}
                        onchange={() => fetchPersonAlbum.set("fill")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.jsonFill")}
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                    <input
                        type="radio"
                        name="fetch-person-album"
                        value="overwrite"
                        checked={$fetchPersonAlbum === "overwrite"}
                        onchange={() => fetchPersonAlbum.set("overwrite")}
                        class="wb-radio"
                    />
                    {window.wb.t("fetch.imagesOverwrite")}
                </label>
            </div>
        {/if}

        <button
            type="button"
            onclick={requestFetch}
            class="wb-btn wb-btn-primary"
            style="--wb-btn-width:100%"
        >
            {window.wb.t("fetch.ok")}
        </button>
    </section>
{/if}
