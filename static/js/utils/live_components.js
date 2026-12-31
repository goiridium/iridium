import { onHtmxEvent } from './htmx_events.js';

// The broker sends this in place of events it could not deliver.
export const RESYNC_EVENT = 'iridium-resync';

// The tables and forms the stream keeps up to date.
const LIVE = '[data-syncable][id]';

// The events sent to one of them end in its id.
const OWN_EVENTS = ['sync-', 'record-changed-', 'record-deleted-', 'record-invalid-'];

// How long htmx keeps an answer it fetched before the click (its preload
// extension, which config.HTMXPreload turns on).
const FETCHED_AHEAD_MS = 5000;

// eventFor returns the name and the detail of the event that tells the
// component with this id what a message of the stream says, or null for a
// message about others. A message to every component whose id starts with a
// prefix becomes the event each already listens for.
function eventFor(id, { type, payload }) {
    const { prefix, eventName, detail } = payload || {};
    switch (type) {
        case RESYNC_EVENT:
            return ['sync-' + id, { resync: true }];
        case 'fe-sync-prefix':
            return prefix && id.startsWith(prefix) ? ['sync-' + id, { prefix }] : null;
        case 'fe-event-prefix':
            return prefix && eventName && id.startsWith(prefix)
                ? [`${eventName}-${id}`, { ...(typeof detail === 'object' ? detail : null), prefix }]
                : null;
        default:
            return OWN_EVENTS.some(name => type === name + id) ? [type, payload] : null;
    }
}

export function liveComponents(root = globalThis.document) {
    return [...(root?.querySelectorAll?.(LIVE) || [])];
}

// tellComponents gives a message of the stream to those of components it is
// about.
export function tellComponents(message, components, documentRef = globalThis.document) {
    components.forEach(({ id }) => {
        const [name, detail] = eventFor(id, message) || [];
        if (!name) return;
        documentRef.body?.dispatchEvent(new CustomEvent(name, {
            bubbles: true,
            composed: true,
            detail: { ...detail, sse: true },
        }));
    });
}

// followArrivals tells the tables and forms a response brings what the stream
// said while they were on their way: their rows were read before that, and
// they couldn't listen until they were in the page. The page gives it each
// message of the stream (note), and later runs its callback once Alpine has
// set new components up.
export function followArrivals(later, documentRef = globalThis.document, now = () => performance.now()) {
    const fetchedAhead = new WeakSet();
    const sent = new Map(); // each request under way, and when it was sent
    const swaps = new WeakMap(); // each part of a swap: its target, and when its request was sent
    const messages = new Map(); // the newest of each, oldest first

    const listeners = [
        onHtmxEvent('htmx:config:request', ({ target, detail }) => {
            if (target?._htmx?.preload) fetchedAhead.add(detail.ctx);
        }, documentRef),
        onHtmxEvent('htmx:before:request', ({ detail }) => {
            sent.set(detail.ctx, now() - (fetchedAhead.has(detail.ctx) ? FETCHED_AHEAD_MS : 0));
        }, documentRef),
        onHtmxEvent('htmx:finally:request', ({ detail }) => { sent.delete(detail.ctx); }, documentRef),
        onHtmxEvent('htmx:before:swap', ({ detail }) => {
            const since = sent.get(detail.ctx) ?? 0;
            detail.tasks?.forEach(task => swaps.set(task, { since, target: task.target }));
        }, documentRef),
        onHtmxEvent('htmx:after:settle', ({ detail }) => {
            const { since = 0, target } = swaps.get(detail.task) || {};
            // One that was refreshed by itself has been listening all along.
            const components = new Set((detail.newContent || []).flatMap(node =>
                [...(node.matches?.(LIVE) ? [node] : []), ...liveComponents(node)]));
            components.delete(target);
            if (components.size === 0) return;
            later(() => messages.forEach(({ at, message }) => {
                if (at < since) return;
                tellComponents(message, [...components].filter(({ isConnected }) => isConnected), documentRef);
            }));
        }, documentRef),
    ];

    return {
        note(message) {
            const at = now();
            const needed = Math.min(at - FETCHED_AHEAD_MS, ...sent.values());
            for (const [key, earlier] of messages) {
                if (earlier.at >= needed) break;
                messages.delete(key);
            }
            const key = JSON.stringify(message);
            messages.delete(key);
            messages.set(key, { at, message });
        },
        stop: () => listeners.forEach(remove => remove()),
    };
}
