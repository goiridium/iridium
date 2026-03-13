import Alpine from "@alpinejs/csp";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";

htmx.config.allowEval = false
htmx.config.allowScriptTags = false
htmx.config.selfRequestsOnly = true

init(Alpine, htmx);
Alpine.start();
