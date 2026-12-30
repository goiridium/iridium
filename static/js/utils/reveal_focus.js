// x-reveal-focus is for an area that scrolls sideways. A browser leaves a
// control that Tab reaches where it is when part of it already shows, with its
// end and its focus ring cut off, so this brings the whole of it into view.
// The area's scroll-padding is the room left beside it.

export function registerRevealFocusDirective(Alpine) {
    Alpine.directive('reveal-focus', (area, {}, { cleanup }) => {
        // The key comes up on the control it moved focus to.
        const onKeyup = event => {
            if (event.key === 'Tab') event.target.scrollIntoView({ block: 'nearest', inline: 'nearest' });
        };
        area.addEventListener('keyup', onKeyup);
        cleanup(() => area.removeEventListener('keyup', onKeyup));
    });
}
