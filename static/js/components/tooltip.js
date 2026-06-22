export default () => ({
    open: false,
    delay: 0,
    timer: null,

    init() {
        const configuredDelay = Number.parseInt(this.$el.dataset.tooltipDelay ?? '0', 10);
        this.delay = Number.isFinite(configuredDelay) && configuredDelay > 0 ? configuredDelay : 0;

        this.$el.addEventListener('mouseenter', () => this.show());
        this.$el.addEventListener('mouseleave', () => this.hide());
        this.$el.addEventListener('focusin', () => this.show());
        this.$el.addEventListener('focusout', () => this.hide());
    },

    show() {
        this.clearTimer();
        if (this.$el.dataset.tooltipMiniOnly === 'true') {
            const sidebar = this.$el.closest('[data-sidebar]');
            if (!sidebar || sidebar.dataset.sidebarState !== 'mini') return;
        }
        if (this.delay === 0) {
            this.open = true;
            return;
        }

        this.timer = window.setTimeout(() => {
            this.open = true;
            this.timer = null;
        }, this.delay);
    },

    hide() {
        this.clearTimer();
        this.open = false;
    },

    clearTimer() {
        if (this.timer === null) return;
        window.clearTimeout(this.timer);
        this.timer = null;
    },

    destroy() {
        this.clearTimer();
    },
});
