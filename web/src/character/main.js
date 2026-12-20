import { mount } from "svelte";
import CharacterHeader from "./CharacterHeader.svelte";
import CharacterContent from "./CharacterContent.svelte";
import { initCharacter } from "./state.js";

function start() {
    var headerTarget = document.getElementById("detail-header");
    var viewTarget = document.getElementById("view");

    if (headerTarget) {
        mount(CharacterHeader, { target: headerTarget });
    }
    if (viewTarget) {
        mount(CharacterContent, { target: viewTarget });
    }

    initCharacter();
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
