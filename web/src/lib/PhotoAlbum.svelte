<script>
    import SectionTitle from "../subject/SectionTitle.svelte";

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

    function isUrl(text) {
        return /^https?:\/\//i.test(String(text || ""));
    }

    function openPhoto(photo) {
        var src = imageSrc(photo, "large");
        if (src) window.showLightbox(src);
    }
</script>

{#if !loading && photos.length}
    <div>
        <SectionTitle
            text={window.wb.t("photo.albumCount", { count: photos.length })}
            extra={remote ? window.globeIcon("w-4 h-4") : ""}
        />
        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
            {#each photos as photo (photo.id)}
                <div class="min-w-0">
                    <div
                        tabindex="0"
                        role="button"
                        aria-label={photo.title ||
                            window.wb.t("photo.viewImage")}
                        class="group relative block w-full aspect-square rounded-control overflow-hidden bg-surface cursor-pointer"
                        onkeydown={(e) => window.clickKeyNav(e)}
                        onclick={() => openPhoto(photo)}
                    >
                        <img
                            alt=""
                            src={imageSrc(photo, "grid")}
                            loading="lazy"
                            class="w-full h-full object-cover"
                            onerror={(e) => {
                                if (e.currentTarget.dataset.fallback) return;
                                e.currentTarget.dataset.fallback = "1";
                                e.currentTarget.src = "/assets/no-image.png";
                            }}
                        />
                    </div>
                    {#if photo.title}
                        <div
                            class="text-xs text-text mt-1 truncate"
                            title={photo.title}
                        >
                            {photo.title}
                        </div>
                    {/if}
                    {#if photo.comment}
                        <div class="text-xs text-sub truncate mt-0.5">
                            {#if isUrl(photo.comment)}
                                <a
                                    href={photo.comment}
                                    class="text-pink no-underline hover:underline"
                                    onclick={(e) => {
                                        e.preventDefault();
                                        e.stopPropagation();
                                        window.openExternalUrl(photo.comment);
                                    }}
                                >
                                    {photo.comment}
                                </a>
                            {:else}
                                <span title={photo.comment}>
                                    {photo.comment}
                                </span>
                            {/if}
                        </div>
                    {/if}
                </div>
            {/each}
        </div>
    </div>
{/if}
