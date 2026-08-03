const VALID_MODES = new Set(['full', 'reduced', 'none']);

function configuredMotionMode() {
    if (typeof document === 'undefined') return 'full';

    const mode = document.documentElement?.dataset?.iridiumAnimationMode;
    return VALID_MODES.has(mode) ? mode : 'full';
}

function systemPrefersReducedMotion() {
    const matchMedia = globalThis.window?.matchMedia || globalThis.matchMedia;
    return Boolean(matchMedia?.('(prefers-reduced-motion: reduce)')?.matches);
}

export function motionMode() {
    const configured = configuredMotionMode();
    if (configured === 'none') return 'none';
    if (configured === 'reduced' || systemPrefersReducedMotion()) return 'reduced';
    return 'full';
}

// CSS handles native transitions, while this helper also covers WAAPI calls.
// A system reduce preference disables scripted motion rather than relying on
// the browser to cancel an already-created animation.
export function motionIsDisabled() {
    return motionMode() === 'none' || systemPrefersReducedMotion();
}

export function motionDuration(duration) {
    if (motionIsDisabled()) return 0;
    if (motionMode() === 'reduced') return Math.max(1, Math.round(duration * 0.5));
    return duration;
}
