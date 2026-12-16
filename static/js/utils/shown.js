// isShown reports whether element is displayed: not in a closed tab, a
// collapsed card or anything else with display: none.
export function isShown(element) {
    if (typeof element.checkVisibility === 'function') return element.checkVisibility();
    return (element.getClientRects?.().length ?? 0) > 0;
}

// afterShown runs callback once Alpine displays what a change has just opened.
// It does that in the next frame, so this waits for the frame after. (Its
// $nextTick can come sooner: any earlier tick that fires releases them all.)
export function afterShown(callback) {
    window.requestAnimationFrame(() => window.requestAnimationFrame(callback));
}
