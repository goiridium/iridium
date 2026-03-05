import Alpine from "@alpinejs/csp";
import { init } from "./iridium.core.js";
init(Alpine);

window.htmx.config.allowEval = false
window.htmx.config.allowScriptTags = false
window.htmx.config.selfRequestsOnly = true