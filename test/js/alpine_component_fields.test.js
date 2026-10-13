import test from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

// Alpine runs a component's methods against all the scopes around it, and a
// property the component never declared is written to the outermost one (the
// page's global_body). Every instance then shares it: each tooltip's init
// replaced the others' listeners, and one form's save state leaked into the
// next form. So every property a component assigns must be declared in its
// data object, apart from the few that deliberately write a parent's state.
const writesParentState = new Map([
    ['static/js/components/nav_bar.js', ['sidebarState']],
    ['static/js/components/tab_button.js', ['currentTab']],
]);

const root = fileURLToPath(new URL('../../', import.meta.url));
const componentDir = join(root, 'static/js/components');

function componentFiles(dir) {
    return readdirSync(dir, { withFileTypes: true }).flatMap(entry => {
        const path = join(dir, entry.name);
        if (entry.isDirectory()) return componentFiles(path);
        return entry.name.endsWith('.js') ? [path] : [];
    });
}

test('components declare every property they assign', () => {
    const undeclared = [];
    for (const path of componentFiles(componentDir)) {
        const file = relative(root, path);
        const source = readFileSync(path, 'utf8');
        const declared = new Set([
            ...[...source.matchAll(/^\s{4,8}(_?[A-Za-z]\w*)\s*:/gm)].map(match => match[1]),
            ...[...source.matchAll(/^\s{4,8}(?:get|set)\s+(\w+)\s*\(/gm)].map(match => match[1]),
        ]);
        const allowed = writesParentState.get(file) || [];
        const assigned = new Set([...source.matchAll(/this\.(_?[A-Za-z]\w*)\s*=(?!=)/g)].map(match => match[1]));
        for (const name of assigned) {
            if (!declared.has(name) && !allowed.includes(name)) undeclared.push(`${file}: ${name}`);
        }
    }
    assert.deepEqual(undeclared, []);
});
