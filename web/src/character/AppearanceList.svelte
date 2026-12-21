<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import { imgFallback } from "../lib/img.js";
    import Pager from "../lib/Pager.svelte";
    import Badge from "../lib/Badge.svelte";
    import { subjectTypeTone } from "../lib/badge.js";

    let { items = [], id = "" } = $props();

    let showing = $state(10);

    let visible = $derived(items.slice(0, showing));

    let remoteExtra = $derived(
        window.isRemote("/v0/characters/" + id + "/subjects") ||
            window.isRemote("/v0/characters/" + id + "/persons")
            ? window.globeIcon("w-4 h-4")
            : ""
    );

    function subjectTypeLabel(type) {
        if (
            type !== 1 &&
            type !== 2 &&
            type !== 3 &&
            type !== 4 &&
            type !== 6
        ) {
            return "";
        }
        var key = "enum.subject" + type;
        var label = window.wb.t(key);
        return label === key ? "" : label;
    }

    function pairs(list) {
        var out = [];
        for (var i = 0; i < list.length; i += 2) {
            out.push([list[i], list[i + 1] || null]);
        }
        return out;
    }
</script>

{#snippet card(item)}
    <div
        class="card-title-hover border-t border-bord-light overflow-hidden"
        style="height:80px"
    >
        <div class="flex items-center gap-3 h-full">
            <a
                href={"/subject?id=" + item.id}
                aria-label={window.primaryName(item.name, item.name_cn)}
                class="card-title-trigger relative shrink-0 rounded-control overflow-hidden bg-surface"
                style="width:64px;aspect-ratio:1"
            >
                <img
                    alt=""
                    src={window.img("subject", item.id, "grid")}
                    use:imgFallback={{
                        kind: "subject",
                        id: item.id,
                        size: "grid"
                    }}
                    class="w-full h-full object-cover"
                />
                {#if subjectTypeLabel(item.type)}
                    <Badge
                        text={subjectTypeLabel(item.type)}
                        tone={subjectTypeTone(item.type)}
                        className="absolute top-1 right-1"
                    />
                {/if}
            </a>
            <div class="flex-1 min-w-0">
                <a
                    href={"/subject?id=" + item.id}
                    class="card-title-trigger card-title-target font-semibold text-sm text-text inline-block max-w-full truncate no-underline transition-colors"
                >
                    {window.primaryName(item.name, item.name_cn)}
                </a>
                {#if window.subName(item.name, item.name_cn)}
                    <div class="text-xs text-sub truncate mt-0.5">
                        {window.subName(item.name, item.name_cn)}
                    </div>
                {/if}
                <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 mt-1">
                    <Badge text={item.staff || ""} tone="primary" />
                </div>
            </div>
            {#if item.person_id}
                <div
                    tabindex="0"
                    role="link"
                    data-href={"/person?id=" + item.person_id}
                    onkeydown={(e) => window.cardKeyNav(e)}
                    class="group/inner flex items-start gap-2 shrink-0 cursor-pointer self-start mt-2"
                    onclick={(e) => {
                        e.stopPropagation();
                        location.href = "/person?id=" + item.person_id;
                    }}
                >
                    <span
                        class="text-sm font-semibold transition-colors group-hover/inner:text-pink"
                    >
                        {item.person_name}
                    </span>
                    <img
                        alt=""
                        src={window.img("person", item.person_id, "grid")}
                        use:imgFallback={{
                            kind: "person",
                            id: item.person_id,
                            size: "grid"
                        }}
                        class="w-10 h-10 rounded-control object-cover bg-surface"
                    />
                </div>
            {/if}
        </div>
    </div>
{/snippet}

{#if !items.length}
    <div>
        <SectionTitle
            text={window.wb.t("character.appearances")}
            extra={remoteExtra}
        />
        <div class="text-center py-6 text-sub">
            {window.wb.t("character.noAppearances")}
        </div>
    </div>
{:else}
    <div>
        <SectionTitle
            text={window.wb.t("character.appearances")}
            extra={remoteExtra}
        />
        {#each pairs(visible) as pair}
            <div class="flex flex-col">
                <div class="flex-1 min-w-0">
                    {@render card(pair[0])}
                </div>
                <div class="flex-1 min-w-0">
                    {#if pair[1]}{@render card(pair[1])}{/if}
                </div>
            </div>
        {/each}
        {#if items.length > 10}
            <Pager
                class="mt-3"
                text={window.wb.t("common.totalEntries", {
                    count: items.length
                })}
                onMore={visible.length < items.length
                    ? () => (showing += 10)
                    : null}
                onAll={items.length - visible.length > 10
                    ? () => (showing = items.length)
                    : null}
            />
        {/if}
    </div>
{/if}
