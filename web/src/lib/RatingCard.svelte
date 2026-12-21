<script>
    let { groups = [], className = "" } = $props();
</script>

<div
    class="wb-card wb-card-bordered w-full md:w-[230px] shrink-0 self-start {className}"
    style="--wb-card-border-color:var(--wb-bord);--wb-card-padding:0.75rem 1rem;--wb-divider:var(--wb-bord)"
>
    {#each groups as group, i}
        {#if i > 0}
            <div class="wb-card-divider my-2" role="separator"></div>
        {/if}
        <div class="rating-card-group">{@render group()}</div>
    {/each}
</div>
