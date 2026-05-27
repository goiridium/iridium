import Alpine from "@alpinejs/csp";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";

htmx.config.allowEval = false
htmx.config.allowScriptTags = false
htmx.config.selfRequestsOnly = true

// Note: the `safe-html` directive (DOMPurify-sanitized x-html replacement) is
// registered in the shared init() in iridium.core.js so both this CSP entry and
// the standard iridium.js entry get it.

document.addEventListener('htmx:evalDisallowedError', (e) => {
    console.warn('[Iridium] CSP: eval blocked by htmx:', e.detail);
});

init(Alpine, htmx);
Alpine.start();
