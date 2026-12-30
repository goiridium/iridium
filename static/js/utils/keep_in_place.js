// Bars that open above a table's rows push the rows down, and a person ticking
// one row after another would tick the wrong one. The page scrolls by as much
// as the rows moved, so they stay under the pointer, and what is above the
// bars moves instead.
//
// A page that fits its window has nothing to scroll. Room is then made past the
// end of the page, where it moves nothing the reader can see, for as long as
// the bars are open. iridium.css makes it:
// [data-page-room]::after { height: var(--ir-page-room) }.

const SCROLLABLE = /(auto|scroll|overlay)/;

// What scrolls the element: the nearest ancestor with something to scroll or,
// on a page that fits its window, the outermost that would.
function scrollerOf(element, win) {
    let outermost = null;
    for (let node = element.parentElement; node && node !== win.document.documentElement; node = node.parentElement) {
        if (!SCROLLABLE.test(win.getComputedStyle(node).overflowY)) continue;
        if (node.scrollHeight > node.clientHeight) return node;
        outermost = node;
    }
    return outermost ?? win.document.scrollingElement;
}

// The top of the area the scroller shows its content in.
function visibleTop(scroller, win) {
    return scroller === win.document.scrollingElement ? 0 : scroller.getBoundingClientRect().top + scroller.clientTop;
}

// Lets the page scroll down by distance, with room from the top of holder to
// where the page then has to end.
function makeRoom(holder, scroller, distance, win) {
    const end = scroller.scrollTop + distance + scroller.clientHeight;
    if (end <= scroller.scrollHeight) return;
    const holderTop = holder.getBoundingClientRect().top - visibleTop(scroller, win) + scroller.scrollTop;
    holder.style.setProperty('--ir-page-room', `${Math.ceil(end - holderTop)}px`);
    holder.setAttribute('data-page-room', '');
}

export function releaseRoom(holder) {
    if (!holder?.hasAttribute?.('data-page-room')) return;
    holder.removeAttribute('data-page-room');
    holder.style.removeProperty('--ir-page-room');
}

// keepInPlace notes where element is on the screen. The function it returns
// puts it back there, once the page above it has changed. The room it takes at
// the end of the page is held by holder, an ancestor of element's.
export function keepInPlace(element, holder, win = globalThis.window) {
    const top = element?.getBoundingClientRect?.().top;
    // Nothing the reader can see moves when the element is still below.
    if (top === undefined || !win?.document || top >= win.innerHeight) return () => {};
    return () => {
        if (!element.isConnected) return;
        const scroller = scrollerOf(element, win);
        // Making room can bring a scrollbar, which takes some of the width and
        // can wrap a line: that moves the element again.
        for (let pass = 0; scroller && pass < 3; pass++) {
            const moved = element.getBoundingClientRect().top - top;
            if (Math.abs(moved) < 1) return;
            if (moved > 0) makeRoom(holder, scroller, moved, win);
            scroller.scrollBy({ top: moved, behavior: 'instant' });
        }
    };
}
