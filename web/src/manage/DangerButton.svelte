<script>
    let { label = "", onConfirm } = $props();

    let button = $state(null);
    let mode = $state("idle");

    let labelText = $derived(
        mode === "idle" ? label : window.wb.t("danger.held")
    );

    $effect(() => {
        if (!button) return;
        const handle = window.bindHoldConfirm(button, {
            duration: 1500,
            armTimeout: 5000,
            completeDelay: 120,
            exclusive: true,
            onStateChange(next) {
                mode = next;
            },
            onConfirm() {
                if (onConfirm) onConfirm();
            }
        });
        return function () {
            handle.destroy();
        };
    });
</script>

<button
    bind:this={button}
    type="button"
    class="wb-btn wb-btn-outline"
    style="--wb-btn-width:100%"
>
    {labelText}
</button>
