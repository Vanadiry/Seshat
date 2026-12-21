<script>
    import { tick } from "svelte";
    import { taskState, API_BASE } from "./store.js";

    // 管理数据页的阻塞式任务浮层：只阻塞内容区，不遮挡顶栏（任务可在后台继续运行）；
    // 其他页面的任务进度由右下角非阻塞 Toast 承担。
    let state = $derived($taskState);
    let abortBtn = $state(null);
    let prevFocus = null;
    let wasVisible = false;

    $effect(() => {
        if (state.visible) {
            if (!wasVisible) {
                prevFocus = document.activeElement;
                wasVisible = true;
            }
            if (abortBtn) {
                tick().then(() => {
                    if (state.visible && abortBtn) abortBtn.focus();
                });
            }
        } else if (wasVisible) {
            wasVisible = false;
            const target = prevFocus;
            prevFocus = null;
            if (
                target &&
                document.contains(target) &&
                typeof target.focus === "function"
            ) {
                target.focus();
            }
        }
    });

    function abortTask() {
        window.confirmDialog(
            window.wb.t("manage.confirmAbortTask"),
            function () {
                var id = state.id || "";
                var url =
                    API_BASE +
                    "/v0/task/cancel" +
                    (id ? "/" + encodeURIComponent(id) : "");
                fetch(url, { method: "POST" })
                    .then(function (res) {
                        if (!res.ok)
                            window.showError(
                                window.wb.t("manage.abortRequestFailed")
                            );
                    })
                    .catch(function () {
                        window.showError(
                            window.wb.t("manage.abortRequestFailed")
                        );
                    });
            },
            {
                title: window.wb.t("manage.abortTask"),
                okText: window.wb.t("manage.abort"),
                danger: true
            }
        );
    }
</script>

{#if state.visible}
    <div
        class="progress-overlay progress-overlay-topbar z-20"
        style="--wb-progress-top:var(--topbar-h)"
    >
        <div
            role="dialog"
            aria-modal="false"
            aria-labelledby="task-overlay-title"
            aria-describedby="task-overlay-phase task-overlay-detail"
            tabindex="-1"
            class="progress-card"
        >
            <p id="task-overlay-title" class="progress-title">
                {state.label}
            </p>
            <p id="task-overlay-phase" class="progress-status">
                {state.phase}
            </p>
            <div
                role="progressbar"
                aria-labelledby="task-overlay-title"
                aria-valuemin="0"
                aria-valuemax="100"
                aria-valuenow={Math.round(state.percent)}
                aria-valuetext={state.detail || Math.round(state.percent) + "%"}
                class="progress-track"
            >
                <div
                    class="progress-fill"
                    style="width: {state.percent}%; background: {state.color}"
                ></div>
            </div>
            <div id="task-overlay-detail" class="progress-detail">
                {state.detail}
            </div>
            <button
                bind:this={abortBtn}
                type="button"
                onclick={abortTask}
                class="wb-btn wb-btn-danger-outline progress-cancel"
            >
                {window.wb.t("manage.abortTask")}
            </button>
        </div>
    </div>
{/if}
