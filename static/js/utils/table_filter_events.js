// A table announces a cleared filter on the window with its own id, so only
// that table's filter controls reset. Filters in other tables on the page, and
// form fields that happen to share the filter's name, keep their value.

export const TABLE_FILTER_CLEAR = 'table-filter:clear';

export function dispatchTableFilterClear(feId, name) {
    window.dispatchEvent(new CustomEvent(TABLE_FILTER_CLEAR, {
        detail: { name, feId },
    }));
}

// Reports whether a clear event is meant for the filter control on element.
export function isTableFilterClearFor(event, element, name) {
    const detail = event?.detail || {};
    if (!name || detail.name !== name || !detail.feId) return false;
    const root = element?.closest?.('[data-table-root]');
    return Boolean(root) && root.id === detail.feId;
}
