<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import Badge from "./Badge.svelte";

    let { kind = "characters", id = "" } = $props();

    let photos = $state([]);
    let loading = $state(true);
    let remote = $state(false);

    $effect(() => {
        var currentKind = kind;
        var currentId = id;
        if (!currentId) {
            photos = [];
            loading = false;
            return;
        }
        var active = true;
        var path = "/p1/" + currentKind + "/" + currentId + "/photos";
        loading = true;
        (async function () {
            try {
                if (window.BACKEND_URL) {
                    await window.capabilitiesReady();
                    if (
                        window._caps &&
                        window._caps.seshat &&
                        window.resolve("photos") === "hidden"
                    ) {
                        if (active) {
                            photos = [];
                            loading = false;
                        }
                        return;
                    }
                }
                var data = await window.apiNext(path);
                if (!active) return;
                photos = data && Array.isArray(data.data) ? data.data : [];
                remote = window.isRemote(path);
            } catch (_) {
                if (active) photos = [];
            } finally {
                if (active) loading = false;
            }
        })();
        return function () {
            active = false;
        };
    });

    function imageSrc(photo, size) {
        var images = photo.images || {};
        if (size === "large") {
            return images.large || images.grid || "";
        }
        return images.grid || images.large || "";
    }

    function createExternalLink(url) {
        var link = document.createElement("a");
        link.href = url;
        link.className = "text-pink no-underline hover:underline break-all";
        var icon = document.createElement("span");
        icon.className =
            "link-icon w-3.5 h-3.5 inline-block mr-0.5 align-text-bottom";
        icon.setAttribute("aria-hidden", "true");
        link.appendChild(icon);
        link.appendChild(document.createTextNode(url));
        link.onclick = function (e) {
            e.preventDefault();
            window.openExternalUrl(url);
        };
        return link;
    }

    function appendLinkedText(container, text) {
        var value = String(text || "");
        var re = /(https?:\/\/[^\s<]+)/gi;
        var last = 0;
        var match;
        while ((match = re.exec(value))) {
            if (match.index > last) {
                container.appendChild(
                    document.createTextNode(value.slice(last, match.index))
                );
            }
            container.appendChild(createExternalLink(match[0]));
            last = match.index + match[0].length;
        }
        if (last < value.length) {
            container.appendChild(document.createTextNode(value.slice(last)));
        }
    }

    function kvRow(label, content) {
        var row = document.createElement("div");
        row.className =
            "select-text py-1 border-b border-bord-light text-[14px]";
        var key = document.createElement("span");
        key.className = "text-sub";
        key.textContent = label + ": ";
        row.appendChild(key);
        row.appendChild(content);
        return row;
    }

    function buildPhotoInfo(photo) {
        var body = document.createElement("div");
        body.className = "flex flex-col gap-0.5";
        if (photo.spoiler) {
            var badge = document.createElement("span");
            badge.className =
                "inline-flex items-center px-1.5 py-px rounded text-[11px] leading-4 font-semibold bg-black/60 text-white shrink-0 self-start mb-1";
            badge.textContent = window.wb.t("photo.spoiler");
            body.appendChild(badge);
        }
        var idValue = document.createElement("span");
        idValue.textContent = String(photo.id);
        body.appendChild(kvRow(window.wb.t("photo.imageId"), idValue));
        if (photo.comment) {
            var comment = document.createElement("span");
            comment.className = "break-all";
            appendLinkedText(comment, photo.comment);
            body.appendChild(kvRow(window.wb.t("photo.source"), comment));
        }
        return body;
    }

    function openPhoto(photo) {
        var src = imageSrc(photo, "large");
        if (!src) return;
        var title = photo.title || "#" + photo.id;
        window.showLightbox(src, {
            title: title,
            ariaLabel: title,
            info: buildPhotoInfo(photo) || undefined
        });
    }
</script>

{#if !loading && photos.length}
    <div>
        <SectionTitle
            text={window.wb.t("photo.albumCount", { count: photos.length })}
            extra={remote ? window.globeIcon("w-4 h-4") : ""}
        />
        <div
            class="-mx-6 px-6 md:mx-0 md:px-0 flex items-start gap-3 overflow-x-auto pb-2 thin-scroll"
            style="padding-top:4px"
        >
            {#each photos as photo (photo.id)}
                <div
                    tabindex="0"
                    role="button"
                    aria-label={photo.title || window.wb.t("common.viewImage")}
                    class="wb-hover-lift shrink-0 w-[96px] cursor-pointer rounded-control"
                    onkeydown={(e) => window.clickKeyNav(e)}
                    onclick={() => openPhoto(photo)}
                >
                    <div
                        class="relative rounded-control overflow-hidden bg-surface"
                        style="aspect-ratio:1/1"
                    >
                        <img
                            alt=""
                            src={imageSrc(photo, "grid")}
                            loading="lazy"
                            class="w-full h-full object-cover"
                            style={photo.spoiler
                                ? "filter:blur(12px);transform:scale(1.08)"
                                : ""}
                            onerror={(e) => {
                                if (e.currentTarget.dataset.fallback) return;
                                e.currentTarget.dataset.fallback = "1";
                                e.currentTarget.src = "/assets/no-image.png";
                            }}
                        />
                        {#if photo.spoiler}
                            <span
                                aria-hidden="true"
                                class="pointer-events-none absolute inset-0 bg-scrim-soft"
                            ></span>
                            <Badge
                                text={window.wb.t("photo.spoiler")}
                                tone="dark"
                                className="absolute top-1 right-1"
                            />
                        {/if}
                    </div>
                    <div class="mt-1.5 px-0.5">
                        <div
                            class="text-[13px] font-semibold wb-card-clamp"
                            style="--wb-card-lines:2"
                            title={photo.title}
                        >
                            {photo.title || "#" + photo.id}
                        </div>
                    </div>
                </div>
            {/each}
        </div>
    </div>
{/if}
