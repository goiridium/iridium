import test, { beforeEach } from 'node:test';
import assert from 'node:assert/strict';

import {
    BUILD_HEADER,
    LOAD_PAUSE,
    NEW_BUILD_TOAST_ID,
    NOTICE_DELAY,
    registerBuildCheck,
    reloadForNewBuild,
} from '../../static/js/utils/build.js';

beforeEach(t => {
    t.mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1_800_000_000_000 });
});

// A page of the build "old". Its tab's session storage outlives it.
function openPage(t, { build = 'old', storage = new Map() } = {}) {
    const documentRef = new EventTarget();
    documentRef.body = new EventTarget();
    documentRef.activeElement = documentRef.body;
    documentRef.querySelector = () => build && { getAttribute: () => build };
    const toasts = new Map();
    documentRef.getElementById = id => toasts.get(id) ?? null;

    const windowRef = new EventTarget();
    windowRef.sessionStorage = storage && {
        getItem: key => storage.get(key) ?? null,
        setItem: (key, value) => storage.set(key, value),
    };
    windowRef.reloads = 0;
    windowRef.location = { reload() { windowRef.reloads++; } };
    windowRef.notices = [];
    windowRef.addEventListener('notify', event => {
        windowRef.notices.push(event.detail);
        toasts.set(event.detail.id, {});
    });
    windowRef.addEventListener('toast-burn', event => toasts.delete(event.detail.id));

    registerBuildCheck(documentRef, windowRef);

    // Sends a request, a panel link's unless told otherwise, and gives it an
    // answer from the build answering.
    const request = (answering, { method = 'GET', target = 'content', sourceEvent = { type: 'click' }, headers = {}, hx = {} } = {}) => {
        const ctx = { target: { id: target }, sourceEvent, request: { method, action: '/admin/logs', headers } };
        documentRef.body.dispatchEvent(Object.assign(new Event('htmx:config:request'), { detail: { ctx } }));
        ctx.response = { headers: new Headers(answering ? { [BUILD_HEADER]: answering } : {}) };
        ctx.hx = hx;
        documentRef.body.dispatchEvent(Object.assign(new Event('htmx:before:response'), { detail: { ctx } }));
        return { named: ctx.request.headers[BUILD_HEADER], redirect: ctx.hx.redirect };
    };
    return { documentRef, windowRef, storage, toasts, request, wait: ms => t.mock.timers.tick(ms) };
}

const refresh = { target: 'logs-table' };
// How htmx asks for the page an HX-Location names.
const afterSave = { sourceEvent: {} };

test('a panel link names the build of the page it is on', t => {
    const page = openPage(t);
    assert.equal(page.request('old').named, 'old');
    assert.equal(page.request('old', { target: '', sourceEvent: {}, headers: { 'HX-History-Restore-Request': 'true' } }).named, 'old', 'Back');
    assert.equal(page.request('old', refresh).named, undefined, 'a table refresh');
    assert.equal(page.request('old', { method: 'POST' }).named, undefined, 'a save');
    assert.equal(page.request('old', afterSave).named, undefined, 'the page a save moves on to');
    page.wait(NOTICE_DELAY);
    assert.deepEqual(page.windowRef.notices, []);
});

test('a page that does not name its build is left alone', t => {
    const page = openPage(t, { build: null });
    assert.deepEqual(page.request('new'), { named: undefined, redirect: undefined });
    page.request('new', refresh);
    page.wait(NOTICE_DELAY);
    assert.deepEqual(page.windowRef.notices, []);
});

// HTMXPreload fetches a link when it is pressed, without the header.
test('a link fetched ahead from another build loads the page in full', t => {
    const page = openPage(t);
    assert.equal(page.request('new').redirect, '/admin/logs');
});

test('the redirect the server gave stands', t => {
    const page = openPage(t);
    assert.equal(page.request('new', { hx: { redirect: '/admin/logs?page=2' } }).redirect, '/admin/logs?page=2');

    const back = openPage(t);
    const restore = { target: '', sourceEvent: {}, headers: { 'HX-History-Restore-Request': 'true' }, hx: { refresh: 'true' } };
    assert.equal(back.request('new', restore).redirect, undefined);
});

// Halfway through a deploy two builds answer in turn, so the page loaded in
// full can be the old one again.
test('a page that comes back old is not loaded in full again at once', t => {
    const storage = new Map();
    openPage(t, { storage }).request('new', { hx: { redirect: '/admin/logs' } });

    const page = openPage(t, { storage });
    assert.deepEqual(page.request('new'), { named: undefined, redirect: undefined });
    page.request('new', refresh);
    page.wait(NOTICE_DELAY);
    assert.deepEqual(page.windowRef.notices, [], 'nor is there anything newer to load yet');

    page.wait(LOAD_PAUSE);
    assert.equal(page.request('old').named, 'old');
});

test('the notice loads the page again once, too', t => {
    const page = openPage(t);
    reloadForNewBuild(page.windowRef);
    assert.equal(page.windowRef.reloads, 1);
    assert.equal(page.request('new').named, undefined);
});

test('without session storage a page is never loaded in full, only told', t => {
    const page = openPage(t, { storage: null });
    assert.deepEqual(page.request('new'), { named: undefined, redirect: undefined });
    page.wait(NOTICE_DELAY);
    assert.equal(page.windowRef.notices.length, 1);
});

test('any other answer from another build says so once', t => {
    const page = openPage(t);
    for (const other of [afterSave, refresh, refresh]) {
        assert.equal(page.request('new', other).redirect, undefined);
        page.wait(NOTICE_DELAY);
    }
    assert.equal(page.windowRef.notices.length, 1);
    assert.equal(page.windowRef.notices[0].id, NEW_BUILD_TOAST_ID);
    assert.equal(page.windowRef.notices[0].mustBeDismissed, true);
});

// The toast may lie over the field: on a phone it does.
test('the notice waits for someone who is typing, and makes way for them', t => {
    const page = openPage(t);
    const { documentRef, windowRef, toasts } = page;
    const field = { tagName: 'INPUT', type: 'text' };
    const shown = () => toasts.has(NEW_BUILD_TOAST_ID);
    const type = () => documentRef.dispatchEvent(new Event('input'));

    documentRef.activeElement = field;
    page.request('new', refresh);
    page.wait(5 * NOTICE_DELAY);
    assert.equal(shown(), false, 'typing');

    documentRef.activeElement = documentRef.body;
    page.wait(NOTICE_DELAY);
    assert.equal(shown(), true, 'done');

    // A field a script changed.
    type();
    assert.equal(shown(), true, 'nobody is typing');

    documentRef.activeElement = field;
    page.wait(NOTICE_DELAY);
    assert.equal(shown(), true, 'a field in focus');
    type();
    type();
    assert.equal(shown(), false, 'typing again');
    documentRef.activeElement = documentRef.body;
    page.wait(NOTICE_DELAY);
    assert.equal(shown(), true, 'done again');
    assert.equal(windowRef.notices.length, 2);

    toasts.delete(NEW_BUILD_TOAST_ID);
    documentRef.activeElement = field;
    type();
    documentRef.activeElement = documentRef.body;
    page.wait(5 * NOTICE_DELAY);
    assert.equal(shown(), false, 'dismissed');
});
