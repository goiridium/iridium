import { onHtmxEvent } from './htmx_events.js';
import { isHistoryRestore } from './history_return.js';
import { t } from './i18n.js';
import { keyBelongsToField } from './shortcut.js';
import { readStorage, writeStorage } from './storage.js';

// A page stays open across a deploy and keeps the scripts and styles of the
// build that served it. It knows that build from its iridium-build meta, and
// the server's from each htmx answer. From a page of another build a link
// loads the next page in full (loadNewBuild in core/panel); any other request
// goes on as it is, and the page says once that a new version is available.

export const BUILD_HEADER = 'X-Iridium-Build';
export const NEW_BUILD_TOAST_ID = 'iridium-new-build';

// When this tab last loaded a page in full for another build.
const LOADED_KEY = 'iridium-build-loaded';

// How long after that another build is let be, in milliseconds. Halfway
// through a deploy servers of both builds answer, so the page loaded can be
// the old one again: one that loads content by itself would go round and
// round.
export const LOAD_PAUSE = 60_000;

// How long the notice waits before it shows, in milliseconds: until the toast
// of a save that brought the news has gone.
export const NOTICE_DELAY = 6000;

const loadedLately = windowRef =>
    Date.now() - Number(readStorage(LOADED_KEY, windowRef.sessionStorage)) < LOAD_PAUSE;
const noteLoad = windowRef => writeStorage(LOADED_KEY, String(Date.now()), windowRef.sessionStorage);

// The notice's button.
export function reloadForNewBuild(windowRef = globalThis.window) {
    noteLoad(windowRef);
    windowRef.location.reload();
}

// A panel link, or Back and Forward. The page a save or an action moves on to
// is left as it is, or its toast ("Saved") would be lost with the old page;
// htmx has no event for that request.
const isNavigation = ctx => ctx?.request?.method === 'GET'
    && (isHistoryRestore(ctx) || (ctx.target?.id === 'content' && Boolean(ctx.sourceEvent?.type)));

export function registerBuildCheck(documentRef = globalThis.document, windowRef = globalThis.window) {
    const build = documentRef.querySelector('meta[name="iridium-build"]')?.getAttribute('content');
    // A page of the app's own shell may not say.
    if (!build) return;

    // Without session storage a second load can't be told from the first.
    const mayLoad = () => Boolean(windowRef.sessionStorage) && !loadedLately(windowRef);
    let noticed = false;

    onHtmxEvent('htmx:config:request', event => {
        const ctx = event.detail?.ctx;
        if (isNavigation(ctx) && mayLoad()) ctx.request.headers[BUILD_HEADER] = build;
    }, documentRef);

    onHtmxEvent('htmx:before:response', event => {
        const ctx = event.detail?.ctx;
        const answering = ctx?.response?.headers?.get(BUILD_HEADER);
        if (!answering || answering === build || loadedLately(windowRef)) return;
        if (isNavigation(ctx) && mayLoad()) {
            noteLoad(windowRef);
            // The server has seen to a request that named the page's build.
            // A link fetched ahead (HTMXPreload) named none.
            if (ctx.hx.refresh !== 'true') ctx.hx.redirect ||= ctx.request.action;
        } else if (!noticed) {
            noticed = true;
            showNotice(documentRef, windowRef);
        }
    }, documentRef);
}

// A toast that stays until it is dismissed. It may lie over a field, so it
// waits while someone is typing, and makes way when they type again.
function showNotice(documentRef, windowRef) {
    const dispatch = (name, detail) => windowRef.dispatchEvent(new CustomEvent(name, { detail }));
    const typing = () => keyBelongsToField(documentRef.activeElement, 'a');
    let waiting = false;
    const showWhenIdle = () => {
        waiting = true;
        setTimeout(() => {
            if (typing()) return showWhenIdle();
            waiting = false;
            dispatch('notify', {
                id: NEW_BUILD_TOAST_ID,
                type: 'info',
                message: t('ui.version.available'),
                description: t('ui.version.reload'),
                reloads: true,
                mustBeDismissed: true,
            });
        }, NOTICE_DELAY);
    };
    documentRef.addEventListener('input', () => {
        if (waiting || !typing() || !documentRef.getElementById(NEW_BUILD_TOAST_ID)) return;
        dispatch('toast-burn', { id: NEW_BUILD_TOAST_ID });
        showWhenIdle();
    });
    showWhenIdle();
}
