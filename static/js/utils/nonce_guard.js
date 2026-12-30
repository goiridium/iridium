// hx-csp lets an element use htmx when its hx-nonce attribute holds the
// page's nonce. That alone trusts too much: anything that can read one
// element's attribute has the nonce, and an element with the nonce runs
// whatever script its attributes hold by then, wherever it came from (an
// Alpine binding, or hx-vals:inherited on an element around it).
//
// The guard decides from the markup the server sent, before Alpine or a
// listener sees it:
//   - An element with the nonce has it replaced by an approval, a random value
//     of this page's that means nothing in a response or a script tag. The
//     attribute stays, so a morph and Alpine's templates carry it along, and
//     an element that loses it loses the approval.
//   - The script in an approved element's attributes is noted, and htmx runs
//     no other.
//
// alpine_csp.js keeps Alpine's expressions from writing the attribute.

// htmx also takes the attribute under its data- prefix, and from an element
// around the one that uses it. The guard doesn't: an inherited nonce would
// approve whatever is put inside that element.
const OWN_NONCE = ['hx-nonce', 'data-hx-nonce'];
const HTMX_NONCES = OWN_NONCE.flatMap(name => [name, `${name}:inherited`, `${name}:append`, `${name}:inherited:append`]);
const NONCES = [...HTMX_NONCES, 'nonce'];

const selectorFor = (names, value) => names
    .map(name => `[${name.replaceAll(':', '\\:')}${value === undefined ? '' : `="${value.replace(/["\\]/g, '\\$&')}"`}]`)
    .join(', ');

// Elements under root, including those inside templates. An svg element named
// template has no content.
function forEachMatch(root, selector, visit) {
    if (!root) return;
    if (root.matches?.(selector)) visit(root);
    root.querySelectorAll?.(selector).forEach(visit);
    forEachMatch(root.content, selector, visit);
    root.querySelectorAll?.('template').forEach(template => forEachMatch(template.content, selector, visit));
}

const triggerFilters = (spec, parseTriggerSpecs) => {
    try {
        return parseTriggerSpecs(spec)
            .map(({ name }) => name.match(/^[^[]*\[([^\]]*)]/)?.[1])
            .filter(Boolean)
            .map(filter => `return (${filter})`);
    } catch {
        // htmx refuses the trigger too.
        return [];
    }
};

// The function bodies htmx makes from an attribute: its js: value, its trigger
// filters or its hx-on handlers. They are compared whole. Part of the
// server's script isn't the server's script: it may hold a user's text in a
// string.
export function scriptsIn(attributeName, value, parseTriggerSpecs) {
    const name = attributeName.replace(/^data-/, '');
    if (!name.startsWith('hx-')) return [];

    const script = value.match(/^(?:js|javascript):([\s\S]*)$/)?.[1];
    if (script !== undefined) return [`return (${script})`, `return ({${script}})`];
    if (name.startsWith('hx-trigger')) return triggerFilters(value, parseTriggerSpecs);
    if (!name.startsWith('hx-on')) return [];

    const handler = code => `with(event?.detail||{}){${code}}`;
    const event = name.slice('hx-on'.length);
    if (event) return [handler(value), ...triggerFilters(event.slice(1), parseTriggerSpecs)];
    // hx-on="click -> save(); blur -> check()"
    return value.split(/;(?=[^;]*->)/).flatMap(part => {
        const arrow = part.indexOf('->');
        if (arrow === -1) return [];
        return [
            handler(part.slice(arrow + 2).trim()),
            ...triggerFilters(part.slice(0, arrow).trim(), parseTriggerSpecs),
        ];
    });
}

const randomApproval = () => Array.from(
    globalThis.crypto.getRandomValues(new Uint8Array(16)),
    byte => byte.toString(16).padStart(2, '0'),
).join('');

export function createNonceGuard({ documentRef = globalThis.document, approval = randomApproval() } = {}) {
    const pageNonce = documentRef.querySelector('script[nonce]')?.nonce || null;
    const scripts = new Set();
    let api = null;

    const approve = element => {
        for (const { name, value } of Array.from(element.attributes)) {
            scriptsIn(name, value, api.parseTriggerSpecs).forEach(script => scripts.add(script));
        }
        element.setAttribute('hx-nonce', approval);
    };

    // Browsers blank a nonce attribute once its element is in a page whose
    // policy came in a header, and keep its value in the nonce property. Do
    // the same for elements not in the page yet.
    const hideNonce = element => {
        const nonce = element.nonce || element.getAttribute('nonce');
        element.setAttribute('nonce', '');
        element.nonce = nonce;
    };

    const takeNonce = element => {
        const given = OWN_NONCE.map(name => element.getAttribute(name)).find(value => value !== null);
        HTMX_NONCES.forEach(name => element.removeAttribute(name));
        if (given === pageNonce) approve(element);
        if (element.getAttribute('nonce')) hideNonce(element);
    };

    // Takes markup from the server: the page before Alpine starts, and the
    // nodes of a response before they are swapped in. hx-csp has given those
    // the page's nonce in place of the response's own.
    const adopt = root => {
        if (pageNonce) forEachMatch(root, selectorFor(NONCES), takeNonce);
    };

    const runsServerScriptOnly = FunctionConstructor => function (...args) {
        const script = args.at(-1);
        const compiled = new FunctionConstructor(...args);
        return {
            call(element, ...values) {
                if (scripts.has(script)) return compiled.call(element, ...values);
                console.error('Iridium: refused script the server did not send in an htmx attribute', { element, script });
                api.triggerHtmxEvent(element, 'htmx:security:violation', { reason: 'script-not-from-server' });
                return undefined;
            },
        };
    };

    return {
        adopt,
        extension: {
            init(internalAPI) {
                api = internalAPI;
                const { attributeValue, initSecurity } = api;
                // hx-csp reads the nonce through this.
                api.attributeValue = (element, name, ...rest) => {
                    if (name !== 'hx-nonce') return attributeValue(element, name, ...rest);
                    const given = element?.getAttribute?.('hx-nonce');
                    return given === approval ? pageNonce : given;
                };
                api.initSecurity = (policy, sync, async) => initSecurity(
                    policy,
                    sync && runsServerScriptOnly(sync),
                    async && runsServerScriptOnly(async),
                );
            },
            // Elements a script in the page gave the nonce, such as a toast's
            // buttons (toast_markup.js). The rest of root was taken before.
            htmx_before_process(root) {
                if (pageNonce) forEachMatch(root, selectorFor(NONCES, pageNonce), takeNonce);
            },
            htmx_before_swap(_element, detail) {
                (detail?.tasks ?? []).forEach(task => task.fragment && adopt(task.fragment));
            },
        },
    };
}
