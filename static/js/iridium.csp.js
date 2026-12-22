// First: storage that throws must not stop Alpine from loading.
import './utils/storage_guard.js';
import Alpine from "@alpinejs/csp";
import htmx from 'htmx.org';
import 'htmx.org/dist/ext/hx-csp';
import { init } from "./iridium.core.js";
import { startAlpine } from './utils/alpine_start.js';

// Note: the `safe-html` directive (DOMPurify-sanitized x-html replacement) is
// registered in the shared init() in iridium.core.js so both this CSP entry and
// the standard iridium.js entry get it.
// HTMX expression features remain available without unsafe-eval through the
// nonce-backed evaluator supplied by hx-csp.
htmx.config.safeEval = true;

init(Alpine, htmx);
startAlpine(Alpine, htmx);
