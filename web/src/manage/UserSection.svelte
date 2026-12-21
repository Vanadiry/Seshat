<script>
    let trackerVisible = window.resolve("tracker") !== "hidden";

    function refreshUser() {
        if (!window.USERNAME) {
            window.showError(window.wb.t("errors.noUsername"));
            return;
        }
        window.confirmDialog(
            window.wb.t("manage.confirmUserFetch", {
                user: window.USERNAME
            }),
            window.doUserFetch,
            {
                title: window.wb.t("user.refreshTitle"),
                okText: window.wb.t("user.refreshOk")
            }
        );
    }

    function importCollections() {
        window.confirmDialog(
            window.wb.t("user.confirmImport"),
            window.doImportCollections,
            {
                title: window.wb.t("user.syncTitle"),
                okText: window.wb.t("user.syncOk"),
                danger: true
            }
        );
    }
</script>

<section class="mb-8">
    <div class="wb-section-title mb-3">
        <span class="wb-section-bar" aria-hidden="true"></span>
        <h2 class="wb-section-title-label">{window.wb.t("user.heading")}</h2>
    </div>
    <p class="text-xs text-sub mb-3">
        {window.wb.t("user.hint")}
    </p>
    <div class="flex flex-col gap-2">
        <button
            type="button"
            onclick={refreshUser}
            class="h-10 w-full px-4 py-2 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text"
        >
            {window.wb.t("user.refreshButton")}
        </button>
        {#if trackerVisible}
            <button
                type="button"
                onclick={importCollections}
                class="h-10 w-full px-4 py-2 rounded-control border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active hover:text-text"
            >
                {window.wb.t("user.syncButton")}
            </button>
        {/if}
    </div>
</section>
