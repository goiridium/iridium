import { onHtmxEvent } from './htmx_events.js';

// A tab strip wider than its container scrolls sideways (iridium.css). This
// keeps the selected tab in view: when the page or a swap brings in a strip,
// and when a tab is chosen, so a selected tab is never left out of sight past
// the end of the strip. It scrolls the strip itself, never the page.

// Room left between the revealed tab and the strip's end, where the edge
// shadow shows that more tabs follow.
const EDGE = 16;

export function revealSelectedTab(tablist) {
    if (!tablist || tablist.scrollWidth <= tablist.clientWidth) return;
    const tab = tablist.querySelector('[role="tab"][aria-selected="true"]');
    if (!tab) return;
    const strip = tablist.getBoundingClientRect();
    const box = tab.getBoundingClientRect();
    if (box.left < strip.left + EDGE) {
        tablist.scrollLeft -= strip.left + EDGE - box.left;
    } else if (box.right > strip.right - EDGE) {
        tablist.scrollLeft += box.right - (strip.right - EDGE);
    }
}

export function revealSelectedTabs(root) {
    if (typeof root?.querySelectorAll !== 'function') return;
    root.querySelectorAll('.ir-tabs [role="tablist"]').forEach(revealSelectedTab);
}

export function registerTabStrips(documentRef = globalThis.document, win = globalThis.window) {
    if (typeof documentRef?.addEventListener !== 'function') return () => {};
    // Alpine binds aria-selected as it starts and after each choice, so wait
    // a frame for the selection to show.
    const nextFrame = callback => (typeof win?.requestAnimationFrame === 'function'
        ? win.requestAnimationFrame(callback)
        : setTimeout(callback, 0));
    const revealAll = () => nextFrame(() => revealSelectedTabs(documentRef));
    const onClick = event => {
        const tablist = event.target?.closest?.('[role="tab"]')?.closest('[role="tablist"]');
        if (tablist) nextFrame(() => revealSelectedTab(tablist));
    };
    documentRef.addEventListener('alpine:initialized', revealAll);
    documentRef.addEventListener('click', onClick);
    const removeSettle = onHtmxEvent('htmx:after:settle', revealAll, documentRef);
    return () => {
        documentRef.removeEventListener('alpine:initialized', revealAll);
        documentRef.removeEventListener('click', onClick);
        removeSettle();
    };
}
