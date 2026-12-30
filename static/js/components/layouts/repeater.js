// Repeater Alpine component.
//
import { formatCount, t } from '../../utils/i18n.js';
import { arrangeRows } from '../../utils/repeater_rows.js';
import { pendingRowOrder, queueFormStateCommand } from '../form_state.js';

// Structural changes are submitted as commands. The server remains
// authoritative for item identities, capabilities and the resulting model
// indexes; this component only records the user's requested operation.
export const repeater = () => ({
    // The repeater's root element, captured during init. Event expressions
    // (@click, x-sort) must not rely on `this.$el`: Alpine evaluates them
    // with a scope whose magic properties do not resolve to this component's
    // root, which silently dropped commands before the update event fired.
    host: null,
    trigger: null,

    init() {
        this.host = this.$el;
        this.trigger = this.host.querySelector('[data-iridium-structural-trigger="repeater"]');
        this.syncFromDom();
        this.host.addEventListener('htmx:after:swap', () => this.syncFromDom());
    },

    syncFromDom() {
        this.refreshDisplayIndexes();
    },

    addItem() {
        this.queueCommand({
            type: 'add',
            path: this.host.dataset.repeaterName || '',
        });
        this.dispatchUpdate();
    },

    removeItem(itemID) {
        if (!itemID) return;
        this.queueCommand({
            type: 'remove',
            path: this.host.dataset.repeaterName || '',
            item_id: String(itemID),
        });
        this.dispatchUpdate();
    },

    duplicateItem(itemID) {
        if (!itemID) return;
        this.queueCommand({
            type: 'duplicate',
            path: this.host.dataset.repeaterName || '',
            item_id: String(itemID),
        });
        this.dispatchUpdate();
    },

    syncOrder() {
        const order = Array.from(this.host.querySelectorAll('[data-repeater-card]'))
            .map(card => card.dataset.repeaterItemId || '')
            .filter(Boolean);
        if (order.length === 0) return;
        this.refreshDisplayIndexes();
        this.queueCommand({
            type: 'reorder',
            path: this.host.dataset.repeaterName || '',
            order,
        });
        this.dispatchUpdate();
    },

    // moveItem moves a row one place with the up or down arrow on its drag
    // handle, which keeps the focus, and says where the row is now.
    moveItem(event) {
        const step = { ArrowUp: -1, ArrowDown: 1 }[event?.key];
        if (!step || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        event.preventDefault();
        const handle = event.currentTarget;
        const rows = this.rowsAsOrdered();
        const from = rows.indexOf(handle.closest('[data-repeater-card]'));
        const to = from + step;
        if (from < 0 || to < 0 || to >= rows.length) return;
        rows.splice(to, 0, ...rows.splice(from, 1));
        arrangeRows(rows);
        this.syncOrder();
        handle.scrollIntoView({ block: 'nearest' });
        const status = this.host.querySelector('[data-repeater-status]');
        if (status) status.textContent = t('ui.repeater.moved', formatCount(to + 1), formatCount(rows.length));
    },

    // rowsAsOrdered returns the rows in the order the user last gave them. On a
    // slow server the page can show an earlier one, from the answer to an
    // earlier change. The rows that order names take the places they hold, as on
    // the server, and any other stays where it is.
    rowsAsOrdered() {
        const rows = Array.from(this.host.querySelectorAll('[data-repeater-card]'));
        const order = pendingRowOrder(this.host.closest('form'), this.host.dataset.repeaterName) || [];
        const ordered = order.map(id => rows.find(row => row.dataset.repeaterItemId === id)).filter(Boolean);
        const named = new Set(ordered);
        return rows.map(row => named.has(row) ? ordered.shift() : row);
    },

    refreshDisplayIndexes() {
        this.host.querySelectorAll('[data-repeater-display-index]').forEach((el, i) => {
            el.innerText = String(i + 1);
        });
    },

    queueCommand(command) {
        const form = this.host.closest('form');
        if (!form || !command.path) return;
        queueFormStateCommand(form, command);
    },

    dispatchUpdate() {
        this.$nextTick(() => {
            const trigger = this.host.querySelector('[data-iridium-structural-trigger="repeater"]') || this.trigger;
            if (!trigger?.isConnected) return;
            this.trigger = trigger;
            trigger.dispatchEvent(new CustomEvent('iridium-repeater-update', { bubbles: true }));
        });
    },
});
