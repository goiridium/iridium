import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// The script core/asset writes after the theme link, read from its Go source:
// the string literals that make up themeLinkScript, joined.
function themeLinkScript() {
    const source = readFileSync(new URL('../../core/asset/registry.go', import.meta.url), 'utf8');
    const start = source.indexOf('const themeLinkScript =');
    const end = source.indexOf('\n\n', start);
    return [...source.slice(start, end).matchAll(/`([^`]*)`/g)].map(match => match[1]).join('');
}

const themes = [
    { name: 'slate', href: '/static/registered/app/slate.css' },
    { name: 'ocean', href: '/static/registered/app/ocean.css' },
];

// Runs the script against a theme link whose server default is ocean and a
// browser that saved `saved`, and returns the link and the root's dataset.
function run(saved, { storageThrows = false, defaultHref = '/static/registered/app/ocean.css' } = {}) {
    const attributes = {};
    const link = {
        dataset: { theme: defaultHref ? 'ocean' : '', themes: JSON.stringify(themes), ...(defaultHref ? { defaultHref } : {}) },
        setAttribute(name, value) { attributes[name] = value; },
        attributes,
    };
    const document = {
        documentElement: { dataset: {} },
        getElementById: id => (id === 'iridium-theme' ? link : null),
    };
    const localStorage = {
        getItem(key) {
            if (storageThrows) throw new Error('blocked');
            return key === 'iridium-theme' ? saved : null;
        },
    };
    new Function('document', 'localStorage', themeLinkScript())(document, localStorage);
    return { link, root: document.documentElement.dataset };
}

test('a saved registered theme is the only stylesheet the link loads', () => {
    const { link, root } = run('slate');
    assert.equal(link.attributes.href, '/static/registered/app/slate.css');
    assert.equal(link.dataset.theme, 'slate');
    assert.equal(root.theme, 'slate');
});

test('no saved theme, an unknown one or blocked storage loads the server default', () => {
    for (const options of [[null], ['https://evil.example/theme.css'], ['slate', { storageThrows: true }]]) {
        const { link } = run(...options);
        assert.equal(link.attributes.href, '/static/registered/app/ocean.css');
        assert.equal(link.dataset.theme, 'ocean');
    }
});

test("a saved choice of Iridium's built-in theme loads no theme stylesheet", () => {
    const { link } = run('default');
    assert.equal(link.attributes.href, undefined);
    assert.equal(link.dataset.theme, '');
});

test('without a default theme the link loads nothing until a theme is saved', () => {
    assert.equal(run(null, { defaultHref: '' }).link.attributes.href, undefined);
    assert.equal(run('ocean', { defaultHref: '' }).link.attributes.href, '/static/registered/app/ocean.css');
});
