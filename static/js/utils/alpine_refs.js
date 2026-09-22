// Alpine's x-ref cleanup deletes `root._x_refs[name]` unconditionally. When
// HTMX swaps a subtree, the replacement node registers its ref before Alpine
// tears down the outgoing node, so the old cleanup removes the new ref and
// `$refs.name` becomes undefined (e.g. the infinite table scroll wrapper after
// a sort). Only release the ref while it still points at the removed element.
export function registerStableRefs(Alpine) {
    function ref() {}
    ref.inline = Alpine.skipDuringClone((el, { expression }, { cleanup }) => {
        const root = Alpine.closestRoot(el);
        if (!root._x_refs) root._x_refs = {};
        root._x_refs[expression] = el;
        cleanup(() => {
            if (root._x_refs?.[expression] === el) delete root._x_refs[expression];
        });
    });
    Alpine.directive('ref', ref);
}
