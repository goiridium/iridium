// First: storage that throws must not stop Alpine from loading.
import './utils/storage_guard.js';
// From source: the built package doesn't export the evaluator that
// alpine_csp.js restricts.
import Alpine from '@alpinejs/csp/src/index.js';
import { refuseNonceBindings, restrictExpressions } from './utils/alpine_csp.js';
import htmx from 'htmx.org';
// Before hx-csp, which takes the functions of htmx it uses as it loads.
import { nonceGuard } from './utils/csp_setup.js';
import 'htmx.org/dist/ext/hx-csp';
import { init } from "./iridium.core.js";
import { startAlpine } from './utils/alpine_start.js';

// Note: the `safe-html` directive (DOMPurify-sanitized x-html replacement) is
// registered in the shared init() in iridium.core.js so both this CSP entry and
// the standard iridium.js entry get it.
// HTMX expression features remain available without unsafe-eval through the
// nonce-backed evaluator supplied by hx-csp.
htmx.config.safeEval = true;

restrictExpressions();
refuseNonceBindings(Alpine);
// Before Alpine evaluates anything in the page.
nonceGuard.adopt(document);

init(Alpine, htmx);
startAlpine(Alpine, htmx);
