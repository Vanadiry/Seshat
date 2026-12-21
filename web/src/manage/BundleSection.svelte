<script>
    import { onMount } from "svelte";
    import { get } from "svelte/store";
    import TrackerPicker from "./TrackerPicker.svelte";
    import {
        API_BASE,
        bundleSource,
        bundleIds,
        bundleTrackerIds,
        bundleTrackerText,
        bundleDescription,
        bundleExportStatus,
        bundleImportStatus,
        bundleTaskId,
        loadTrackers,
        splitIDs,
        splitList
    } from "./store.js";

    let visible = window.resolve("bundle") !== "hidden";

    let importing = $state(false);
    let trackerStatus = $state("");
    let fileInput = $state(null);

    let showTrackerPicker = $derived($bundleSource === "trackers");

    async function ensureTrackers() {
        trackerStatus = window.wb.t("common.loading");
        await loadTrackers(false);
        trackerStatus = "";
    }

    function setSource(value) {
        bundleSource.set(value);
        if (value === "trackers") ensureTrackers();
    }

    function onTracker(id, checked) {
        const next = { ...$bundleTrackerIds };
        if (checked) next[id] = true;
        else delete next[id];
        bundleTrackerIds.set(next);
    }

    let exporting = $state(false);
    let exportAbort = null;

    async function doExport(body) {
        bundleExportStatus.set(window.wb.t("bundle.exporting"));
        exporting = true;
        exportAbort = new AbortController();
        try {
            const res = await fetch(API_BASE + "/v0/bundle/export", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(body),
                signal: exportAbort.signal
            });
            const d = await window.readJSON(res);
            if (!res.ok || !d) {
                window.showError(window.errText(d, res.status));
                bundleExportStatus.set(window.wb.t("bundle.exportFailed"));
                return;
            }
            const lines = [
                window.wb.t("bundle.exported", { filename: d.filename })
            ];
            if (d.counts) {
                lines.push(
                    window.wb.t("bundle.summary", {
                        subjects: d.counts.subjects,
                        characters: d.counts.characters,
                        persons: d.counts.persons,
                        images: d.counts.images
                    })
                );
            }
            lines.push(window.wb.t("bundle.path", { path: d.path }));
            bundleExportStatus.set(lines.join("\n"));
            window.showSuccess(
                window.wb.t("bundle.exported", { filename: d.filename })
            );
        } catch (e) {
            if (e && e.name === "AbortError") {
                bundleExportStatus.set(window.wb.t("bundle.exportAborted"));
                return;
            }
            window.showError(window.wb.t("bundle.exportFailed"));
            bundleExportStatus.set(window.wb.t("bundle.exportFailed"));
        } finally {
            exporting = false;
            exportAbort = null;
        }
    }

    function cancelExport() {
        if (exportAbort) exportAbort.abort();
    }

    function requestExport() {
        const source = $bundleSource;
        const body = {
            source: source,
            description: $bundleDescription.trim()
        };
        const lines = [
            window.wb.t("bundle.source", {
                source:
                    source === "ids"
                        ? window.wb.t("bundle.sourceIDs")
                        : window.wb.t("bundle.sourceTrackers")
            })
        ];
        if (source === "ids") {
            body.ids = splitIDs($bundleIds);
            if (!body.ids.length) {
                window.showError(window.wb.t("bundle.idsEmpty"));
                return;
            }
            lines.push(
                "ID：" + body.ids.join(window.wb.t("common.listSeparator"))
            );
        } else {
            const trackers = [];
            const seen = {};
            const selected = Object.keys($bundleTrackerIds);
            for (let i = 0; i < selected.length; i++) {
                if (!seen[selected[i]]) {
                    seen[selected[i]] = true;
                    trackers.push(selected[i]);
                }
            }
            const manual = splitList($bundleTrackerText);
            for (let i = 0; i < manual.length; i++) {
                if (!seen[manual[i]]) {
                    seen[manual[i]] = true;
                    trackers.push(manual[i]);
                }
            }
            body.trackers = trackers;
            if (!trackers.length) {
                window.showError(window.wb.t("bundle.noTracker"));
                return;
            }
            for (let i = 0; i < trackers.length; i++) {
                if (!/^[a-zA-Z0-9_-]+$/.test(trackers[i])) {
                    window.showError(window.wb.t("errors.invalidTrackerName"));
                    return;
                }
            }
            lines.push(
                "Tracker：" + trackers.join(window.wb.t("common.listSeparator"))
            );
        }
        if (body.description)
            lines.push(
                window.wb.t("bundle.description", {
                    description: body.description
                })
            );
        lines.push(window.wb.t("bundle.confirmExport"));
        window.confirmDialog(
            lines.join("\n"),
            function () {
                doExport(body);
            },
            {
                title: window.wb.t("bundle.exportTitle"),
                okText: window.wb.t("bundle.exportOk")
            }
        );
    }

    function uploadBundle(file) {
        return new Promise(function (resolve, reject) {
            const xhr = new XMLHttpRequest();
            xhr.open("POST", API_BASE + "/v0/bundle/import");
            xhr.setRequestHeader("Content-Type", "application/x-tar");
            if (
                window.API_TOKEN &&
                (API_BASE.indexOf("/api") === 0 ||
                    API_BASE.indexOf(location.origin + "/api") === 0)
            ) {
                xhr.setRequestHeader("X-Seshat-Token", window.API_TOKEN);
            }
            xhr.upload.onprogress = function (e) {
                if (!e.lengthComputable || !e.total) return;
                bundleImportStatus.set(
                    window.wb.t("bundle.uploading", {
                        percent: Math.round((e.loaded / e.total) * 100)
                    })
                );
            };
            xhr.onload = function () {
                let d = null;
                try {
                    d = JSON.parse(xhr.responseText);
                } catch (_) {
                    d = null;
                }
                resolve({
                    ok: xhr.status >= 200 && xhr.status < 300,
                    status: xhr.status,
                    data: d
                });
            };
            xhr.onerror = function () {
                reject(new Error("network"));
            };
            xhr.send(file);
        });
    }

    async function startImport(file) {
        importing = true;
        bundleImportStatus.set(window.wb.t("bundle.uploadingZero"));
        try {
            const res = await uploadBundle(file);
            if (!res.ok || !res.data) {
                window.showError(window.errText(res.data, res.status));
                bundleImportStatus.set(window.wb.t("bundle.importFailed"));
                importing = false;
                return;
            }
            if (res.data.task_id) {
                bundleTaskId.set(res.data.task_id);
                bundleImportStatus.set(window.wb.t("bundle.importing"));
                window.startProgress(res.data.task_id);
            } else {
                bundleImportStatus.set(window.wb.t("bundle.importStarted"));
                importing = false;
            }
        } catch (_) {
            window.showError(window.wb.t("bundle.importFailed"));
            bundleImportStatus.set(window.wb.t("bundle.importFailed"));
            importing = false;
        }
    }

    function chooseFile() {
        if (fileInput) fileInput.click();
    }

    function onFileChange(e) {
        const input = e.currentTarget;
        const file = input.files && input.files[0];
        if (!file) return;
        if (!/\.tar$/i.test(file.name)) {
            window.showError(window.wb.t("bundle.noTar"));
            input.value = "";
            return;
        }
        if (file.size > 1024 * 1024 * 1024) {
            window.showError(window.wb.t("bundle.tooLarge"));
            input.value = "";
            return;
        }
        bundleImportStatus.set(
            file.name + "，" + Math.round(file.size / 1024) + " KB"
        );
        window.confirmDialog(
            window.wb.t("bundle.confirmImport", { name: file.name }),
            function () {
                startImport(file);
            },
            {
                title: window.wb.t("bundle.importTitle"),
                okText: window.wb.t("bundle.importOk"),
                danger: true
            }
        );
    }

    onMount(function () {
        function onProgress(e) {
            const taskId = get(bundleTaskId);
            if (!taskId || e.detail.id !== taskId) return;
            const d = e.detail.data || {};
            if (
                d.step === "complete" ||
                d.step === "done" ||
                d.step === "error" ||
                d.step === "cancelled"
            ) {
                bundleImportStatus.set(
                    d.step === "error"
                        ? window.wb.t("bundle.importFailed")
                        : d.step === "cancelled"
                          ? window.wb.t("bundle.importAborted")
                          : window.wb.t("bundle.importDone")
                );
                bundleTaskId.set("");
                importing = false;
            }
        }
        function onError(e) {
            const taskId = get(bundleTaskId);
            if (!taskId || e.detail.id !== taskId) return;
            bundleImportStatus.set(window.wb.t("bundle.importFailed"));
            bundleTaskId.set("");
            importing = false;
        }
        window.addEventListener("seshat:task-progress", onProgress);
        window.addEventListener("seshat:task-error", onError);
        return function () {
            window.removeEventListener("seshat:task-progress", onProgress);
            window.removeEventListener("seshat:task-error", onError);
        };
    });
</script>

{#if visible}
    <section class="mb-8">
        <div class="wb-section-title mb-3">
            <span class="wb-section-bar" aria-hidden="true"></span>
            <h2 class="wb-section-title-label">
                {window.wb.t("bundle.title")}
            </h2>
        </div>
        <p class="text-xs text-sub mb-3">{window.wb.t("bundle.hint")}</p>

        <div class="text-xs text-sub mb-2">
            {window.wb.t("bundle.exportSection")}
        </div>
        <div class="flex flex-col gap-2 mb-2">
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="bundle-source"
                    value="ids"
                    checked={$bundleSource === "ids"}
                    onchange={() => setSource("ids")}
                    class="radio-pink"
                />
                {window.wb.t("bundle.sourceIDs")}
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
                <input
                    type="radio"
                    name="bundle-source"
                    value="trackers"
                    checked={$bundleSource === "trackers"}
                    onchange={() => setSource("trackers")}
                    class="radio-pink"
                />
                {window.wb.t("bundle.sourceTrackers")}
            </label>
        </div>

        {#if showTrackerPicker}
            <div class="mb-2">
                <TrackerPicker
                    selected={$bundleTrackerIds}
                    onchange={onTracker}
                    emptyHint={window.wb.t("bundle.trackerEmptyHint")}
                    status={trackerStatus}
                />
            </div>
        {/if}

        <div class="flex flex-col gap-2 mb-2">
            {#if $bundleSource === "ids"}
                <input
                    value={$bundleIds}
                    oninput={(e) => bundleIds.set(e.currentTarget.value)}
                    placeholder={window.wb.t("bundle.idsPlaceholder")}
                    class="h-10 w-full px-3 py-2 rounded-control border border-bord bg-input text-sm"
                />
            {:else}
                <input
                    value={$bundleTrackerText}
                    oninput={(e) =>
                        bundleTrackerText.set(e.currentTarget.value)}
                    placeholder={window.wb.t("bundle.trackerPlaceholder")}
                    class="h-10 w-full px-3 py-2 rounded-control border border-bord bg-input text-sm"
                />
            {/if}
            <input
                value={$bundleDescription}
                oninput={(e) => bundleDescription.set(e.currentTarget.value)}
                placeholder={window.wb.t("bundle.descriptionPlaceholder")}
                class="h-10 w-full px-3 py-2 rounded-control border border-bord bg-input text-sm"
            />
            <div class="flex gap-2">
                <button
                    type="button"
                    onclick={requestExport}
                    disabled={exporting}
                    class="h-10 flex-1 px-4 py-2 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text disabled:opacity-50 disabled:cursor-default"
                >
                    {window.wb.t("bundle.exportButton")}
                </button>
                {#if exporting}
                    <button
                        type="button"
                        onclick={cancelExport}
                        class="h-10 shrink-0 px-4 py-2 rounded-control border border-[#dc2626] bg-transparent text-[#dc2626] text-sm cursor-pointer hover:bg-pink-bg"
                    >
                        {window.wb.t("common.cancel")}
                    </button>
                {/if}
            </div>
            <div class="text-xs text-sub whitespace-pre-line break-all">
                {$bundleExportStatus}
            </div>
        </div>

        <div class="text-xs text-sub mb-2">
            {window.wb.t("bundle.importSection")}
        </div>
        <input
            bind:this={fileInput}
            type="file"
            accept=".tar,application/x-tar"
            class="hidden"
            onchange={onFileChange}
        />
        <button
            type="button"
            onclick={chooseFile}
            disabled={importing}
            class="h-10 w-full px-4 py-2 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text"
        >
            {window.wb.t("bundle.importButton")}
        </button>
        <div class="text-xs text-sub mt-2">{$bundleImportStatus}</div>
    </section>
{/if}
