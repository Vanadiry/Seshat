import { mount } from "svelte";
import TagHeader from "./TagHeader.svelte";
import TagContent from "./TagContent.svelte";
import { initTag } from "./state.js";

function start() {
    var headerTarget = document.getElementById("detail-header");
    var viewTarget = document.getElementById("view");

    if (headerTarget) {
        mount(TagHeader, { target: headerTarget });
    }
    if (viewTarget) {
        mount(TagContent, { target: viewTarget });
    }

    initTag();
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
