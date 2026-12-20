import { mount } from "svelte";
import EntityListPage from "../lists/EntityListPage.svelte";

function start() {
    mount(EntityListPage, {
        target: document.getElementById("view"),
        props: { kind: "character", unit: window.t("lists.characterUnit") }
    });
}

if (window.i18nReady && typeof window.i18nReady.then === "function") {
    window.i18nReady.then(start);
} else {
    start();
}
