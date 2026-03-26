export const repeater = () => ({
    baseName: '',
    order: [],
    repeaterCount: 0,

    init() {
        const raw = this.$el.dataset.repeaterName;
        if (raw) {
            try { this.baseName = JSON.parse(raw); } catch { this.baseName = raw; }
        }
    },

    // Called from the add-item button to increment count and trigger HTMX
    addItem() {
        this.repeaterCount++;
        this.$nextTick(() => {
            this.$el.dispatchEvent(new CustomEvent('add_repeater', { bubbles: true }));
        });
    },

    // Called from the delete button on a repeater card
    removeItem(event) {
        const card = event.target.closest('.repeater-item');
        if (card) card.remove();
        this.syncOrder();
    },

    syncOrder() {
        this.$nextTick(() => {
            this.order = Array.from(this.$el.querySelectorAll('.repeater-item'))
                .map(el => el.getAttribute('data-id'))
                .filter(id => id !== null);
            this.repeaterCount = this.order.length;
            this.refreshLabels();
        });
    },
    refreshLabels() {
        this.$el.querySelectorAll('[data-repeater-index]').forEach((el, i) => {
            el.innerText = i + 1;
        });
    }
})