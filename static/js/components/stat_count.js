import { motionIsDisabled } from '../utils/motion.js';

const COUNT_UP_DURATION = 800;

export const statCount = () => ({
    displayValue: '0',
    _animationFrame: null,

    init() {
        const target = Number(this.$el.dataset.countTo ?? '');
        if (!Number.isFinite(target)) {
            this.displayValue = this.$el.textContent ?? '';
            return;
        }
        this.animateCount(target);
    },

    animateCount(target) {
        if (motionIsDisabled()) {
            this.displayValue = String(target);
            return;
        }

        const start = performance.now();
        const tick = now => {
            const progress = Math.max(0, Math.min(1, (now - start) / COUNT_UP_DURATION));
            const eased = 1 - Math.pow(1 - progress, 3);
            this.displayValue = String(Math.round(target * eased));
            if (progress < 1) this._animationFrame = requestAnimationFrame(tick);
        };
        this._animationFrame = requestAnimationFrame(tick);
    },

    destroy() {
        if (this._animationFrame) cancelAnimationFrame(this._animationFrame);
    },
});
