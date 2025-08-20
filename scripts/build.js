const fs = require("fs");
const zlib = require("zlib");
const esbuild = require("esbuild");

const outdir = "./static/assets/js";

esbuild.build({
    entryPoints: ["./scripts/app-entry.js"],
    bundle: true,
    minify: true,
    sourcemap: false,
    outdir,
    splitting: true,
    format: "esm", // required for splitting
    chunkNames: "chunks/[name]-[hash]", // optional, organizes lazy-loaded chunks
}).then(() => {
    console.log(`✔ JS bundle created in ${outdir}`);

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
