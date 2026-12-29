// Repeater rows across a morph //
//
// A row's ids and names hold its position (Items_1_Name, Items[1].Name), and
// htmx's morph matches elements by id. So when a row was added above others,
// removed or moved, every row after it was given the elements of the row
// that used to be in its place: that row's collapsed state, the focus in it,
// and the upload still running in it.
//
// Each row also has an item id, which stays the same for as long as the form
// does. Before a morph, the rows on the page are put in the response's order
// and take the ids and names they have there, so the morph finds every row
// where it expects it.

// Rows of a response that are matched by item id. One with no counterpart is
// new: it must not take over the elements of a row that is gone.
const matchedByItem = new WeakSet();

const itemID = row => row?.dataset?.repeaterItemId;

const rowsOf = repeater => Array.from(repeater.querySelectorAll('[data-repeater-card]'))
    .filter(row => row.closest('[data-field-repeater]') === repeater);

const repeatersOf = form => new Map(Array.from(form.querySelectorAll('[data-field-repeater]'))
    .map(repeater => [repeater.dataset.repeaterName, repeater]));

// Everything in a row that has an id or a name, with what Alpine teleported
// out of it, such as a select's open list.
function namedElements(row) {
    const within = root => [root, ...root.querySelectorAll('[id], [name], template')];
    const elements = within(row);
    for (const element of elements) {
        if (element._x_teleport) elements.push(...within(element._x_teleport));
    }
    return elements;
}

// rowID is an id in the row at one position, as it is at another. Before the
// row's part comes the prefix of a modal's form or a form widget (edit-), and
// in a layout's id those of the layouts around the repeater.
export function rowID(id, repeaterName, from, to) {
    const name = repeaterName.replace(/[^a-zA-Z0-9_-]+/g, '_');
    return id.replace(new RegExp(`(^|[_-])${name}_${from}_`), (_, before) => `${before}${name}_${to}_`);
}

// rowName is a control's name in the row at one position, as it is at another.
export function rowName(name, repeaterName, from, to) {
    const row = `${repeaterName}[${from}]`;
    return name.startsWith(row) ? `${repeaterName}[${to}]${name.slice(row.length)}` : name;
}

function move(element, parent, before) {
    if (element.nextSibling === before && element.parentNode === parent) return;
    // moveBefore keeps the focus and a running animation.
    if (parent.moveBefore) {
        try {
            parent.moveBefore(element, before);
            return;
        } catch (_) {
            // It can't move every element: insert it instead.
        }
    }
    parent.insertBefore(element, before);
}

// arrangeRows puts rows in the order given. The row being typed in stays where
// it is and the others move around it: an element that is taken out of the page
// loses the focus.
export function arrangeRows(rows) {
    const parent = rows[0]?.parentNode;
    const follows = (a, b) => Boolean(a.compareDocumentPosition(b) & 4 /* FOLLOWING */);
    if (rows.every((row, index) => index === 0 || follows(rows[index - 1], row))) return;
    const focused = Math.max(0, rows.findIndex(row => row.contains(document.activeElement)));
    for (const row of rows.slice(0, focused)) move(row, parent, rows[focused]);
    for (let index = focused + 1; index < rows.length; index++) move(rows[index], parent, rows[index - 1].nextSibling);
}

function followRows(repeater, response, sameDraft) {
    const name = repeater.dataset.repeaterName || '';
    const shown = rowsOf(repeater);
    const sent = rowsOf(response);
    const byItem = new Map(shown.map(row => [itemID(row), row]));
    // A new draft can give every row a new item id. Their places are then all
    // there is to go by, and the morph goes by those.
    if (!sameDraft && !sent.some(row => byItem.has(itemID(row)))) return;
    if (sent.length === shown.length && sent.every((row, index) => itemID(row) === itemID(shown[index]) &&
        row.dataset.repeaterIndex === shown[index].dataset.repeaterIndex)) return;

    sent.forEach(row => matchedByItem.add(row));
    const kept = [];
    const names = [];
    for (const { dataset } of sent) {
        const row = byItem.get(dataset.repeaterItemId);
        if (!row) continue;
        kept.push(row);
        const from = row.dataset.repeaterIndex;
        const to = dataset.repeaterIndex;
        if (from === to) continue;
        for (const element of namedElements(row)) {
            if (element.id) element.id = rowID(element.id, name, from, to);
            const given = element.getAttribute('name');
            if (given) names.push([element, rowName(given, name, from, to)]);
        }
    }
    for (const row of shown.filter(row => !kept.includes(row))) {
        for (const element of namedElements(row)) {
            element.removeAttribute('id');
            element.removeAttribute('name');
        }
        // A focused input here would stop the morph from looking past it.
        move(row, row.parentNode, null);
    }
    // A checked radio unchecks the others of its name, so no two rows may
    // have the same name on the way.
    names.forEach(([element]) => element.removeAttribute('name'));
    names.forEach(([element, value]) => element.setAttribute('name', value));
    arrangeRows(kept);
}

// followRepeaterRows readies the repeaters under target for a morph into
// fragment.
export function followRepeaterRows(target, fragment) {
    if (!target?.querySelectorAll || !fragment?.querySelectorAll) return;
    const forms = [...(target.matches?.('form') ? [target] : []), ...target.querySelectorAll('form')];
    for (const response of fragment.querySelectorAll('form')) {
        const draft = response.dataset.iridiumStateDraft;
        const form = (draft && forms.find(candidate => candidate.dataset.iridiumStateDraft === draft)) ||
            (response.id && forms.find(candidate => candidate.id === response.id));
        if (!form) continue;
        const repeaters = repeatersOf(form);
        for (const [name, repeater] of repeatersOf(response)) {
            if (repeaters.has(name)) followRows(repeaters.get(name), repeater, Boolean(draft) && form.dataset.iridiumStateDraft === draft);
        }
    }
}

// isOtherRow reports whether two rows a morph compares are known to be
// different ones.
export function isOtherRow(oldNode, newNode) {
    return matchedByItem.has(newNode) && itemID(oldNode) !== itemID(newNode);
}
