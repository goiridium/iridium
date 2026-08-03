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
    if (typeof root.querySelectorAll !== 'function') return null;

    const previousCounts = new Map();
    const isBadgeCountNode = node => node?.nodeType === 1 && (
        node.matches?.('.ir-persisted-notifications-count') ||
        node.querySelector?.('.ir-persisted-notifications-count')
    );
    const mutationAffectsBadgeCount = mutation => {
        if (
            mutation.target?.closest?.('.ir-persisted-notifications-count') ||
            mutation.target?.parentElement?.closest?.('.ir-persisted-notifications-count')
        ) return true;
        return [...(mutation.addedNodes || []), ...(mutation.removedNodes || [])].some(isBadgeCountNode);
    };
    const scan = () => {
        const counts = root.querySelectorAll('.ir-persisted-notifications-count');
        const currentCounts = new Set(counts);

        counts.forEach(count => {
            const current = parseBadgeCount(count);
            const previous = previousCounts.get(count);
            const badge = count.querySelector('.ir-persisted-notifications-badge');
            if (previous !== undefined && current > previous && badge) pulseBadge(badge);
            previousCounts.set(count, current);
        });

        for (const count of previousCounts.keys()) {
            if (!currentCounts.has(count)) previousCounts.delete(count);
        }
    };

    scan();
    const observer = new MutationObserver(mutations => {
        if (mutations.some(mutationAffectsBadgeCount)) scan();
    });
    observer.observe(root, { childList: true, subtree: true, characterData: true });
    return observer;
}
