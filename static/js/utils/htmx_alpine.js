import { alpineIsWaiting } from './alpine_start.js';
import { onHtmxEvent } from './htmx_events.js';
import { followRepeaterRows, isOtherRow } from './repeater_rows.js';

const hasAlpineData = node => typeof node?.hasAttribute === 'function' && node.hasAttribute('x-data');

// Alpine (3.16 on) doesn't render x-for and x-if templates while it clones a
// node for a morph. htmx's morph then sees what they rendered as markup the
// server didn't send and removes it: a select lost its chosen labels to a
// live request. Before a node's children are morphed, each template that has
// rendered gets one copy of its new markup per element it rendered, as
// Alpine's clone used to make. The morph matches Alpine's elements with them,
// so they stay, take any change the server made to the template, and are
// re-evaluated in their own scope by alpine-compat.
const renderedBy = template => {
    const last = template._x_lastRenderedEl;
    if (!last || last.parentNode !== template.parentNode) return 0;
    let count = 0;
    for (let node = template.nextSibling; node; node = node.nextSibling) {
        if (node.nodeType === 1) count++;
        if (node === last) return count;
    }
    return 0;
};

const templateChildren = node => Array.from(node?.children || [])
    .filter(child => child.tagName === 'TEMPLATE');

const sameTemplate = (a, b) => ['x-for', 'x-if', ':key']
    .every(name => a.getAttribute(name) === b.getAttribute(name));

// The server can leave a template out of one render (a disabled select has no
// placeholder), so templates pair up in order by what they render from.
export function carryTemplateRenders(oldNode, newNode) {
    if (oldNode?.tagName === 'TEMPLATE') return;
    const oldTemplates = templateChildren(oldNode);
    if (!oldTemplates.some(template => template._x_lastRenderedEl)) return;
    const newTemplates = templateChildren(newNode);
    let paired = 0;
    oldTemplates.forEach(template => {
        const index = newTemplates.findIndex((candidate, at) => at >= paired && sameTemplate(template, candidate));
        if (index < 0) return;
        paired = index + 1;
        const counterpart = newTemplates[index];
        const markup = counterpart.content?.firstElementChild;
        if (!markup) return;
        let after = counterpart;
        for (let count = renderedBy(template); count > 0; count--) {
            const copy = markup.cloneNode(true);
            after.parentNode.insertBefore(copy, after.nextSibling);
            after = copy;
        }
    });
}

// On a phone, and for its altInput, flatpickr hides the picker's input and
// puts one of its own beside it. The server's markup has neither change, so
// the morph would take that input away, with the phone's date wheel open in
// it, and show the other.
export function carryDateInput(oldNode, newNode) {
    for (const input of Array.from(oldNode?.children || [])) {
        const { mobileInput, altInput } = input._flatpickr || {};
        const own = [altInput, mobileInput].filter(part => part?.parentNode === oldNode);
        const counterpart = own.length > 0 && Array.from(newNode?.children || []).find(child => child.id === input.id);
        if (!counterpart) continue;
        counterpart.setAttribute('type', 'hidden');
        counterpart.setAttribute('value', input.value);
        own.forEach(part => newNode.insertBefore(part.cloneNode(false), counterpart.nextSibling));
    }
}

// htmx's morph keeps an old element whenever a new one has the same tag, and
// copies the new attributes onto it. An element that gains x-data that way
// (a table's empty-state row turning into the first row of results) was set
// up by Alpine without it, so Alpine never creates its data, and its new
// children evaluate their expressions in the enclosing component. An element
// that has x-data and one that doesn't are never matched: the new one is
// inserted and Alpine sets it up from scratch. The same goes for two
// templates with another x-if or x-for: Alpine would go on rendering the old
// one's expression.
//
// htmx also keeps an old element that has the new one's id without asking
// isSoftMatch. In that case a copy of the new element goes in before the old
// one, whose morph is cancelled, and the old one leaves once the morph is
// done: htmx carries on from its next sibling.
export function registerAlpineMorphMatching(htmx, schedule = callback => queueMicrotask(callback)) {
    if (typeof htmx?.registerExtension !== 'function') return false;
    htmx.registerExtension('iridium-alpine-morph', {
        init: api => {
            const isSoftMatch = api?.isSoftMatch;
            if (typeof isSoftMatch !== 'function') return;
            api.isSoftMatch = (oldNode, newNode) => {
                if (hasAlpineData(oldNode) !== hasAlpineData(newNode)) return false;
                if (oldNode.tagName === 'TEMPLATE' && newNode.tagName === 'TEMPLATE' && !sameTemplate(oldNode, newNode)) return false;
                if (isOtherRow(oldNode, newNode)) return false;
                return isSoftMatch(oldNode, newNode);
            };
        },
        htmx_before_swap: (_element, detail) => {
            for (const { target, fragment, swapSpec } of detail?.tasks || []) {
                if (!/Morph$/.test(swapSpec?.style || '')) continue;
                followRepeaterRows(typeof target === 'string' ? globalThis.document.querySelector(target) : target, fragment);
            }
        },
        htmx_before_morph_node: (_element, detail) => {
            const oldNode = detail?.oldNode;
            const newNode = detail?.newNode;
            if (!oldNode?.parentNode || typeof newNode?.cloneNode !== 'function' ||
                hasAlpineData(oldNode) === hasAlpineData(newNode)) {
                carryTemplateRenders(oldNode, newNode);
                carryDateInput(oldNode, newNode);
                return undefined;
            }
            oldNode.parentNode.insertBefore(newNode.cloneNode(true), oldNode);
            schedule(() => oldNode.remove());
            return false;
        },
    });
    return true;
}

// HTMX owns swapped markup; process its attributes before Alpine initializes
// the new component tree.
export function registerHtmxAlpineProcessing(Alpine, htmx, documentRef = globalThis.document) {
    if (
        !documentRef?.body?.addEventListener ||
        typeof Alpine?.nextTick !== 'function' ||
        typeof Alpine?.initTree !== 'function' ||
        typeof htmx?.process !== 'function'
    ) {
        return () => {};
    }

    const rootsFor = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        const newContent = Array.isArray(detail.newContent) ? detail.newContent : [];
        return [...new Set((newContent.length > 0 ? newContent : [target]).filter(Boolean))];
    };

    const initialise = root => {
        if (root.isConnected === false) return;
        htmx.process(root);
        // HTMX 4 emits before:settle after inserting the nodes but before it
        // processes them. Initialising here prevents Alpine from evaluating a
        // child expression without the new component's parent state.
        if (typeof root.matches === 'function' && !alpineIsWaiting()) Alpine.initTree(root);
    };

    const swapStyle = (detail, target) => {
        const task = (Array.isArray(detail.tasks) ? detail.tasks : [])
            .find(candidate => candidate?.target === target || candidate?.target === `#${target.id}`);
        return task?.swapSpec?.style || String(detail.ctx?.swap || '').trim().split(/\s+/)[0] || '';
    };

    const handleBeforeSwap = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        if (!target?.matches?.('[data-content]')) return;
        const style = swapStyle(detail, target);
        // A morph (ctx.Reload's soft reload) keeps the existing nodes, and
        // alpine-compat copies each old node's Alpine scope onto its
        // replacement. Destroying the tree first would leave every kept
        // component without state, so only tear down replacing swaps.
        if (/Morph$/.test(style)) return;
        // htmx announces the swap of an answer it won't swap too, an error
        // page under config.noSwap, and the page stays on screen.
        if (style === 'none') return;

        // Panel navigation replaces the page, rather than updating the
        // current form. Destroy the outgoing Alpine tree before the new one
        // initialises so the two never share refs or listeners.
        // Form and table requests target their own roots and are unaffected.
        Alpine.destroyTree?.(target);
    };

    const handleBeforeSettle = event => {
        rootsFor(event).forEach(initialise);
    };

    // Alpine can bind hx-* attributes in effects that run after initTree.
    // Process the roots again once those effects have flushed.
    const handleAfterSettle = event => {
        const roots = rootsFor(event);
        Alpine.nextTick(() => roots.forEach(initialise));
    };

    // An outer swap settles on the element it removed (and a request whose
    // source left the page swaps from there); htmx reports those on document.
    const removers = [
        onHtmxEvent('htmx:before:swap', handleBeforeSwap, documentRef),
        onHtmxEvent('htmx:before:settle', handleBeforeSettle, documentRef),
        onHtmxEvent('htmx:after:settle', handleAfterSettle, documentRef),
    ];
    return () => removers.forEach(remove => remove());
}
