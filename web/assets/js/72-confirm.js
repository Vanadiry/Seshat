// 确认弹窗内循环 Tab，Esc 关闭
function confirmKeydown(e) {
    if (e.key === "Escape") {
        e.preventDefault();
        closeConfirm();
        return;
    }
    if (e.key !== "Tab") return;
    var dialog = document.querySelector('#confirm-overlay [role="dialog"]');
    if (!dialog) return;
    var nodes = Array.prototype.slice
        .call(
            dialog.querySelectorAll(
                'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
            )
        )
        .filter(function (node) {
            return !node.disabled && node.offsetParent !== null;
        });
    if (!nodes.length) {
        e.preventDefault();
        return;
    }
    var first = nodes[0];
    var last = nodes[nodes.length - 1];
    if (!dialog.contains(document.activeElement)) {
        e.preventDefault();
        first.focus();
        return;
    }
    if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
    }
}

function _ensureConfirmOverlay() {
    var el = document.getElementById("confirm-overlay");
    if (el) return el;
    el = document.createElement("div");
    el.id = "confirm-overlay";
    el.className =
        "fixed inset-0 bg-black/70 flex items-center justify-center z-[400] transition-opacity duration-200";
    el.style.display = "none";
    el.style.opacity = "0";
    el.innerHTML =
        '<div class="bg-surface-alt border border-bord rounded-lg p-5 w-[340px] max-w-[85vw] max-h-[85vh] max-h-[85dvh] flex flex-col" role="dialog" aria-modal="true" aria-labelledby="confirm-msg">' +
        '<p id="confirm-msg" class="text-sm mb-4 leading-relaxed whitespace-pre-line min-h-0 overflow-y-auto thin-scroll"></p>' +
        '<button id="btn-confirm-exec" class="h-10 w-full px-4 py-2 rounded-lg bg-pink-solid text-white text-sm font-semibold cursor-pointer border-0 hover:opacity-90 mb-2">执行</button>' +
        '<button id="btn-confirm-cancel" class="h-10 w-full px-4 py-2 rounded-lg border border-bord bg-transparent text-sub text-sm cursor-pointer hover:bg-active"></button>' +
        "</div>";
    document.body.appendChild(el);
    return el;
}

function confirmAction(msg, cb) {
    confirmReturnFocus = document.activeElement;
    var el = _ensureConfirmOverlay();
    document.getElementById("confirm-msg").textContent = msg;
    el.style.display = "flex";
    requestAnimationFrame(function () {
        el.style.opacity = "1";
    });
    confirmCb = cb;
    document.getElementById("btn-confirm-exec").style.display = "block";
    document.getElementById("btn-confirm-cancel").textContent = MSG.btnCancel;
    document.getElementById("btn-confirm-cancel").onclick = closeConfirm;
    document.getElementById("btn-confirm-exec").onclick = function () {
        closeConfirm();
        cb();
    };
    document.removeEventListener("keydown", confirmKeydown, true);
    document.addEventListener("keydown", confirmKeydown, true);
    document.getElementById("btn-confirm-cancel").focus();
}
