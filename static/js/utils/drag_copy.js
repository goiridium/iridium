// The copy of a dragged row //
//
// Where the browser's own drag isn't used, a copy of the row follows the
// pointer. Alpine took that copy for new content: it started the row's
// components again, which showed a select's value twice and threw where a
// scope the row has was not there for its copy. Sortable announces a drag as
// soon as the copy is in the page, before Alpine hears of it.
export function prepareDragCopies(documentRef = globalThis.document) {
    documentRef.addEventListener('start', ({ item: row }) => {
        const copy = row && documentRef.querySelector('.sortable-fallback');
        if (!copy) return;
        copy._x_ignore = true;

        // Sortable measures the row as its place is drawn during the drag,
        // a little smaller than the row.
        const { style } = copy;
        for (const [side, size, full] of [['left', 'width', row.offsetWidth], ['top', 'height', row.offsetHeight]]) {
            style[side] = `${parseFloat(style[side]) - (full - parseFloat(style[size])) / 2}px`;
            style[size] = `${full}px`;
        }

        // A copied select shows the option it was rendered with.
        const selects = copy.querySelectorAll('select');
        row.querySelectorAll('select').forEach((select, index) => {
            selects[index].selectedIndex = select.selectedIndex;
        });
    });
}
