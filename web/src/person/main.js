import { mount } from "svelte";
import PersonHeader from "./PersonHeader.svelte";
import PersonContent from "./PersonContent.svelte";
import { initPerson } from "./state.js";

function start() {
    var headerTarget = document.getElementById("detail-header");
    var viewTarget = document.getElementById("view");

    if (headerTarget) {
        mount(PersonHeader, { target: headerTarget });
    }
    if (viewTarget) {
        mount(PersonContent, { target: viewTarget });
    }

    initPerson();
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
