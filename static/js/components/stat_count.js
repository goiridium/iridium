import { motionIsDisabled } from '../utils/motion.js';

const COUNT_UP_DURATION = 800;

export const statCount = (Observer = globalThis.MutationObserver) => ({
    displayValue: '0',
    _animationFrame: null,
    _observer: null,

    init() {
        this.countToTarget();
        // A morph (ctx.Reload) changes data-count-to on the same element,
        // which Alpine doesn't initialise again.
        if (typeof Observer === 'function') {
            this._observer = new Observer(() => this.countToTarget());
            this._observer.observe(this.$el, { attributes: true, attributeFilter: ['data-count-to'] });
        }
    },

    countToTarget() {
        if (this._animationFrame) cancelAnimationFrame(this._animationFrame);
        this._animationFrame = null;
        const rawTarget = String(this.$el.dataset.countTo ?? '').trim();
        const target = Number(rawTarget);
        if (!Number.isFinite(target) || !/^[+-]?(?:\d+\.?\d*|\.\d+)$/.test(rawTarget)) {
            this.displayValue = this.$el.dataset.countTo ?? this.$el.textContent ?? '';
            return;
        }
        this.animateCount(target, rawTarget);
    },

    animateCount(target, targetText = String(target)) {
        if (motionIsDisabled()) {
            this.displayValue = targetText;
            return;
        }

        const start = performance.now();
        const decimalPlaces = (targetText.split('.')[1] || '').length;
        const tick = now => {
            const progress = Math.max(0, Math.min(1, (now - start) / COUNT_UP_DURATION));
            const eased = 1 - Math.pow(1 - progress, 3);
            this.displayValue = progress === 1
                ? targetText
                : (target * eased).toFixed(decimalPlaces);
            if (progress < 1) this._animationFrame = requestAnimationFrame(tick);
        };
        this._animationFrame = requestAnimationFrame(tick);
    },

    destroy() {
        if (this._animationFrame) cancelAnimationFrame(this._animationFrame);
        this._observer?.disconnect();
    },
});
