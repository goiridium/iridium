// Repeater Alpine component.
//
import { queueFormStateCommand } from '../form_state.js';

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
        this.queueCommand({
            type: 'reorder',
            path: this.host.dataset.repeaterName || '',
            order,
        });
        this.dispatchUpdate();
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
