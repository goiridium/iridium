const PANEL_PATH_META = 'meta[name="iridium-panel-path"]';
const PANEL_RELATIVE_ACTION = '[data-ir-panel-relative-action]';

export function normalisePanelPath(path) {
    if (!path || path === '/') return '';
    return `/${path.replace(/^\/+|\/+$/g, '')}`;
}

// The path of the panel the page is in, '' for one at the site's root.
export function currentPanelPath(documentRoot = document) {
    return normalisePanelPath(documentRoot.querySelector(PANEL_PATH_META)?.getAttribute('content'));
}

export function bindPanelRelativeActions(root, documentRoot = document) {
    const panelPath = currentPanelPath(documentRoot);

    root.querySelectorAll(PANEL_RELATIVE_ACTION).forEach(element => {
        const actionPath = element.getAttribute('hx-post');
        if (!actionPath?.startsWith('/')) return;

        element.setAttribute('hx-post', panelPath + actionPath);
        element.removeAttribute('data-ir-panel-relative-action');
    });
}
