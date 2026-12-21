<script>
    import { characterState } from "./state.js";
    import CharacterDetail from "./CharacterDetail.svelte";

    let state = $derived($characterState);
</script>

{#if state.loading}
    <div class="text-center py-20 text-sub"><span class="spin"></span></div>
{:else if state.missing}
    <p class="text-sub text-center py-20">
        {window.wb.t("character.missingID")}
    </p>
{:else if state.notFound}
    <p class="text-sub text-center py-10">
        {window.wb.t("character.notFound", { id: state.id })}
    </p>
{:else if state.error}
    <p class="text-sub text-center py-20">
        {window.wb.t("common.renderError", { detail: state.error })}
    </p>
{:else if state.character}
    <CharacterDetail
        character={state.character}
        cn={state.cn}
        infoItems={state.infoItems}
        appearances={state.appearances}
    />
{/if}
