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
            "会中止当前任务，已完成的数据保留。",
            function () {
                var id = state.id || "";
                var url =
                    API_BASE +
                    "/v0/task/cancel" +
                    (id ? "/" + encodeURIComponent(id) : "");
                fetch(url, { method: "POST" })
                    .then(function (res) {
                        if (!res.ok) window.showError("中止请求失败");
                    })
                    .catch(function () {
                        window.showError("中止请求失败");
                    });
            },
            { danger: true }
        );
    }
</script>

{#if state.visible}
    <div
        class="fixed inset-x-0 bottom-0 z-20 flex items-center justify-center bg-scrim backdrop-blur-md p-6"
        style="top: var(--topbar-h)"
    >
        <div
            role="dialog"
            aria-modal="false"
            aria-labelledby="task-overlay-title"
            aria-describedby="task-overlay-phase task-overlay-detail"
            tabindex="-1"
            class="w-full max-w-[420px] bg-surface-alt border border-bord rounded-card shadow-overlay p-6 flex flex-col items-center text-center outline-none"
        >
            <p id="task-overlay-title" class="text-lg font-bold mb-1">
                {state.label}
            </p>
            <div id="task-overlay-phase" class="text-xs text-sub mb-3">
                {state.phase}
            </div>
            <div
                role="progressbar"
                aria-labelledby="task-overlay-title"
                aria-valuemin="0"
                aria-valuemax="100"
                aria-valuenow={Math.round(state.percent)}
                class="w-full h-2 rounded-pill bg-bord overflow-hidden mb-2"
            >
                <div
                    class="h-full rounded-pill"
                    style="width: {state.percent}%; background: {state.color}; transition: width 0.2s linear"
                ></div>
            </div>
            <div
                id="task-overlay-detail"
                class="text-xs text-sub mb-5 min-h-[1em]"
            >
                {state.detail}
            </div>
            <button
                bind:this={abortBtn}
                type="button"
                onclick={abortTask}
                class="h-10 px-5 py-2 rounded-control border border-toast-error bg-transparent text-toast-error text-sm cursor-pointer hover:bg-warn-bg"
            >
                中止任务
            </button>
        </div>
    </div>
{/if}
