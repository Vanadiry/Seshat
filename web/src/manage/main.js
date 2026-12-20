import { mount } from "svelte";
import ManagePage from "./ManagePage.svelte";

function start() {
    mount(ManagePage, {
        target: document.getElementById("view")
    });
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
