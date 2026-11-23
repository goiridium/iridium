// x-wheel-scroll lets a mouse's vertical wheel scroll a strip that overflows
// sideways, such as the topbar or a row of tabs, so people without a
// horizontal wheel or trackpad can reach what is past the edge. Movement that
// is mostly sideways already scrolls the strip and is left alone. At either
// end the wheel goes back to scrolling the page, so a strip never traps it.

export function scrollSidewaysOnWheel(el, event) {
    const max = el.scrollWidth - el.clientWidth;
    if (max <= 0 || Math.abs(event.deltaY) <= Math.abs(event.deltaX)) return;
    if (event.deltaY < 0 ? el.scrollLeft <= 0 : el.scrollLeft >= max - 1) return;

    el.scrollLeft += event.deltaY;
    event.preventDefault();
}

export function registerWheelScrollDirective(Alpine) {
    Alpine.directive('wheel-scroll', (el, {}, { cleanup }) => {
        const onWheel = event => scrollSidewaysOnWheel(el, event);
        // Not passive: it cancels the page scroll while it moves the strip.
        el.addEventListener('wheel', onWheel, { passive: false });
        cleanup(() => el.removeEventListener('wheel', onWheel));
    });
}
