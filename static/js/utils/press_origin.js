// A click's target is the nearest element holding both ends of the press, so
// a text selection dragged out of a dialog and released over its backdrop
// ends in a click outside the dialog. createPressOrigin records where the
// latest press began within root, so an outside-click handler can tell that
// apart from a deliberate click.
export function createPressOrigin(root = window) {
    let origin = null;

    const record = (event) => {
        origin = event.target;
    };

    const start = () => {
        root.addEventListener('pointerdown', record, true);
    };

    const stop = () => {
        root.removeEventListener('pointerdown', record, true);
        origin = null;
    };

    return { start, stop, target: () => origin };
}
