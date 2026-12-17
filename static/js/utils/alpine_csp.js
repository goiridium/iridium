import { Evaluator } from '@alpinejs/csp/src/parser.js';

// In CSPMode, htmx runs only on elements carrying the page's nonce, so markup
// injected into a page can't send requests or run script through it. Alpine
// still evaluates that markup, though, and its CSP build leaves expressions
// ways to take the nonce from another element or to reach htmx behind the
// check. These close them. nonce_guard.js is the other half.

// Reading the nonce property of a style or link element, copying an attribute
// from one element to another, and the methods that parse markup which
// Alpine's own list doesn't name (browsers are only now adding them).
const refusedName = /^(?:nonce|setNamedItem(?:NS)?|(?:append|prepend|before|after|replaceWith|stream\w*)HTML(?:Unsafe)?)$/;

// What htmx keeps about a request ($event.detail.ctx) and about an element
// (element._htmx). Changing either changes what an element with the nonce
// sends, or what the page takes for the server's response. They are told by
// their shape: x-for reaches an object's values without naming a property.
const isHtmxState = value => ('sourceElement' in value && 'sourceEvent' in value) ||
    ('triggerSpecs' in value && 'listeners' in value);

export function restrictExpressions(evaluator = Evaluator.prototype) {
    const { checkForDangerousKeywords, checkForDangerousValues } = evaluator;
    if (typeof checkForDangerousKeywords !== 'function' || typeof checkForDangerousValues !== 'function') {
        throw new Error("Alpine's CSP evaluator has changed: expressions can't be restricted");
    }
    evaluator.checkForDangerousKeywords = function (keyword) {
        const name = checkForDangerousKeywords.call(this, keyword);
        if (typeof name === 'string' && refusedName.test(name)) {
            throw new Error(`Accessing "${name}" is prohibited in CSPMode`);
        }
        return name;
    };
    // htmx makes these objects with the properties they are told by, so one
    // that passed needs no second look.
    const passed = new WeakSet();
    evaluator.checkForDangerousValues = function (value) {
        checkForDangerousValues.call(this, value);
        if (value === null || typeof value !== 'object' || passed.has(value)) return;
        if (isHtmxState(value)) {
            throw new Error("Accessing htmx's request context or element state is prohibited in CSPMode: pass $event to a component method");
        }
        passed.add(value);
    };
}

// A binding to the nonce attribute, in any of the forms Alpine accepts:
// :hx-nonce, x-bind:data-hx-nonce, x-bind.modifier:hx-nonce:inherited, or a
// key of an x-bind object, whose name keeps its capitals. It is renamed to a
// directive that doesn't exist, so Alpine skips it.
export function refuseNonceBindings(Alpine) {
    const binding = Alpine.prefixed('bind');
    Alpine.mapAttributes(attribute => {
        if (!attribute.name.startsWith(binding) || !/nonce/i.test(attribute.name)) return attribute;
        console.error(`Iridium: refused ${attribute.name}: an expression can't set the page's nonce`);
        return { name: Alpine.prefixed('refused-binding'), value: '' };
    });
}
