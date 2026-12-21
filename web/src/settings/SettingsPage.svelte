<script>
    import { tick } from "svelte";
    import SectionTitle from "../subject/SectionTitle.svelte";

    let languages = $state([
        { code: "zh-CN", name: "简体中文" },
        { code: "en-US", name: "English" }
    ]);

    const PREFS = $derived([
        {
            key: "theme",
            label: window.wb.t("settings.theme"),
            choices: [
                { k: "auto", l: window.wb.t("settings.themeAuto") },
                { k: "dark", l: window.wb.t("settings.themeDark") },
                { k: "light", l: window.wb.t("settings.themeLight") }
            ],
            section: window.wb.t("settings.appearance")
        },
        {
            key: "theme_color",
            label: window.wb.t("settings.themeColor"),
            choices: [
                { k: "default", l: window.wb.t("settings.themeColorDefault") },
                { k: "miku", l: window.wb.t("settings.themeColorMiku") }
            ],
            section: window.wb.t("settings.appearance")
        },
        {
            key: "language",
            label: window.wb.t("settings.language"),
            choices: [
                { k: "auto", l: window.wb.t("settings.languageAuto") }
            ].concat(
                (languages || []).map(function (lang) {
                    return { k: lang.code, l: lang.name };
                })
            ),
            section: window.wb.t("settings.appearance")
        },
        {
            key: "prefer_lang",
            label: window.wb.t("settings.preferLang"),
            choices: [
                {
                    k: "original",
                    l: window.wb.t("settings.preferLangOriginal")
                },
                { k: "chinese", l: window.wb.t("settings.preferLangChinese") }
            ],
            section: window.wb.t("settings.appearance")
        },
        {
            key: "subject_sort",
            label: window.wb.t("settings.subjectSort"),
            choices: [
                { k: "elo", l: window.wb.t("settings.sortElo") },
                { k: "my", l: window.wb.t("settings.sortMy") },
                { k: "bgm_rank", l: window.wb.t("settings.sortBgm") },
                { k: "watching", l: window.wb.t("settings.sortWatching") },
                { k: "random", l: window.wb.t("settings.sortRandom") },
                { k: "none", l: window.wb.t("settings.sortNone") }
            ],
            section: window.wb.t("settings.dataBrowse")
        },
        {
            key: "auto_link_names",
            label: window.wb.t("settings.autoLinkNames"),
            choices: [
                { k: "true", l: window.wb.t("settings.on") },
                { k: "false", l: window.wb.t("settings.off") }
            ],
            section: window.wb.t("settings.dataBrowse")
        },
        {
            key: "username",
            label: window.wb.t("settings.username"),
            section: window.wb.t("settings.account")
        }
    ]);

    const CONFIG_SECTIONS = $derived([
        {
            title: window.wb.t("settings.localServer"),
            keys: [
                "bind_addr",
                "port",
                "concurrency_info",
                "concurrency_image",
                "data_home",
                "log_level"
            ],
            labels: {
                bind_addr: window.wb.t("settings.bindAddr"),
                port: window.wb.t("settings.port"),
                concurrency_info: window.wb.t("settings.concurrencyInfo"),
                concurrency_image: window.wb.t("settings.concurrencyImage"),
                data_home: window.wb.t("settings.dataHome"),
                log_level: window.wb.t("settings.logLevel")
            }
        },
        {
            title: window.wb.t("settings.upstream"),
            keys: ["base_url", "next_base_url", "user_agent"],
            labels: {
                base_url: window.wb.t("settings.baseURL"),
                next_base_url: window.wb.t("settings.nextBaseURL"),
                user_agent: window.wb.t("settings.userAgent")
            }
        },
        {
            title: window.wb.t("settings.proxy"),
            keys: ["proxy_host", "proxy_port"],
            labels: {
                proxy_host: window.wb.t("settings.proxyHost"),
                proxy_port: window.wb.t("settings.proxyPort")
            }
        },
        {
            title: window.wb.t("settings.frontend"),
            keys: [
                "backend_url",
                "fallback_url",
                "next_backend_url",
                "next_fallback_url"
            ],
            labels: {
                backend_url: window.wb.t("settings.backendURL"),
                fallback_url: window.wb.t("settings.fallbackURL"),
                next_backend_url: window.wb.t("settings.nextBackendURL"),
                next_fallback_url: window.wb.t("settings.nextFallbackURL")
            }
        },
        {
            title: window.wb.t("settings.auth"),
            keys: ["bangumi_access_token"],
            labels: {
                bangumi_access_token: window.wb.t("settings.accessToken")
            }
        }
    ]);

    let prefs = $state({});
    let config = $state({});
    let loaded = $state(false);
    let about = $state(null);
    let capsText = $state("");
    let saving = $state(false);

    let sections = $derived.by(() => {
        const map = {};
        for (const d of PREFS) {
            if (!map[d.section]) map[d.section] = [];
            map[d.section].push(d);
        }
        return Object.entries(map);
    });

    function setPref(key, value) {
        prefs = { ...prefs, [key]: value };
        if (key === "theme") {
            window.setThemePreference(value, false);
        }
        if (key === "theme_color") {
            window.setThemeColorPreference(value, false);
        }
    }

    function scrollToHash() {
        if (!location.hash) return;
        const el = document.getElementById(location.hash.slice(1));
        if (el) el.scrollIntoView();
    }

    function shortenHomePath(path) {
        return String(path || "")
            .replace(/^\/(?:Users|home)\/[^/]+/, "~")
            .replace(/^[A-Za-z]:\\Users\\[^\\]+/, "~");
    }

    function computeCaps() {
        if (!window.BACKEND_URL) {
            return window
                .capLabels(window.CAPS_ALL)
                .join(window.wb.t("settings.capsSeparator"));
        }
        if (typeof window._caps === "undefined" || !window._caps) {
            return window.wb.t("settings.capsProbing");
        }
        if (!window._caps.seshat) {
            return window.wb.t("settings.capsUnknown");
        }
        const names = window.capLabels(window._caps.features);
        return names.length
            ? names.join(window.wb.t("settings.capsSeparator"))
            : window.wb.t("settings.capsNone");
    }

    function renderAbout(info) {
        about = info;
        capsText = computeCaps();
    }

    async function loadSettings() {
        const r = await fetch("/api/v0/settings");
        const data = await r.json();
        prefs = data.prefs || {};
        config = data.config || {};
        if (Array.isArray(data.languages) && data.languages.length) {
            languages = data.languages;
        }
        window.setThemePreference(prefs.theme || "auto", true);
        window.setThemeColorPreference(prefs.theme_color || "default", true);
        loaded = true;
        await tick();
        scrollToHash();
    }

    function loadInfo() {
        window.getInstanceInfo().then(function (info) {
            if (info) renderAbout(info);
        });
        window.capabilitiesReady().then(function () {
            if (about) renderAbout(about);
        });
    }

    async function saveSettings() {
        if (saving) return;
        const oldLanguage = prefs.language || "auto";
        const updates = {};
        for (const d of PREFS) {
            updates[d.key] = prefs[d.key] !== undefined ? prefs[d.key] : "";
        }
        saving = true;
        try {
            const r = await fetch("/api/v0/settings", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(updates)
            });
            const d = await window.readJSON(r);
            if (!r.ok) {
                window.showError(window.errText(d, r.status));
                return;
            }
            if (d.error) {
                window.showError(d.error);
                return;
            }
            if (updates.theme) {
                window.setThemePreference(updates.theme, true);
            }
            if (updates.theme_color) {
                window.setThemeColorPreference(updates.theme_color, true);
            }
            if ((prefs.language || "auto") !== oldLanguage) {
                window.location.reload();
                return;
            }
            window.showSuccess(window.wb.t("settings.saved"));
            await loadSettings();
        } catch (e) {
            window.showError(
                window.wb.t("settings.saveFailed", {
                    detail: e && e.message ? e.message : String(e)
                })
            );
        } finally {
            saving = false;
        }
    }

    loadSettings();
    loadInfo();
</script>

{#snippet prefRow(d)}
    <div class="wb-kv-row focus-within:bg-active">
        <div class="wb-kv-key">
            <div class="wb-kv-label" title={d.label}>{d.label}</div>
            <div class="wb-kv-sub" title={d.key}>{d.key}</div>
        </div>
        {#if d.choices}
            <span class="wb-select w-full min-w-0">
                <select
                    id={"f-" + d.key}
                    value={prefs[d.key] !== undefined ? prefs[d.key] : ""}
                    onchange={(e) => setPref(d.key, e.currentTarget.value)}
                >
                    {#each d.choices as c}
                        <option value={c.k}>{c.l}</option>
                    {/each}
                </select>
            </span>
        {:else}
            <input
                id={"f-" + d.key}
                value={prefs[d.key] !== undefined ? prefs[d.key] : ""}
                oninput={(e) => setPref(d.key, e.currentTarget.value)}
                class="wb-input w-full min-w-0"
            />
        {/if}
    </div>
{/snippet}

<div class="fade-in">
    <div class="flex flex-col min-[800px]:flex-row gap-8">
        <div class="flex-1 min-w-0">
            <div id="settings-form">
                {#if !loaded}
                    <div class="text-center py-20 text-sub">
                        <span class="spin"></span>{window.wb.t(
                            "settings.loading"
                        )}
                    </div>
                {:else}
                    <h2 class="text-lg font-bold text-text mb-1">
                        {window.wb.t("settings.frontendSettings")}
                    </h2>
                    <p class="text-xs text-sub mb-4">
                        {window.wb.t("settings.restartHint")}
                    </p>
                    {#each sections as [section, defs]}
                        <SectionTitle
                            text={section}
                            outer="mt-6 mb-3 first:mt-0"
                            label="text-sm"
                        />
                        <div class="wb-kv-list">
                            {#each defs as d}
                                {@render prefRow(d)}
                            {/each}
                        </div>
                    {/each}
                    <button
                        type="button"
                        onclick={saveSettings}
                        disabled={saving}
                        class="wb-btn wb-btn-primary mt-6"
                        style="--wb-btn-width:100%"
                    >
                        {window.wb.t("settings.save")}
                    </button>
                {/if}
            </div>
        </div>

        <div class="hidden min-[800px]:block w-px bg-bord-light shrink-0"></div>

        <div
            class="flex-1 min-w-0 border-t border-bord-light pt-8 min-[800px]:border-0 min-[800px]:pt-0"
        >
            <div id="settings-sidebar" class="sticky sticky-below-topbar">
                <h2 class="text-lg font-bold text-text mb-1">
                    {window.wb.t("settings.backendParams")}
                </h2>
                <p class="text-xs text-sub mb-4">
                    {window.wb.t("settings.configHint")}
                </p>
                {#each CONFIG_SECTIONS as sec}
                    <SectionTitle
                        text={sec.title}
                        outer="mt-6 mb-3 first:mt-0"
                        label="text-sm"
                    />
                    <div class="wb-kv-list">
                        {#each sec.keys as k}
                            <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
                            <div class="wb-kv-row" tabindex="0">
                                <div class="wb-kv-key">
                                    <div
                                        class="wb-kv-label"
                                        title={sec.labels[k] || k}
                                    >
                                        {sec.labels[k] || k}
                                    </div>
                                    <div class="wb-kv-sub" title={k}>{k}</div>
                                </div>
                                <div
                                    class="wb-kv-value"
                                    title={config[k]
                                        ? String(config[k])
                                        : k === "data_home"
                                          ? shortenHomePath(
                                                window.SESHAT_HOME ||
                                                    "~/.vSoft/Seshat"
                                            ) + "/data"
                                          : ""}
                                >
                                    {#if config[k]}
                                        {String(config[k])}
                                    {:else if k === "data_home"}
                                        {shortenHomePath(
                                            window.SESHAT_HOME ||
                                                "~/.vSoft/Seshat"
                                        ) + "/data"}
                                    {:else}
                                        <span class="wb-kv-empty">
                                            {window.wb.t("settings.notSet")}
                                        </span>
                                    {/if}
                                </div>
                            </div>
                        {/each}
                    </div>
                {/each}
            </div>
        </div>
    </div>

    <div id="about" class="scroll-mt-20">
        {#if about}
            <footer class="wb-footer">
                <div class="wb-footer-title">
                    {about.name || "Seshat"}
                </div>
                {#if about.version || about.license || about.repository}
                    <div class="wb-footer-row">
                        {#if about.version}
                            <span class="wb-footer-text">
                                {window.wb.t("settings.version", {
                                    version: about.version
                                })}
                            </span>
                        {/if}
                        {#if about.version && (about.license || about.repository)}
                            <span class="wb-footer-separator" aria-hidden="true"
                            ></span>
                        {/if}
                        {#if about.license}
                            <span class="wb-footer-text">
                                {window.wb.t("settings.license", {
                                    license: about.license
                                })}
                            </span>
                        {/if}
                        {#if about.license && about.repository}
                            <span class="wb-footer-separator" aria-hidden="true"
                            ></span>
                        {/if}
                        {#if about.repository}
                            <a
                                href={about.repository}
                                onclick={(e) => {
                                    e.preventDefault();
                                    window.openExternalUrl(about.repository);
                                }}
                                class="wb-footer-link"
                            >
                                {window.wb.t("settings.repository")}
                            </a>
                        {/if}
                        {#if about.version || about.license || about.repository}
                            <span class="wb-footer-separator" aria-hidden="true"
                            ></span>
                        {/if}
                        <button
                            type="button"
                            onclick={() => window.openLicensesModal()}
                            class="wb-footer-link"
                        >
                            {window.wb.t("settings.thirdPartyLicenses")}
                        </button>
                    </div>
                {/if}
                <div class="wb-footer-text">
                    {window.BACKEND_URL
                        ? window.wb.t("settings.remoteCapabilities", {
                              caps: capsText
                          })
                        : window.wb.t("settings.capabilities", {
                              caps: capsText
                          })}
                </div>
                {#if about.copyright}
                    <div class="wb-footer-text">{about.copyright}</div>
                {/if}
            </footer>
        {/if}
    </div>
</div>
