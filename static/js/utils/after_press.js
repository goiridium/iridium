// A field's message takes a line of its own, and moves what is below it. If
// that is what the pointer is pressing, the press ends on something else and
// its click is lost. What a press would move this way waits for its end.
let pressed = false;
let ending = null;
const waiting = [];

function endIn(milliseconds) {
    clearTimeout(ending);
    ending = setTimeout(() => {
        pressed = false;
        waiting.splice(0).forEach(act => act());
    }, milliseconds);
}

// afterPress runs act once the press is over, its click included, or at once
// when nothing is pressed.
export function afterPress(act) {
    if (pressed) waiting.push(act);
    else act();
}

export function registerPresses(root = window) {
    root.addEventListener('pointerdown', () => {
        pressed = true;
        // Nothing waits longer than this for a press that is held.
        endIn(1000);
    }, true);
    // On a touchscreen the click comes a moment after, and it never does when
    // the press ended somewhere else.
    root.addEventListener('pointerup', () => endIn(350), true);
    // Past the click's own listeners.
    root.addEventListener('click', () => endIn(0), true);
}
