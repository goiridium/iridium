// x-tab-keys gives a strip of tabs (role="tablist") the keys its role
// promises: the strip is one stop for Tab, on its selected tab; the arrows
// move between the tabs, and Home and End go to the first and the last. The
// tab moved to is chosen at once. With .manual, for tabs that send a request
// or load a page, it waits for Enter or Space.

const tabsOf = strip => Array.from(strip.querySelectorAll('[role="tab"]'));
const isEnabled = tab => !tab.matches(':disabled');

// The tab that a key pressed on one of a strip's tabs moves to, or null for a
// key the strip leaves alone.
export function tabForKey(strip, event, style = getComputedStyle(strip)) {
    const tabs = tabsOf(strip).filter(isEnabled);
    const from = tabs.indexOf(event.target.closest('[role="tab"]'));
    if (from < 0) return null;
    if (event.key === 'Home') return tabs[0];
    if (event.key === 'End') return tabs[tabs.length - 1];

    const across = event.key === 'ArrowLeft' || event.key === 'ArrowRight';
    const along = event.key === 'ArrowUp' || event.key === 'ArrowDown';
    if (!across && !along) return null;
    if (along && strip.getAttribute('aria-orientation') !== 'vertical') return null;
    // A vertical strip is laid out as a row where there's no room beside it.
    if (across && style.flexDirection.startsWith('column')) return null;
    let step = event.key === 'ArrowRight' || event.key === 'ArrowDown' ? 1 : -1;
    if (across && style.direction === 'rtl') step = -step;
    return tabs[(from + step + tabs.length) % tabs.length];
}

export function registerTabKeysDirective(Alpine) {
    Alpine.directive('tab-keys', (strip, { modifiers = [] }, { cleanup }) => {
        const manual = modifiers.includes('manual');
        let focused = null;

        // Tab stops at the tab with focus, else the selected one, else the
        // first: a tab filter may have none selected.
        const syncStop = () => {
            const enabled = tabsOf(strip).filter(isEnabled);
            const stop = enabled.find(tab => tab === focused)
                ?? enabled.find(tab => tab.getAttribute('aria-selected') === 'true')
                ?? enabled[0];
            tabsOf(strip).forEach(tab => {
                const index = tab === stop ? '0' : '-1';
                if (tab.getAttribute('tabindex') !== index) tab.setAttribute('tabindex', index);
            });
        };
        const onFocusIn = event => {
            focused = event.target.closest('[role="tab"]');
            syncStop();
        };
        const onFocusOut = event => {
            if (strip.contains(event.relatedTarget)) return;
            focused = null;
            syncStop();
        };
        const onKeydown = event => {
            if (event.defaultPrevented || event.ctrlKey || event.altKey || event.metaKey || event.shiftKey) return;
            const tab = event.target.closest('[role="tab"]');
            // Space presses a button; a tab that is a link has only Enter.
            const presses = event.key === ' ' && tab?.matches('a');
            const next = presses ? tab : tabForKey(strip, event);
            if (!next) return;
            // The key is the strip's: a table pages with the same ones.
            event.preventDefault();
            event.stopPropagation();
            next.focus();
            // A browser leaves a tab that already shows in part where it is.
            next.scrollIntoView({ block: 'nearest', inline: 'nearest' });
            if (presses || (!manual && next !== tab)) next.click();
        };

        strip.addEventListener('focusin', onFocusIn);
        strip.addEventListener('focusout', onFocusOut);
        strip.addEventListener('keydown', onKeydown);
        // A tab may be chosen by a click, a shortcut or the page itself, and a
        // morph takes off attributes the server didn't send.
        const observer = new MutationObserver(syncStop);
        observer.observe(strip, {
            subtree: true,
            childList: true,
            attributes: true,
            attributeFilter: ['aria-selected', 'disabled', 'tabindex'],
        });
        syncStop();
        cleanup(() => {
            observer.disconnect();
            strip.removeEventListener('focusin', onFocusIn);
            strip.removeEventListener('focusout', onFocusOut);
            strip.removeEventListener('keydown', onKeydown);
        });
    });
}
