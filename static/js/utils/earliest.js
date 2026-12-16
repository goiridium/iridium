// Errors in several tabs or wizard steps surface together, but only one tab or
// step can be open: the earliest. The function returned here is given the
// index of each as its error surfaces, and says whether to open it. The
// browser fires its `invalid` events with nothing else on the stack, so
// microtasks run between them; a burst lasts until the next task.
export function earliestOfBurst() {
    let opened = null;
    return index => {
        if (opened !== null && opened <= index) return false;
        if (opened === null) setTimeout(() => { opened = null; });
        opened = index;
        return true;
    };
}
