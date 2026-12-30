import collapse from '@alpinejs/collapse';

// registerCollapse adds x-collapse, Alpine's own but for one repair. The
// plugin measures the part it opens before Alpine ends the closing still
// running on it. In the two frames before a closing begins, ending it then
// shut the part for good, while its button said it was open: a double-click
// on a slow phone. Here the closing ends first, at the height it has got to.
export function registerCollapse(Alpine) {
    collapse({
        ...Alpine,
        directive(name, handler) {
            const repaired = (el, directive) => {
                handler(el, directive);
                const { in: open } = el._x_transition;
                el._x_transition.in = (...callbacks) => {
                    if (el._x_transitioning) {
                        const { height } = el.getBoundingClientRect();
                        el._x_transitioning.cancel();
                        el.style.height = `${height}px`;
                    }
                    open(...callbacks);
                };
            };
            repaired.inline = (...args) => handler.inline(...args);
            return Alpine.directive(name, repaired);
        },
    });
}
