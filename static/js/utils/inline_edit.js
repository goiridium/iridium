// An inline edit shows its new value while the server saves it. A save that
// fails stored nothing, so the control goes back to the value the server last
// rendered; left as it was, the cell would say the edit had been saved.
export function restoreInlineEdit(event) {
    const control = event?.target?.closest?.('[data-inline-edit]');
    if (!control) return;
    if (control.options) {
        for (const option of control.options) option.selected = option.defaultSelected;
        return;
    }
    const select = control.closest('[x-data="global_select"]');
    select?._x_dataStack?.[0]?.applyServerConfig?.(select.dataset.selectConfig, { suppressLiveSearch: true });
}
