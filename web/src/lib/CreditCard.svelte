<script>
    import { imgFallback } from "./img.js";
    import Badge from "./Badge.svelte";
    import { subjectTypeLabel, subjectTypeTone } from "./badge.js";

    let {
        subjectId,
        name = "",
        nameCn = "",
        type = 0,
        staff = "",
        creditKind = "person",
        creditId = null,
        creditName = ""
    } = $props();

    let subjectHref = $derived("/subject?id=" + subjectId);
    let creditHref = $derived(
        creditId == null
            ? ""
            : (creditKind === "character" ? "/character?id=" : "/person?id=") +
                  creditId
    );
</script>

<div class="border-t border-bord-light overflow-hidden" style="height:80px">
    <div class="flex items-center gap-3 h-full">
        <a
            href={subjectHref}
            aria-label={window.primaryName(name, nameCn)}
            class="credit-poster group/credit-img relative shrink-0 rounded-control overflow-hidden bg-surface"
            style="width:64px;aspect-ratio:1/1"
        >
            <img
                alt=""
                src={window.img("subject", subjectId, "grid")}
                {@attach imgFallback({
                    kind: "subject",
                    id: subjectId,
                    size: "grid"
                })}
                class="w-full h-full object-cover"
            />
            <span
                aria-hidden="true"
                class="pointer-events-none absolute inset-0 bg-scrim-soft opacity-0 transition-opacity duration-150 group-hover/credit-img:opacity-100 group-focus-visible/credit-img:opacity-100"
            ></span>
            {#if subjectTypeLabel(type)}
                <Badge
                    text={subjectTypeLabel(type)}
                    tone={subjectTypeTone(type)}
                    className="absolute top-1 right-1"
                />
            {/if}
        </a>
        <div class="flex-1 min-w-0">
            <a
                href={subjectHref}
                class="block font-semibold text-sm text-text truncate no-underline transition-colors hover:text-pink"
            >
                {window.primaryName(name, nameCn)}
            </a>
            {#if window.subName(name, nameCn)}
                <div class="text-xs text-sub truncate">
                    {window.subName(name, nameCn)}
                </div>
            {/if}
            {#if staff}
                <div
                    class="flex flex-wrap items-center gap-x-2 gap-y-0.5 mt-0.5"
                >
                    <Badge text={staff} tone="primary" />
                </div>
            {/if}
        </div>
        {#if creditId != null}
            <div
                tabindex="0"
                role="link"
                data-href={creditHref}
                onkeydown={(e) => window.cardKeyNav(e)}
                class="flex items-start gap-2 shrink-0 cursor-pointer self-start mt-2"
                onclick={(e) => {
                    e.stopPropagation();
                    location.href = creditHref;
                }}
            >
                <span
                    class="text-sm font-semibold transition-colors hover:text-pink"
                >
                    {creditName}
                </span>
                <span
                    class="wb-card-media group/credit-avatar relative shrink-0"
                    style="--wb-card-media-size:40px"
                >
                    <img
                        alt=""
                        src={window.img(creditKind, creditId, "grid")}
                        {@attach imgFallback({
                            kind: creditKind,
                            id: creditId,
                            size: "grid"
                        })}
                    />
                    <span
                        aria-hidden="true"
                        class="pointer-events-none absolute inset-0 bg-scrim-soft opacity-0 transition-opacity duration-150 group-hover/credit-avatar:opacity-100"
                    ></span>
                </span>
            </div>
        {/if}
    </div>
</div>
