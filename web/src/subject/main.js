import { mount } from "svelte";
import SubjectHeader from "./SubjectHeader.svelte";
import SubjectContent from "./SubjectContent.svelte";
import { initSubject } from "./state.js";

function start() {
    var headerTarget = document.getElementById("subject-header");
    var viewTarget = document.getElementById("view");

    if (headerTarget) {
        mount(SubjectHeader, { target: headerTarget });
    }
    if (viewTarget) {
        mount(SubjectContent, { target: viewTarget });
    }

    initSubject();
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
