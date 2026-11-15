// A table's filter, search, sort or page change replaces its data region. When
// the new result is shorter, the page shortens under the reader, and the
// browser pulls the scroll position up, away from the table they were using.
// holdHeight keeps an element at least as tall as it is, and gives the space
// back once that space is below the visible area, where letting it go moves
// nothing the reader can see. iridium.css applies the hold:
// [data-held-height] { min-height: var(--ir-held-height) }.

const SCROLLABLE = /(auto|scroll|overlay)/;
const watched = new WeakMap();

// The bottom edge of the area the element is seen in: the nearest scrolling
// ancestor's, or the window's.
function visibleBottom(element, win) {
    let bottom = win.innerHeight;
    for (let node = element.parentElement; node && node !== win.document.documentElement; node = node.parentElement) {
        if (SCROLLABLE.test(win.getComputedStyle(node).overflowY) && node.scrollHeight > node.clientHeight) {
            return Math.min(bottom, node.getBoundingClientRect().bottom);
        }
    }
    return bottom;
}

// Where the element's own content ends; the held space lies below it.
function contentBottom(element) {
    let bottom = element.getBoundingClientRect().top;
    for (const child of element.children) {
        bottom = Math.max(bottom, child.getBoundingClientRect().bottom);
    }
    return bottom;
}

export function releaseHeight(element) {
    if (!element?.style) return;
    element.style.removeProperty('--ir-held-height');
    element.removeAttribute('data-held-height');
    const watch = watched.get(element);
    if (!watch) return;
    watch.win.document.removeEventListener('scroll', watch.check, true);
    watch.win.removeEventListener('resize', watch.check);
    watched.delete(element);
}

// Gives the held space back if none of it is in view (or the element has left
// the page). Runs on every scroll and resize while the height is held.
export function checkHeldHeight(element) {
    const watch = watched.get(element);
    if (!watch) return;
    if (!element.isConnected || contentBottom(element) >= visibleBottom(element, watch.win) - 1) {
        releaseHeight(element);
    }
}

export function holdHeight(element, win = globalThis.window) {
    if (!element?.style || typeof element.getBoundingClientRect !== 'function' || !win?.document) return;
    const held = parseFloat(element.style.getPropertyValue('--ir-held-height')) || 0;
    const height = element.getBoundingClientRect().height;
    element.style.setProperty('--ir-held-height', Math.max(height, held) + 'px');
    element.setAttribute('data-held-height', '');
    if (watched.has(element)) return;
    const watch = { win, check: () => checkHeldHeight(element) };
    watched.set(element, watch);
    win.document.addEventListener('scroll', watch.check, { capture: true, passive: true });
    win.addEventListener('resize', watch.check, { passive: true });
}
