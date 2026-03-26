import Alpine from "@alpinejs/csp";
import htmx from 'htmx.org';
import DOMPurify from 'dompurify';
import { init } from "./iridium.core.js";

htmx.config.allowEval = false
htmx.config.allowScriptTags = false
htmx.config.selfRequestsOnly = true

// safe-html uses DomPurified to get around x-html restrictions.
// Without this, rendering notifications is a pain since it would prevent users from choosing, for example, arbitrary icons for their notifications...
// TODO - reconsider approach here to avoid having to purify the HTML at all. It's really icons and actions in notifications that are causing the CSP compliance headache here...
//  We (unless the user overrides their notifications) own the entire HTML -> client pipeline here with templ escaping all content so this should be perfectly safe, however sidestepping x-HTML like this, doesn't
//  engender a lot of trust of our CSP mode, even if we're being careful.
Alpine.directive('safe-html', (el, { expression }, { evaluateLater, effect }) => {
    const getHtml = evaluateLater(expression);
    effect(() => {
        getHtml(html => {
            el.innerHTML = DOMPurify.sanitize(html);
        });
    });
});

document.addEventListener('htmx:evalDisallowedError', (e) => {
    console.warn('[Iridium] CSP: eval blocked by htmx:', e.detail);
});

init(Alpine, htmx);
Alpine.start();
