const fs = require("fs");
const zlib = require("zlib");
const esbuild = require("esbuild");

const outdir = "./static/assets/js";

const entryPoints = {
    "iridium": "./scripts/iridium.js",
    "charts": "./scripts/charts.js",
    "flatpickr": "./scripts/flatpickr.js",
};

esbuild.build({
    entryPoints,
    bundle: true,
    minify: true,
    sourcemap: false,
    outdir,
    splitting: false,
    format: "iife", // Changed from "esm" to "iife"
    globalName: "IridiumBundle", // Optional: namespace for the bundle
    chunkNames: "chunks/[name]-[hash]",
    external: ["fs", "zlib"],
    platform: "browser", // Explicitly set platform
    target: ["es2020"], // Set a reasonable target
}).then(() => {
    console.log(`✔ JS bundles created in ${outdir}`);

    // Compress every emitted .js file
    for (const file of fs.readdirSync(outdir)) {
        if (file.endsWith(".js")) {
            const filepath = `${outdir}/${file}`;
            const content = fs.readFileSync(filepath);

            // gzip
            const gzipped = zlib.gzipSync(content, { level: 9 });
            fs.writeFileSync(filepath + ".gz", gzipped);

            // brotli
            const brotli = zlib.brotliCompressSync(content, {
                params: { [zlib.constants.BROTLI_PARAM_QUALITY]: 11 },
            });
            fs.writeFileSync(filepath + ".br", brotli);

            console.log(`✔ Compressed ${file} → ${file}.gz / ${file}.br`);
        }
    }
}).catch(() => process.exit(1));