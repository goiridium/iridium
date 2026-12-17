// Runs between htmx and hx-csp, which takes htmx's functions as it loads.
import htmx from 'htmx.org';
import { createNonceGuard } from './nonce_guard.js';

export const nonceGuard = createNonceGuard();
htmx.registerExtension('iridium-nonce-guard', nonceGuard.extension);
