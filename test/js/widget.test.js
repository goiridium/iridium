import test from 'node:test';
import assert from 'node:assert/strict';

import createWidget from '../../static/js/components/widget.js';

// mount starts the component on the place of a widget, whose content is a
// table when table names one, and records what it asks for.
function mount(t, { table } = {}) {
    const previous = { window: globalThis.window, CustomEvent: globalThis.CustomEvent };
    const asked = [];
    globalThis.window = Object.assign(new EventTarget(), {
        location: { search: '?period=today' },
        htmx: { ajax: (method, url, options) => asked.push({ method, url, ...options }) },
    });
    globalThis.window.addEventListener('refresh-table', event => asked.push(event.detail));
    const root = Object.assign(new EventTarget(), {
        dataset: { widget: '/desks/{id}/beds', widgetUrl: '/admin/desks/7/beds/widget' },
        content: 'the widget',
        querySelector: selector => (selector === '[data-table-widget] [data-table-root]' && table ? { id: table } : null),
        replaceChildren() { root.content = ''; },
    });
    const widget = Object.assign(createWidget(), { $root: root });
    widget.init();
    t.after(() => Object.assign(globalThis, previous));
    // refused sends the event of a request the server answered with status,
    // and reports whether it goes on to the page, which reports it.
    const refused = status => {
        const event = new CustomEvent('htmx:response:error', { detail: { ctx: { response: { status } } } });
        let stopped = false;
        event.stopPropagation = () => { stopped = true; };
        root.dispatchEvent(event);
        root.dispatchEvent(new CustomEvent('htmx:finally:request'));
        return !stopped;
    };
    return { widget, root, asked, refused };
}

const refresh = slug => window.dispatchEvent(new CustomEvent(`iridium-refresh-widget:${slug}`));

test('the server refreshes the widget it names, in its place, with the page\'s query', t => {
    const { widget, root, asked } = mount(t);

    refresh('/desks/{id}/visits');
    assert.deepEqual(asked, [], 'another widget was named');

    refresh('/desks/{id}/beds');
    assert.deepEqual(asked, [{
        method: 'GET', url: '/admin/desks/7/beds/widget?period=today',
        source: root, target: root, swap: 'outerMorph', push: 'false',
    }]);

    widget.destroy();
    refresh('/desks/{id}/beds');
    assert.equal(asked.length, 1, 'the widget has left the page');
});

test('a table refreshes itself, which keeps its page and search', t => {
    const { asked } = mount(t, { table: 'beds-table' });
    refresh('/desks/{id}/beds');
    assert.deepEqual(asked, [{ table: 'beds-table' }]);
});

test('a widget hidden from the user now leaves the page, with no error', t => {
    const { root, refused } = mount(t);
    refresh('/desks/{id}/beds');
    assert.equal(refused(500), true, 'another failure is reported');
    assert.equal(root.content, 'the widget');

    refresh('/desks/{id}/beds');
    assert.equal(refused(403), false);
    assert.equal(root.content, '');
});

test('a refused request of the user\'s own is reported', t => {
    const { root, refused } = mount(t);
    refresh('/desks/{id}/beds');
    refused(500);
    assert.equal(refused(403), true);
    assert.equal(root.content, 'the widget');
});
