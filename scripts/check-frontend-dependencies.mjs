import fs from 'node:fs';

const manifest = JSON.parse(fs.readFileSync(new URL('../package.json', import.meta.url)));
const requiredVersion = manifest.dependencies?.['htmx.org'];
const installedManifest = new URL('../node_modules/htmx.org/package.json', import.meta.url);
const requiredExtensions = [
    'hx-alpine-compat',
    'hx-csp',
    'hx-download',
    'hx-history-cache',
    'hx-preload',
];

let installedVersion;
if (fs.existsSync(installedManifest)) {
    installedVersion = JSON.parse(fs.readFileSync(installedManifest)).version;
}

const missingExtensions = requiredExtensions.filter(extension => !fs.existsSync(
    new URL(`../node_modules/htmx.org/dist/ext/${extension}.js`, import.meta.url),
));

if (installedVersion !== requiredVersion || missingExtensions.length > 0) {
    console.error(
        `Frontend dependencies are stale: expected htmx.org ${requiredVersion}, `
        + `found ${installedVersion || 'nothing installed'}.`
    );
    if (missingExtensions.length > 0) {
        console.error(`Missing htmx extensions: ${missingExtensions.join(', ')}.`);
    }
    console.error('Run npm ci in iridium-core before rebuilding assets.');
    process.exit(1);
}
