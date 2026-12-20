import { mount } from "svelte";
import StatsPage from "./StatsPage.svelte";

function start() {
    mount(StatsPage, {
        target: document.getElementById("view")
    });
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
