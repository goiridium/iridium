// A widget in its place on a page (utils.WidgetPlace). The server asks it to
// render again, alone, with an event that names it (ctx.RefreshWidget).
export default () => ({
    refreshing: false,
    _listeners: null,

    init() {
        const root = this.$root;
        this._listeners = new AbortController();
        const { signal } = this._listeners;
        // On the window: htmx sends the event to the document once what made
        // the request has left the page, as a closed modal has.
        window.addEventListener(`iridium-refresh-widget:${root.dataset.widget}`, () => this.refresh(), { signal });
        root.addEventListener('htmx:response:error', event => this.refused(event), { signal });
        root.addEventListener('htmx:finally:request', () => { this.refreshing = false; }, { signal });
    },

    destroy() {
        this._listeners?.abort();
    },

    refresh() {
        const root = this.$root;
        this.refreshing = true;
        // A table widget refreshes its table's rows, which keeps the table's
        // page, sort, search and selection.
        const table = root.querySelector('[data-table-widget] [data-table-root]')?.id;
        if (table) {
            window.dispatchEvent(new CustomEvent('refresh-table', { detail: { table } }));
            return;
        }
        // With the page's query, which the widget may read.
        window.htmx.ajax('GET', root.dataset.widgetUrl + window.location.search, {
            source: root,
            target: root,
            swap: 'outerMorph',
            push: 'false',
        });
    },

    // A widget that is hidden from the user now leaves the page. That is no
    // error to report.
    refused(event) {
        if (!this.refreshing || event.detail?.ctx?.response?.status !== 403) return;
        event.stopPropagation();
        this.$root.replaceChildren();
    },
});
