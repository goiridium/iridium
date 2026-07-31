export default () => ({
    open: false,
    delay: 0,
    timer: null,

    init() {
        const configuredDelay = Number.parseInt(this.$el.dataset.tooltipDelay ?? '0', 10);
        this.delay = Number.isFinite(configuredDelay) && configuredDelay > 0 ? configuredDelay : 0;

        this._enterHandler = () => this.show();
        this._leaveHandler = () => this.hide();
        this._focusInHandler = () => this.show();
        this._focusOutHandler = () => this.hide();

        this.$el.addEventListener('mouseenter', this._enterHandler);
        this.$el.addEventListener('mouseleave', this._leaveHandler);
        this.$el.addEventListener('focusin', this._focusInHandler);
        this.$el.addEventListener('focusout', this._focusOutHandler);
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
        if (this._enterHandler) {
            this.$el.removeEventListener('mouseenter', this._enterHandler);
            this._enterHandler = null;
        }
        if (this._leaveHandler) {
            this.$el.removeEventListener('mouseleave', this._leaveHandler);
            this._leaveHandler = null;
        }
        if (this._focusInHandler) {
            this.$el.removeEventListener('focusin', this._focusInHandler);
            this._focusInHandler = null;
        }
        if (this._focusOutHandler) {
            this.$el.removeEventListener('focusout', this._focusOutHandler);
            this._focusOutHandler = null;
        }
    },
});
