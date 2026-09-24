import { motionIsDisabled } from './motion.js';

export function createLoadingBarController(bar) {
    let active = 0;

    function render() {
        if (motionIsDisabled()) {
            bar.classList.remove('ir-loading-bar-active');
            return;
        }
        bar.classList.toggle('ir-loading-bar-active', active > 0);
    }

    return {
        requestStart() {
            active++;
            render();
        },
        requestEnd() {
            active = Math.max(0, active - 1);
            render();
        },
        get activeCount() {
            return active;
        },
    };
}

export function registerLoadingBar() {
    if (document.querySelector('.ir-loading-bar')) return;

    const bar = document.createElement('div');
    bar.className = 'ir-loading-bar';
    bar.setAttribute('aria-hidden', 'true');
    document.body.appendChild(bar);

    const controller = createLoadingBarController(bar);
    document.body.addEventListener('htmx:before:request', () => controller.requestStart());
    document.body.addEventListener('htmx:finally:request', () => controller.requestEnd());
}
