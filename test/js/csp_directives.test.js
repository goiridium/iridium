import test from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

import { generateRuntimeFunction } from '@alpinejs/csp/src/parser.js';

// Every Alpine expression written literally in a view must work in the Alpine
// CSP build, which Iridium ships for CSPMode. Its parser has a small grammar
// (no template literals, arrow functions, `?.`, `??` or keywords such as
// `new`), its evaluator only sees the component scope (no `window`, `Object`
// or other globals), and it refuses property assignments, which rules out
// x-model on a member such as `filters.Region`.

const root = fileURLToPath(new URL('../../', import.meta.url));
const viewDir = join(root, 'view');

// Directives whose value is not a JavaScript expression.
const notExpression = /^x-(ref|cloak|ignore|teleport|transition|collapse|sort:group)\b/;
const directive = /(?<=\s)(x-[\w:.-]+|@[\w:.-]+|:[\w.-]+)="([^"]*)"/g;
const globalName = /(^|[^\w$.'"])(window|document|console|Math|JSON|Number|String|Object|Array|Date|parseInt|parseFloat|setTimeout|setInterval|localStorage|sessionStorage|navigator|location|history|fetch|alert|confirm|globalThis|htmx|Alpine)\b/;

function templFiles(dir) {
    return readdirSync(dir, { withFileTypes: true }).flatMap(entry => {
        const path = join(dir, entry.name);
        if (entry.isDirectory()) return templFiles(path);
        return entry.name.endsWith('.templ') ? [path] : [];
    });
}

function unescapeAttribute(value) {
    return value
        .replaceAll('&quot;', '"')
        .replaceAll('&#39;', "'")
        .replaceAll('&lt;', '<')
        .replaceAll('&gt;', '>')
        .replaceAll('&amp;', '&');
}

function directives() {
    const found = [];
    for (const path of templFiles(viewDir)) {
        const text = readFileSync(path, 'utf8');
        for (const match of text.matchAll(directive)) {
            const [, name, raw] = match;
            if (notExpression.test(name)) continue;
            const line = text.slice(0, match.index).split('\n').length;
            found.push({ where: `${relative(root, path)}:${line}`, name, expression: unescapeAttribute(raw) });
        }
    }
    return found;
}

function problemWith({ name, expression }) {
    let source = expression.trim();
    if (source === '') return null;
    // x-for's value is `item in items`; only the list is an expression.
    if (name.startsWith('x-for')) source = source.split(/\s+(?:in|of)\s+/).pop();
    // x-model writes by assigning to its expression.
    if (name.startsWith('x-model') && /[.[]/.test(source)) {
        return 'x-model on a property: the CSP build refuses property assignments';
    }
    try {
        generateRuntimeFunction(source);
    } catch (error) {
        return error.message;
    }
    const global = source.match(globalName);
    if (global) return `"${global[2]}" is a global, which the CSP build cannot reach`;
    return null;
}

test('the scan finds the views\' Alpine directives', () => {
    const found = directives();
    assert.ok(found.length > 300, `expected the views' directives, found ${found.length}`);
    assert.ok(found.some(item => item.name === 'x-data' && item.expression === 'global_body'));
});

test('every Alpine expression in the views works in the CSP build', () => {
    const problems = directives()
        .map(item => ({ ...item, problem: problemWith(item) }))
        .filter(item => item.problem)
        .map(item => `${item.where} ${item.name}="${item.expression}": ${item.problem}`);
    assert.deepEqual(problems, []);
});

test('JSON in an expression keeps its characters only without unicode escapes', () => {
    // Evaluating reaches for DOM classes the parser checks values against.
    globalThis.HTMLIFrameElement ??= class {};
    globalThis.HTMLScriptElement ??= class {};
    const args = expression => generateRuntimeFunction(expression)({
        scope: { global_form: (touched, recordChange) => ({ touched, recordChange }) },
    });

    // What csp.AlpineJSON writes for the form's x-data.
    const plain = args('global_form(["Notes&Links"], {"recordId":"R&D"}, true)');
    assert.deepEqual(plain.touched, ['Notes&Links']);
    assert.equal(plain.recordChange.recordId, 'R&D');

    // encoding/json's default escapes & as a unicode escape, which the
    // parser doesn't decode.
    const escaped = args(`global_form([], {"recordId":"R${'\\'}u0026D"}, true)`);
    assert.equal(escaped.recordChange.recordId, 'Ru0026D');
});

// What the table's filters write for a dotted key (a nested Owner.Name
// filter) and a key with a quote: filters.Owner.Name read the wrong value and
// 'O'Brien' ended the string early.
test('filter expressions keep a dotted or quoted key whole', () => {
    globalThis.HTMLIFrameElement ??= class {};
    globalThis.HTMLScriptElement ??= class {};
    const calls = [];
    const scope = {
        filters: { 'Owner.Name': 'Ada', "O'Brien": 'on' },
        setFilter: (key, value) => calls.push([key, value]),
        $event: { target: { value: 'x', checked: true } },
    };
    const run = expression => generateRuntimeFunction(expression)({ scope });

    assert.equal(run(`filters["Owner.Name"] || ''`), 'Ada');
    assert.equal(run(`filters["O'Brien"] || false`), 'on');
    run(`setFilter("O'Brien", $event.target.checked == true ? 'true' : '')`);
    assert.deepEqual(calls, [["O'Brien", 'true']]);

    // The old forms.
    assert.throws(() => run(`filters.Owner.Name || false`));
    assert.throws(() => run(`setFilter('O'Brien', $event.target.value)`));
});

test('the check refuses what the CSP build refuses', () => {
    const refused = [
        { name: ':style', expression: '`left: ${menuX}px;`' },
        { name: ':data-disabled', expression: 'Object.keys(columnWidths).length === 0' },
        { name: 'x-model', expression: 'filters.Region' },
        { name: '@click', expression: 'items.forEach(item => remove(item))' },
        { name: ':value', expression: 'filters.Region ?? ""' },
    ];
    for (const item of refused) assert.ok(problemWith(item), `${item.expression} should be refused`);

    const accepted = [
        { name: 'x-model', expression: 'search' },
        { name: ':style', expression: 'contextMenuStyle()' },
        { name: '@click', expression: "setFilter('Region', $event.target.value)" },
        { name: 'x-for', expression: 'item in visibleItems()' },
    ];
    for (const item of accepted) assert.equal(problemWith(item), null, item.expression);
});
