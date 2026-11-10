import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

// A tool run through npx or npm exec must be one that npm ci installs from
// package-lock.json: a direct dependency, locked with an integrity hash, or an
// executable of one. Anything else makes npx fetch whatever the registry
// offers that day and run it with the builder's rights, and the asset build
// commits what it writes. Each call also passes --no, so a missing install
// fails instead of downloading.

const root = fileURLToPath(new URL('../../', import.meta.url));
const manifest = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8'));
const lock = JSON.parse(readFileSync(join(root, 'package-lock.json'), 'utf8'));
const registry = 'https://registry.npmjs.org/';

const direct = { ...manifest.dependencies, ...manifest.devDependencies };
const lockedRoot = { ...lock.packages[''].dependencies, ...lock.packages[''].devDependencies };

function locked(name) {
    const entry = lock.packages[`node_modules/${name}`];
    return entry && entry.integrity && entry.resolved?.startsWith(registry) ? entry : undefined;
}

// The direct dependency that installs a target: the package itself, or the
// one whose executable it names.
function installer(target) {
    if (Object.hasOwn(direct, target)) {
        return target;
    }
    return Object.keys(direct).find(name => Object.hasOwn(locked(name)?.bin ?? {}, target));
}

function splitSpec(target) {
    const at = target.indexOf('@', 1);
    return at < 0 ? [target, ''] : [target.slice(0, at), target.slice(at + 1)];
}

// Each npx or npm exec call in a command: its flags and its target.
function calls(command) {
    const found = [];
    const pattern = /(?:^|[\s;&|(])(npx|npm\s+exec)\s+([^;&|\n]*)/g;
    for (const match of command.matchAll(pattern)) {
        const words = match[2].trim().split(/\s+/);
        const flags = [];
        let target;
        let separated = false;
        for (let i = 0; i < words.length; i++) {
            const word = words[i];
            if (word === '--') {
                target = words[i + 1];
                separated = true;
                break;
            }
            if (!word.startsWith('-')) {
                target = word;
                break;
            }
            flags.push(word);
            if (/^(-p|--package|-c|--call)$/.test(word)) {
                // A package or command given as a flag value is not checked
                // here, so refuse the form rather than pass it unchecked.
                flags.push(`unsupported:${word}`);
                i++;
            }
        }
        found.push({ text: match[0].trim(), flags, target, separated });
    }
    return found;
}

function commandSources() {
    const sources = Object.entries(manifest.scripts ?? {}).map(([name, script]) => [`package.json scripts.${name}`, script]);
    for (const dir of ['.github/workflows', 'scripts']) {
        const full = join(root, dir);
        if (!existsSync(full)) {
            continue;
        }
        for (const file of readdirSync(full)) {
            if (/\.(ya?ml|sh)$/.test(file)) {
                const text = readFileSync(join(full, file), 'utf8')
                    .split('\n')
                    .filter(line => !line.trimStart().startsWith('#'))
                    .join('\n');
                sources.push([`${dir}/${file}`, text]);
            }
        }
    }
    return sources;
}

test('every npx and npm exec target is installed from the lockfile', () => {
    const problems = [];
    let checked = 0;
    for (const [source, text] of commandSources()) {
        for (const call of calls(text)) {
            checked++;
            const where = `${source}: ${call.text}`;
            if (!call.target) {
                problems.push(`${where}: no target`);
                continue;
            }
            if (call.flags.some(flag => flag.startsWith('unsupported:'))) {
                problems.push(`${where}: name the tool as the target, not through -p or -c`);
                continue;
            }
            if (!call.flags.includes('--no')) {
                problems.push(`${where}: pass --no so a missing install fails instead of downloading`);
            }
            // After --no, npm takes the tool's own flags (-i, --project) for
            // its options unless -- ends them.
            if (!call.separated) {
                problems.push(`${where}: put -- before the tool so its flags reach it (npx --no -- <tool>)`);
            }
            const [name, spec] = splitSpec(call.target);
            const pkg = installer(name);
            if (!pkg) {
                problems.push(`${where}: ${name} is neither a dependency in package.json nor an executable of one`);
                continue;
            }
            const entry = locked(pkg);
            if (!entry || !Object.hasOwn(lockedRoot, pkg)) {
                problems.push(`${where}: ${pkg} is not locked in package-lock.json with an integrity hash`);
                continue;
            }
            if (spec && spec !== entry.version) {
                problems.push(`${where}: asks for ${pkg}@${spec}, but ${entry.version} is locked`);
            }
        }
    }
    assert.ok(checked > 0, 'found no npx or npm exec calls to check');
    assert.deepEqual(problems, []);
});

test('the CSS build pins its Tailwind packages to one exact version', () => {
    for (const name of ['@tailwindcss/cli', 'tailwindcss']) {
        assert.match(direct[name] ?? '', /^\d+\.\d+\.\d+$/, `${name} must be pinned to an exact version`);
        assert.equal(locked(name)?.version, direct[name], `${name} must be locked at the pinned version`);
    }
    assert.equal(direct['@tailwindcss/cli'], direct.tailwindcss, 'the CLI and tailwindcss must match');
});
