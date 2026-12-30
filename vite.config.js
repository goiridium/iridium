import { readFileSync } from 'node:fs';
import { defineConfig } from 'vite';

const alpine = JSON.parse(readFileSync(new URL('./node_modules/alpinejs/package.json', import.meta.url), 'utf8'));

export default defineConfig({
    root: './static',
    // The CSP entry builds Alpine from source, which its own build gives this.
    define: { ALPINE_VERSION: JSON.stringify(alpine.version) },
    build: {
        outDir: './assets',
        emptyOutDir: true,
        rollupOptions: {
            input: {
                iridium:     './static/js/iridium.js',
                'iridium.csp': './static/js/iridium.csp.js',
                charts:      './static/js/charts.js',
                date_picker: './static/js/date_picker.js',
            },
            output: {
                // Ensure a clean output structure
                entryFileNames: 'js/[name].js',
                chunkFileNames: 'js/chunks/[name]-[hash].js',
                assetFileNames: '[ext]/[name].[ext]',
            },
            onwarn(warning, warn) {
                if (warning.code === 'EVAL' && warning.id.includes('htmx')) return;
                warn(warning);
            }
        },
        minify: 'terser',
        terserOptions: {
            compress: {
                drop_console: false,
            },
            mangle: true,
            // Allow eval for htmx - TODO possibly remove for CSP?
            // parse: {
            //     bare_returns: true
            // },
            ecma: 2020,
        },
        sourcemap: false,
        // Vite's preload helper requests a lazy chunk's imports from the site
        // root (/js/...), but the bundle is served from /static/assets. Each
        // chunk imports what it needs itself.
        modulePreload: false,
    },
});