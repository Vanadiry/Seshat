import { mount } from "svelte";
import HomePage from "./HomePage.svelte";

function start() {
    mount(HomePage, {
        target: document.getElementById("view")
    });
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
