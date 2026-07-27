import Alpine from "@alpinejs/csp";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";

// Note: the `safe-html` directive (DOMPurify-sanitized x-html replacement) is
// registered in the shared init() in iridium.core.js so both this CSP entry and
// the standard iridium.js entry get it.
// HTMX 4 uses same-origin fetch mode by default. Iridium does not use htmx
// evaluated attributes, so this build remains compatible with strict CSP
// without the removed allowEval and allowScriptTags switches.

init(Alpine, htmx);
Alpine.start();
