export default (pollInterval = 0, basePath = "", feId = "") => ({
    selectedRows: [],
    rowIds: [],
    filters: {},
    sorts: {},
    bulkActions: [],
    search: '',
    page: 1,
    perPage: 10,
    pollInterval,
    pollTimer: null,
    isPolling: false,
    loading: false,
    loadingDelayMs: 200,
    loadingTimer : null,
    basePath,
    feId,

    init() {
        // Setup base path
        if (this.basePath === "") {
            this.basePath = window.location.pathname;
        } else if (!this.basePath.endsWith('/')) {
            this.basePath += '/';
        }

        const urlParams = new URLSearchParams(window.location.search);

        this.search = urlParams.get('search') || '';
        this.page = parseInt(urlParams.get('page')) || 1;
        this.perPage = parseInt(urlParams.get('per_page')) || 10;

        // Filters
        for (const [key, value] of urlParams.entries()) {
            const match = key.match(/^filter\[(.+)\]$/);
            if (match) this.filters[match[1]] = value;
        }

        // Sorts
        for (const [key, value] of urlParams.entries()) {
            const match = key.match(/^sort\[(.+)\]$/);
            if (match) this.sorts[match[1]] = value;
        }

        // Selected rows
        const selectedParam = urlParams.get('selected');
        if (selectedParam)
            this.selectedRows = selectedParam.split(',').map(id => parseInt(id) || id);

        // Watchers
        this.$watch('search', () => this.updateAndRefresh());
        this.$watch('page', () => this.updateAndRefresh());
        this.$watch('perPage', () => this.updateAndRefresh());
        this.$watch('filters', () => this.updateAndRefresh());
        this.$watch('sorts', () => this.updateAndRefresh());

        // A global trigger to refresh this page.
        this.$nextTick(() => {
            window.addEventListener(`iridium-${this.feId}`, () => {
                this.updateAndRefresh();
            });
        });

        if (!this.pollingDisabled())
            this.startPolling();
    },

    pollingDisabled() { return this.pollInterval === 0; },

    startPolling() {
        if (this.pollingDisabled() || this.isPolling) return;
        this.isPolling = true;

        this.pollTimer = setInterval(() => this.triggerTableUpdate(), this.pollInterval);
    },

    stopPolling() {
        if (this.pollingDisabled()) return;
        this.isPolling = false;
        if (this.pollTimer) {
            clearInterval(this.pollTimer);
            this.pollTimer = null;
        }
    },

    togglePolling(v) {
        if (this.pollingDisabled()) return;
        v ? this.startPolling() : this.stopPolling();
    },

    updateAndRefresh() {
        this.updateURL();
        this.triggerTableUpdate();
    },

    updateURL() {
        const params = new URLSearchParams();

        if (this.search) params.set('search', this.search);
        if (this.page > 1) params.set('page', this.page);
        if (this.perPage !== 10) params.set('per_page', this.perPage);

        Object.entries(this.filters).forEach(([key, value]) => {
            if (value !== '' && value !== null)
                params.set(`filter[${key}]`, value);
        });

        Object.entries(this.sorts).forEach(([key, value]) => {
            if (value !== '' && value !== null)
                params.set(`sort[${key}]`, value);
        });

        if (this.selectedRows.length > 0)
            params.set('selected', this.selectedRows.join(','));

        const newURL = window.location.pathname + (params.toString() ? '?' + params.toString() : '');
        window.history.replaceState({}, '', newURL);
    },

    getURLParams() {
        const params = {};

        if (this.search) params.search = this.search;
        if (this.page > 1) params.page = this.page;
        if (this.perPage !== 10) params.per_page = this.perPage;

        Object.entries(this.filters).forEach(([key, value]) => {
            if (value) params[`filter[${key}]`] = value;
        });

        Object.entries(this.sorts).forEach(([key, value]) => {
            if (value) params[`sort[${key}]`] = value;
        });

        if (this.selectedRows.length > 0)
            params.selected = this.selectedRows.join(',');

        return params;
    },

    getQueryString() {
        return new URLSearchParams(this.getURLParams()).toString();
    },

    getInfiniteScrollParams(pageNumber) {
        const base = this.getQueryString();
        return '?' + base + (base ? '&' : '') + 'page=' + pageNumber;
    },

    setSearch(v) { this.search = v; this.page = 1; },
    setPage(v) { this.page = Math.max(1, v); },
    setPerPage(v) { this.perPage = v; this.page = 1; },

    setFilter(col, value) {
        if (!value) delete this.filters[col];
        else this.filters[col] = value;
        this.page = 1;
    },

    clearFilter(col) { delete this.filters[col]; this.page = 1; },
    clearAllFilters() { this.filters = {}; this.page = 1; },

    setSort(col, dir) {
        if (!dir) delete this.sorts[col];
        else this.sorts[col] = dir;
    },

    removeSort(col) { delete this.sorts[col]; },
    clearSorts() { this.sorts = {}; },

    toggleSort(col) {
        const dir = this.sorts[col];
        if (dir === 'asc') this.sorts[col] = 'desc';
        else if (dir === 'desc') delete this.sorts[col];
        else this.sorts[col] = 'asc';
    },

    clearRowIds() { this.rowIds = []; },
    addRowId(id) { if (!this.rowIds.includes(id)) this.rowIds.push(id); },

    toggleSelectAllVisibleRows() {
        if (this.isAllVisibleRowsSelected()) this.clearAllVisibleRowSelections();
        else this.selectedRows = [...this.selectedRows, ...this.rowIds];
    },

    isAllVisibleRowsSelected() {
        const visible = this.rowIds.filter(id => this.selectedRows.includes(id));
        return this.rowIds.length > 0 && visible.length === this.rowIds.length;
    },

    isRowSelected(id) { return this.selectedRows.includes(id); },
    selectRow(id) { if (!this.selectedRows.includes(id)) this.selectedRows.push(id); },
    deselectRow(id) { this.selectedRows = this.selectedRows.filter(x => x !== id); },
    toggleRowSelection(id) { this.isRowSelected(id) ? this.deselectRow(id) : this.selectRow(id); },

    clearAllVisibleRowSelections() {
        const visible = this.rowIds.filter(id => this.selectedRows.includes(id));
        this.selectedRows = this.selectedRows.filter(id => !visible.includes(id));
    },

    clearAllSelections() { this.selectedRows = []; },

    get hasSelectedRows() { return this.selectedRows.length > 0; },
    get selectedRowCount() { return this.selectedRows.length; },
    getSortDirection(col) { return this.sorts[col] || null; },
    isSorted(col) { return this.sorts.hasOwnProperty(col); },

    triggerTableUpdate() {
        this.$nextTick(() => {
            const endpoint = this.basePath +  'table/data';

            htmx.ajax('get', endpoint, {
                target: '#table-content',
                swap: 'morph',
                source: '#table-content',
                values: this.getURLParams()
            });
        });
    },

    // Loading
    startLoading() {
        if (this.loadingTimer) clearTimeout(this.loadingTimer);

        // Set a timer after which apply the loading screen
        this.loadingTimer = setTimeout(() => {
            this.loading = true;
        }, this.loadingDelayMs);
    },
    stopLoading() {
        // Cancel the loading timer.
        if (this.loadingTimer) clearTimeout(this.loadingTimer);
        this.loading = false;
    },

    getHxVals() {
        return JSON.stringify(this.getURLParams());
    },

    getFormData() {
        const fd = new FormData();
        if (this.search) fd.append('search', this.search);
        if (this.page > 1) fd.append('page', this.page);
        if (this.perPage !== 10) fd.append('per_page', this.perPage);

        Object.entries(this.filters).forEach(([k, v]) => v && fd.append(`filter[${k}]`, v));
        Object.entries(this.sorts).forEach(([k, v]) => v && fd.append(`sort[${k}]`, v));

        if (this.selectedRows.length > 0)
            fd.append('selected', this.selectedRows.join(','));

        return fd;
    },
    startDrag(id) {
        this.$store.tableDrag.start();

        this.toggleRowSelection(id);
    },
    getSelectedRowsJSON() {
        return JSON.stringify({ ids: this.selectedRows });
    },

    handleDragEnter(id) {
        if (this.$store.tableDrag.active) {
            this.toggleRowSelection(id);
        }
    },

    stopDrag() {
        this.$store.tableDrag.stop();
    }
});
