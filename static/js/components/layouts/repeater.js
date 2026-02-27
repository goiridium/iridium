export const repeater = (config) => ({
    baseName: config.name,
    order: [],
    repeaterCount: 0,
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