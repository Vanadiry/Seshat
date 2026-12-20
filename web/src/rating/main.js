import { mount } from "svelte";
import RatingPage from "./RatingPage.svelte";

function start() {
    mount(RatingPage, {
        target: document.getElementById("view")
    });
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
