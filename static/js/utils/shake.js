import { motionIsDisabled } from './motion.js';

const SHAKE_DURATION = 400;

export function shakeElement(element) {
    if (!element || motionIsDisabled()) return;

    element.classList.remove('ir-shake');
    void element.offsetWidth;
    element.classList.add('ir-shake');
    setTimeout(() => {
        element.classList.remove('ir-shake');
    }, SHAKE_DURATION);
}
