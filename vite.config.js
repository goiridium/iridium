import { defineConfig } from 'vite';
import viteCompression from 'vite-plugin-compression';

export default defineConfig({
    root: './static',
    build: {
        outDir: './assets',
        emptyOutDir: false,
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
    },
    plugins: [
        viteCompression({ algorithm: 'gzip', ext: '.gz' }),
        viteCompression({ algorithm: 'brotliCompress', ext: '.br' }),
    ],
});