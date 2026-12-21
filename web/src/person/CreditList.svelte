<script>
    import SectionTitle from "../subject/SectionTitle.svelte";
    import Pager from "../lib/Pager.svelte";
    import CreditCard from "../lib/CreditCard.svelte";

    let { items = [], title = "", id = "", kind = "subjects" } = $props();

    let showing = $state(10);

    const order = { 2: 0, 4: 1, 1: 2, 3: 3, 6: 4 };
    function typeField() {
        return kind === "chars" ? "subject_type" : "type";
    }

    function subjectId(item) {
        return kind === "chars" ? item.subject_id : item.id;
    }

    function subjectName(item) {
        return kind === "chars" ? item.subject_name : item.name;
    }

    function subjectNameCn(item) {
        return kind === "chars"
            ? item.subject_name_cn || ""
            : item.name_cn || "";
    }

    function subjectType(item) {
        return kind === "chars" ? item.subject_type : item.type;
    }

    let sorted = $derived.by(() => {
        const field = typeField();
        return items.slice().sort(function (a, b) {
            const ta = a[field] != null ? a[field] : 0;
            const tb = b[field] != null ? b[field] : 0;
            return (
                (order[ta] != null ? order[ta] : 5) -
                (order[tb] != null ? order[tb] : 5)
            );
        });
    });

    let visible = $derived(sorted.slice(0, showing));

    let remoteExtra = $derived(
        window.isRemote(
            "/v0/persons/" +
                id +
                (kind === "chars" ? "/characters" : "/subjects")
        )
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
        subjectId={subjectId(item)}
        name={subjectName(item)}
        nameCn={subjectNameCn(item)}
        type={subjectType(item)}
        staff={item.staff || ""}
        creditKind="character"
        creditId={kind === "chars" ? item.id : null}
        creditName={kind === "chars" ? item.name : ""}
    />
{/snippet}

{#if !sorted.length}
    <div>
        <SectionTitle text={title} extra={remoteExtra} />
        <div class="text-center py-6 text-sub">
            {window.wb.t("common.noData")}
        </div>
    </div>
{:else}
    <div>
        <SectionTitle text={title} extra={remoteExtra} />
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
        {#if sorted.length > 10}
            <Pager
                class="mt-3"
                text={window.wb.t("common.totalEntries", {
                    count: sorted.length
                })}
                onMore={visible.length < sorted.length
                    ? () => (showing += 10)
                    : null}
                onAll={sorted.length - visible.length > 10
                    ? () => (showing = sorted.length)
                    : null}
            />
        {/if}
    </div>
{/if}
