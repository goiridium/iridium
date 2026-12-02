import test from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

// Releases with published advisories that the lockfile once held (maintainers/AUDIT.md
// DEP1 and DEP2). A lockfile that brings one back, from a merge that takes
// the other side say, fails here instead of shipping or running it again.

const root = fileURLToPath(new URL('../../', import.meta.url));
const lock = JSON.parse(readFileSync(join(root, 'package-lock.json'), 'utf8'));

const npmFloors = {
    dompurify: '3.4.17',
    vite: '6.4.6',
    'source-map-js': '1.2.2',
};

function compareVersions(a, b) {
    const x = a.split('.').map(Number);
    const y = b.split('.').map(Number);
    for (let i = 0; i < 3; i++) {
        if (x[i] !== y[i]) return x[i] < y[i] ? -1 : 1;
    }
    return 0;
}

test('the lockfile holds no release older than its advisories allow', () => {
    for (const [name, floor] of Object.entries(npmFloors)) {
        const version = lock.packages[`node_modules/${name}`]?.version;
        assert.ok(version, `${name} is not in package-lock.json`);
        assert.ok(compareVersions(version, floor) >= 0, `${name} ${version} is older than ${floor}`);
    }
});

// Go modules with advisories in packages Iridium itself doesn't import (its
// tests and the templ CLI do; maintainers/AUDIT.md DEP3).
const goFloors = {
    'golang.org/x/net': '0.62.0',
    'github.com/andybalholm/brotli': '1.2.7',
};

test('go.mod requires no module older than its advisories allow', () => {
    const goMod = readFileSync(join(root, 'go.mod'), 'utf8');
    for (const [path, floor] of Object.entries(goFloors)) {
        const pattern = new RegExp(`^\\s*${path.replaceAll('.', '\\.')}\\s+v(\\d+\\.\\d+\\.\\d+)`, 'm');
        const version = goMod.match(pattern)?.[1];
        assert.ok(version, `${path} is not in go.mod`);
        assert.ok(compareVersions(version, floor) >= 0, `${path} ${version} is older than ${floor}`);
    }
});

// Go 1.27.0 and 1.27.1's HTTP/2 server has four advisories, fixed in 1.27.2:
// the go line makes every app build Iridium with a fixed standard library.
test('go.mod requires a Go release with the HTTP/2 server fixes', () => {
    const goMod = readFileSync(join(root, 'go.mod'), 'utf8');
    const version = goMod.match(/^go (\d+\.\d+(?:\.\d+)?)\s*$/m)?.[1];
    assert.ok(version, 'go.mod has no go line');
    assert.ok(compareVersions(version.split('.').length === 2 ? `${version}.0` : version, '1.27.2') >= 0,
        `go.mod's go line is ${version}, older than 1.27.2`);
});

// Browsers run the committed bundle, not the lockfile: an upgrade without a
// rebuild still ships the old sanitizer.
test('the shipped bundle carries the locked DOMPurify', () => {
    const chunks = join(root, 'static/assets/js/chunks');
    const cores = readdirSync(chunks).filter(name => /^iridium\.core-[^.]+\.js$/.test(name));
    assert.equal(cores.length, 1, `expected one core chunk, found ${cores.join(', ') || 'none'}`);
    const bundle = readFileSync(join(chunks, cores[0]), 'utf8');
    const bundled = bundle.match(/\.version="(\d+\.\d+\.\d+)",[\w$]+\.removed=\[\]/)?.[1];
    assert.equal(bundled, lock.packages['node_modules/dompurify'].version, 'the bundle\'s DOMPurify is not the locked one');
});
