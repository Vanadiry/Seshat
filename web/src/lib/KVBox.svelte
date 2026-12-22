<script>
    let { items = [], className = "" } = $props();
</script>

{#if items.length}
    <div class="mt-3 flex flex-col gap-0.5 {className}">
        {#each items as item}
            <div
                class={[
                    "select-text py-1 border-b border-bord-light text-[14px]",
                    { "ml-4": item[2] }
                ]}
            >
                <span class="text-sub">
                    {item[0] ? item[0] + ": " : ""}
                </span><span>{@html String(item[1])}</span>
            </div>
        {/each}
    </div>
{/if}
