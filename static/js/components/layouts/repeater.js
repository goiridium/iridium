// Repeater Alpine component.
//
// All actual structural changes (add card, delete card, reorder cards) are
// performed server-side: the JS only updates a couple of hidden inputs and
// fires `iridium:repeater-update`. The form's HTMX live-trigger picks that up
// and POSTs the form, the server normalizes indices in the submitted data,
// and re-renders the whole repeater with the new layout.  This keeps the
// front-end stupid and the server authoritative - same approach Filament
// takes.
export const repeater = () => ({
    repeaterCount: 0,

    init() {
        // Re-sync the count whenever HTMX swaps content into our element so
        // the hidden _Count input always matches the number of cards the
        // server just rendered.
        this.syncFromDom();
        this.$el.addEventListener('htmx:after:swap', () => this.syncFromDom());
    },

    syncFromDom() {
        this.repeaterCount = this.$el.querySelectorAll('[data-repeater-card]').length;
        this.refreshOrderInputs();
    },

    /** Bump the count and ask the server to re-render with the extra slot. */
    addItem() {
        this.repeaterCount += 1;
        this.dispatchUpdate();
    },

    /**
     * Remove the card at the given index from the DOM, leaving a gap in the
     * indices.  The server's normalization pass detects the gap and compacts
     * the remaining cards down - that's what makes the indices contiguous
     * again on the next render.
     */
    removeItem(index) {
        const card = this.$el.querySelector(`[data-repeater-card][data-repeater-index="${index}"]`);
        if (card) card.remove();
        this.repeaterCount = Math.max(0, this.repeaterCount - 1);
        this.refreshOrderInputs();
        this.dispatchUpdate();
    },

    /**
     * Called by x-sort after a drag finishes.  We just re-read the cards in
     * their new DOM order and update the Order[] hidden inputs in place;
     * each card carries its ORIGINAL (server-rendered) index in its
     * data-repeater-index, and that's what we want to ship - it tells the
     * server "this OLD index is now at this NEW position".
     */
    syncOrder() {
        this.refreshOrderInputs();
        this.dispatchUpdate();
    },

    refreshOrderInputs() {
        const cards = Array.from(this.$el.querySelectorAll('[data-repeater-card]'));
        cards.forEach((card) => {
            const oldIndex = card.dataset.repeaterIndex;
            const orderInput = card.querySelector('input[name$=".Order[]"]');
            if (orderInput) orderInput.value = oldIndex;
        });
        // Bump the visible 1-based index labels so users see the right
        // numbering until the server reply lands.
        this.$el.querySelectorAll('[data-repeater-display-index]').forEach((el, i) => {
            el.innerText = String(i + 1);
        });
    },

    dispatchUpdate() {
        this.$nextTick(() => {
            this.$el.dispatchEvent(new CustomEvent('iridium-repeater-update', { bubbles: true }));
        });
    },
});
