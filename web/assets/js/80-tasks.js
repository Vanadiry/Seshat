// 数据类任务完成后的默认行为：刷新当前页面
function onFetchDone() {
    location.reload();
}

// 进度通知横幅（右下角浮动）
function _dispatchTaskEvent(name, detail) {
    window.dispatchEvent(new CustomEvent(name, { detail: detail }));
}

function startProgress(taskId, label) {
    var taskLabel = label || "";
    _dispatchTaskEvent("seshat:task-start", { id: taskId, label: taskLabel });
    var bodyHTML = '<div id="pb-detail" class="text-xs"></div>';
    var t = _makeToast(
        label || MSG.progressConnecting,
        bodyHTML,
        "bg-toast-progress",
        "bg-toast-progress/80",
        0,
        true,
        false
    );
    // 管理数据页显示任务遮罩时隐藏该 Toast，其他页面正常显示
    t.el.classList.add("toast-task");

    // 添加中止按钮
    var titleBar = t.el.querySelector("[data-toast-head]");
    var cancelBtn = document.createElement("button");
    cancelBtn.type = "button";
    cancelBtn.className =
        "cursor-pointer text-white opacity-60 hover:opacity-100 text-xs font-normal leading-none shrink-0 -my-1 flex items-center justify-center border-0 bg-transparent p-0";
    cancelBtn.textContent = "中止";
    cancelBtn.onclick = function (e) {
        e.stopPropagation();
        confirmDialog(
            "会中止当前任务，已完成的数据保留。",
            function () {
                fetch(API + "/v0/task/cancel/" + encodeURIComponent(taskId), {
                    method: "POST"
                });
                _dispatchTaskEvent("seshat:task-progress", {
                    id: taskId,
                    data: { step: "cancelled" }
                });
                t.setProgress(100);
                if (detail) detail.textContent = "任务已中止";
                t.update(
                    taskLabel,
                    null,
                    "bg-toast-warning",
                    "bg-toast-warning/80"
                );
                t.addClose();
                cancelBtn.remove();
                evt.close();
            },
            { title: "中止任务", okText: "中止", danger: true }
        );
    };
    // 本地和远端后端都允许中止任务
    titleBar.appendChild(cancelBtn);

    var detail = t.el.querySelector("#pb-detail");

    var evt = new EventSource(API + "/v0/task/" + taskId);
    evt.onmessage = function (e) {
        var d = JSON.parse(e.data);
        _dispatchTaskEvent("seshat:task-progress", { id: taskId, data: d });
        if (d.label && !taskLabel) {
            taskLabel = d.label;
        }
        if (d.step === "error") {
            t.setProgress(100);
            if (detail) detail.textContent = d.status || "任务失败";
            t.update(taskLabel, null, "bg-toast-error", "bg-toast-error/80");
            t.addClose();
            cancelBtn.remove();
            evt.close();
            t.startCountdown(5);
            return;
        }
        if (d.step === "cancelled") {
            t.setProgress(100);
            if (detail) detail.textContent = "任务已中止";
            t.update(
                taskLabel,
                null,
                "bg-toast-warning",
                "bg-toast-warning/80"
            );
            t.addClose();
            cancelBtn.remove();
            evt.close();
            t.startCountdown(5);
            return;
        }
        if (d.step === "complete" || d.step === "done") {
            if (detail) detail.textContent = MSG.progressDone;
            t.update(
                taskLabel,
                null,
                "bg-toast-success",
                "bg-toast-success/80"
            );
            t.addClose();
            cancelBtn.remove();
            evt.close();
            t.startCountdown(5, function () {
                if (typeof onFetchDone === "function") onFetchDone();
            });
            return;
        }
        // start 事件只用于标记任务开始，进度以连接时的 snapshot 为准
        if (d.step === "start") return;
        var title = taskLabel;
        if (d.phase && d.phases) title += " " + d.phase + "/" + d.phases;
        if (title !== taskLabel || (d.label && !label)) t.update(title);

        if (typeof d.percent === "number") {
            t.setProgress(d.percent);
            var percentParts = [];
            if (d.phase_name) percentParts.push(d.phase_name);
            if (typeof d.done === "number" && d.total) {
                var count = d.done + "/" + d.total;
                if (d.speed) count += "，" + d.speed;
                percentParts.push(count);
            }
            if (d.status) percentParts.push(d.status);
            percentParts.push(d.percent + "%");
            if (detail) detail.textContent = percentParts.join("，");
        } else if (
            typeof d.done === "number" &&
            d.total &&
            d.step !== "subject"
        ) {
            t.setProgress(d.done, d.total);
            var parts = [];
            if (d.phase_name) parts.push(d.phase_name);
            parts.push(d.done + "/" + d.total);
            if (d.speed) parts.push(d.speed);
            if (detail) detail.textContent = parts.join("，");
        } else if (d.status && d.step !== "subject") {
            if (detail) detail.textContent = d.status;
        }
    };
    evt.onerror = function () {
        _dispatchTaskEvent("seshat:task-error", { id: taskId });
        evt.close();
    };
}
