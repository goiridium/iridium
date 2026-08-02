import { motionIsDisabled } from './motion.js';

const PULSE_DURATION = 900;

export function parseBadgeCount(element) {
    const badge = element?.querySelector?.('.ir-persisted-notifications-badge');
    if (!badge) return 0;
    const text = (badge.textContent || '').trim();
    if (text.endsWith('+')) return 100;
    const parsed = Number.parseInt(text, 10);
    return Number.isFinite(parsed) ? parsed : 0;
}

export function pulseBadge(badge) {
    if (!badge || motionIsDisabled()) return;

    badge.classList.remove('ir-badge-pulse');
    void badge.offsetWidth;
    badge.classList.add('ir-badge-pulse');
    setTimeout(() => {
        badge.classList.remove('ir-badge-pulse');
    }, PULSE_DURATION);
}

export function registerBadgePulse(root = document) {
    const count = root.querySelector('.ir-persisted-notifications-count');
    if (!count) return null;

    let previousCount = parseBadgeCount(count);
    const observer = new MutationObserver(() => {
        const current = parseBadgeCount(count);
        const badge = count.querySelector('.ir-persisted-notifications-badge');
        if (current > previousCount && badge) pulseBadge(badge);
        previousCount = current;
    });
    observer.observe(count, { childList: true, subtree: true, characterData: true });
    return observer;
}
