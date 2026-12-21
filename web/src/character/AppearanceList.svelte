<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import Pager from "../lib/Pager.svelte";
    import CreditCard from "../lib/CreditCard.svelte";

    let { items = [], id = "" } = $props();

    let showing = $state(10);

    let visible = $derived(items.slice(0, showing));

    let remoteExtra = $derived(
        window.isRemote("/v0/characters/" + id + "/subjects") ||
            window.isRemote("/v0/characters/" + id + "/persons")
            ? window.globeIcon("w-4 h-4")
            : ""
    );

    function pairs(list) {
        var out = [];
        for (var i = 0; i < list.length; i += 2) {
            out.push([list[i], list[i + 1] || null]);
        }
        return out;
    }
</script>

{#snippet card(item)}
    <CreditCard
        subjectId={item.id}
        name={item.name || ""}
        nameCn={item.name_cn || ""}
        type={item.type || 0}
        staff={item.staff || ""}
        creditKind="person"
        creditId={item.person_id || null}
        creditName={item.person_name || ""}
    />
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
