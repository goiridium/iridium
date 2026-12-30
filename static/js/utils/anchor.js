import { autoUpdate, computePosition, detectOverflow, flip, getOverflowAncestors, limitShift, offset, shift } from '@floating-ui/dom';

// Popups placed beside another element //
//
// x-anchor="$refs.trigger" places an element beside the one it names and
// keeps it there as either moves. Its modifiers are those of Alpine's anchor
// plugin, whose place it takes: a side (.top, .bottom-start), .offset.8,
// .fixed, .noflip and .no-style, with the position in $anchor.
//
// A popup with no room on its side opens on the other. One that fits on
// neither moves over its trigger to show whole, where the plugin let it run
// off the window. It stays in touch with its trigger, so scrolling the
// trigger out of view takes the popup along.

const SIDES = ['top', 'right', 'bottom', 'left'];
const PLACEMENTS = new Set(SIDES.flatMap(side => [side, `${side}-start`, `${side}-end`]));

// The room kept between a popup and the edge of the window, or of the
// scrolling box around it.
const EDGE_ROOM = 5;

export function anchorOptions(modifiers) {
    const at = modifiers.indexOf('offset');
    return {
        placement: modifiers.find(modifier => PLACEMENTS.has(modifier)),
        distance: at >= 0 && modifiers[at + 1] !== undefined ? Number(modifiers[at + 1]) : 0,
        strategy: modifiers.includes('fixed') ? 'fixed' : 'absolute',
        flips: !modifiers.includes('noflip'),
        styled: !modifiers.includes('no-style'),
    };
}

// The page's top bar lies over the top of the box the page scrolls in, and over
// the popups in that box. This is the room one keeps there to stay clear of it.
function roomAtTop(el) {
    const bar = el.offsetHeight > 0 && el.closest('[data-main]')?.querySelector(':scope > .ir-nav-header:not([hidden])');
    if (!bar || bar.contains(el)) return EDGE_ROOM;
    const box = Math.max(...getOverflowAncestors(el).map(ancestor => ancestor.getBoundingClientRect?.().top ?? 0));
    return EDGE_ROOM + Math.max(0, bar.getBoundingClientRect().bottom - box);
}

// overTrigger moves a popup that has no room beside its trigger back into
// view, if it can show whole there: clear of the top bar, or else under it. One
// that can't, such as a long list in a short modal, stays beside its trigger,
// where scrolling shows the rest.
const overTrigger = padding => ({
    name: 'overTrigger',
    async fn(state) {
        for (const room of [padding, EDGE_ROOM]) {
            const { top, right, bottom, left } = await detectOverflow(state, { padding: room });
            const beside = /^(left|right)/.test(state.placement);
            const tooLarge = beside ? left + right > 0 : top + bottom > 0;
            if (!tooLarge) return shift({ padding: room, mainAxis: false, crossAxis: true, limiter: limitShift() }).fn(state);
        }
        return {};
    },
});

export function anchorMiddleware({ distance, flips, top = EDGE_ROOM }) {
    const padding = { top, right: EDGE_ROOM, bottom: EDGE_ROOM, left: EDGE_ROOM };
    return [
        offset(distance),
        flips && flip({ padding }),
        shift({ padding }),
        flips && overTrigger(padding),
    ];
}

function place(el, { x, y }, strategy) {
    Object.assign(el.style, { left: `${x}px`, top: `${y}px`, position: strategy });
}

export function registerAnchorDirective(Alpine) {
    Alpine.magic('anchor', el => {
        if (!el._x_anchor) throw new Error('$anchor is used on an element without x-anchor');
        return el._x_anchor;
    });

    // A morph clones the live element's Alpine state onto the new markup,
    // which has no position of its own until it takes the live one's.
    Alpine.interceptClone((from, to) => {
        if (from?._x_anchor && !to._x_anchor) to._x_anchor = from._x_anchor;
    });

    Alpine.directive('anchor', Alpine.skipDuringClone(
        (el, { expression, modifiers }, { evaluate, effect, cleanup }) => {
            const options = anchorOptions(modifiers);
            el._x_anchor = Alpine.reactive({ x: 0, y: 0 });
            let anchoredTo = null;
            let release = () => {};

            effect(() => {
                const trigger = evaluate(expression);
                if (!trigger || trigger === anchoredTo) return;
                release();
                anchoredTo = trigger;
                release = autoUpdate(trigger, el, async () => {
                    const { x, y } = await computePosition(trigger, el, {
                        placement: options.placement,
                        strategy: options.strategy,
                        // A fixed popup isn't in that box, but over the page.
                        middleware: anchorMiddleware(options.strategy === 'fixed' ? options : { ...options, top: roomAtTop(el) }),
                    });
                    if (trigger !== anchoredTo) return;
                    if (options.styled) place(el, { x, y }, options.strategy);
                    Object.assign(el._x_anchor, { x, y });
                });
            });

            cleanup(() => {
                anchoredTo = null;
                release();
            });
        },
        (el, { modifiers }) => {
            const options = anchorOptions(modifiers);
            if (el._x_anchor && options.styled) place(el, el._x_anchor, options.strategy);
        },
    ));
}
