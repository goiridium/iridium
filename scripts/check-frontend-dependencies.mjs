import fs from 'node:fs';

const manifest = JSON.parse(fs.readFileSync(new URL('../package.json', import.meta.url)));
const requiredVersion = manifest.dependencies?.['htmx.org'];
const installedManifest = new URL('../node_modules/htmx.org/package.json', import.meta.url);
const preloadExtension = new URL('../node_modules/htmx.org/dist/ext/hx-preload.js', import.meta.url);

let installedVersion;
if (fs.existsSync(installedManifest)) {
    installedVersion = JSON.parse(fs.readFileSync(installedManifest)).version;
}

if (installedVersion !== requiredVersion || !fs.existsSync(preloadExtension)) {
    console.error(
        `Frontend dependencies are stale: expected htmx.org ${requiredVersion}, `
        + `found ${installedVersion || 'nothing installed'}.`,
    );
    console.error('Run npm ci in iridium-core before rebuilding assets.');
    process.exit(1);
}
