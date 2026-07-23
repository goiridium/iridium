export function isApplePlatform(navigatorRef = globalThis.navigator) {
    const platform = navigatorRef?.userAgentData?.platform || navigatorRef?.platform || '';
    return /mac|iphone|ipad|ipod/i.test(platform);
}

export function shortcutConfig(dataset) {
    return {
        key: dataset.shortcutKey || '',
        primary: dataset.shortcutPrimary === 'true',
        meta: dataset.shortcutMeta === 'true',
        ctrl: dataset.shortcutCtrl === 'true',
        alt: dataset.shortcutAlt === 'true',
        shift: dataset.shortcutShift === 'true',
    };
}

export function shortcutDisplay(config, applePlatform) {
    const parts = [];

    if (config.primary) parts.push(applePlatform ? '⌘' : 'Ctrl+');
    if (config.meta) parts.push(applePlatform ? '⌘' : 'Win+');
    if (config.ctrl) parts.push(applePlatform ? '⌃' : 'Ctrl+');
    if (config.alt) parts.push(applePlatform ? '⌥' : 'Alt+');
    if (config.shift) parts.push(applePlatform ? '⇧' : 'Shift+');
    parts.push(config.key.toUpperCase());

    return parts.join('');
}

export function shortcutMatches(event, config, applePlatform) {
    return (
        (!config.primary || (applePlatform ? event.metaKey : event.ctrlKey)) &&
        (!config.meta || event.metaKey) &&
        (!config.ctrl || event.ctrlKey) &&
        (!config.alt || event.altKey) &&
        (!config.shift || event.shiftKey) &&
        event.key.toLowerCase() === config.key.toLowerCase() &&
        !event.repeat
    );
}

export function registerShortcutDirective(Alpine, navigatorRef = globalThis.navigator) {
    const applePlatform = isApplePlatform(navigatorRef);

    globalThis.window.Iridium ??= {};
    globalThis.window.Iridium.isApplePlatform = () => applePlatform;

    Alpine.directive('shortcut', (el, {}, { cleanup }) => {
        const config = shortcutConfig(el.dataset);
        if (!config.key) return;

        el.querySelectorAll('[data-shortcut-hint]').forEach((hint) => {
            hint.textContent = shortcutDisplay(config, applePlatform);
        });

        // Disabled and hidden controls must remain inert when their shortcut fires.
        const isInactive = () => {
            if (el.disabled || el.getAttribute('aria-disabled') === 'true') return true;
            if (el.offsetParent === null && getComputedStyle(el).position !== 'fixed') return true;
            return false;
        };

        const handler = (event) => {
            if (!shortcutMatches(event, config, applePlatform) || isInactive()) return;
            event.preventDefault();
            el.click();
        };

        window.addEventListener('keydown', handler);
        cleanup(() => window.removeEventListener('keydown', handler));
    });
}
