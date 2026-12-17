import { deserializeFieldValue, fieldValuesEqual, readFieldValuePayload, serializeFieldValue } from '../utils/field_values.js';
import { t } from '../utils/i18n.js';
import { copyToClipboard } from '../utils/clipboard.js';
import { dispatchTableFilterClear } from '../utils/table_filter_events.js';
import { shortcutTakesKey } from '../utils/shortcut.js';
import { tableStateKey } from '../utils/table_state.js';
import { checkHeldHeight, holdHeight, releaseHeight } from '../utils/held_height.js';
import { restoreInlineEdit } from '../utils/inline_edit.js';

/*
    Table.js is the core javascript logic required for rendering tables in Iridium.
    It's stored in an Alpine.data call so it can be used globally.
    Right now it has support for the following features:
        * Filters
        * Sorting
        * Bulk actions
        * Selecting table rows (with shortcuts)
        * Searching
        * Polling
        * Pagination
        * Infinite Scrolling
        * Reactions based on sse events
        * Multiple tables per screen (due to url namespacing for storing user options)

    Row actions are handled elsewhere (inline in the rows)

    Each table relies on the table definitions unique identifier (feId) to namespace its options in the url (for saving filters, searches, etc.) and receive targeted update requests.
    Persisted tables store their state in localStorage under their stable feId.
 */

export default () => ({
    // State
    selectedRows: [],
    rowIds: [],
    activeRowId: '',
    rowKeyboardNavigationActive: false,
    tableRoot: null,
    filters: {},
    sorts: {},
    bulkActions: [],
    search: '',
    page: 1,
    perPage: 10,
    // defaultPerPage: the page size the server uses when a request carries
    // none (the table's first per-page option).
    defaultPerPage: 10,
    hiddenColumns: [],
    defaultHiddenColumns: [],
    allToggleableColumnKeys: [],
    // filterLabels: { [filterKey]: { [storedValue]: displayLabel } } — lets the
    // active-filters bar show the chosen label instead of the raw value.
    filterLabels: {},
    // filterNames: { [filterKey]: label } names each active-filter chip.
    filterNames: {},
    // requiredFilters: { [filterKey]: defaultValue } — non-dismissable filters.
    // Clearing one re-applies its default rather than removing it.
    requiredFilters: {},
    // defaultFilters: { [filterKey]: defaultValue } — every filter that carries
    // a first-render default (tab default, single default, required default),
    // a list for a multiple filter.
    // Seeded into `filters` on init BEFORE watchers attach so the control shows
    // selected and no redundant refresh fires; the server already rendered with
    // these applied.
    defaultFilters: {},
    // hiddenActiveFilters: [filterKey] — filters excluded from the active-filters
    // bar AND from Clear All (managed via their own control, e.g. a tab strip).
    hiddenActiveFilters: [],
    // showSortLabels: when true, active column sort(s) are surfaced as chips in
    // the active-filters bar. Enabled by default; set false to opt out of sort
    // labels for a specific table.
    showSortLabels: true,
    // columnLabels: { [colKey]: label } — used to render readable active-sort
    // chips ("Sorted by Name") rather than the raw column key.
    columnLabels: {},
    // multiSort: when false, selecting a column replaces the existing sort.
    multiSort: true,
    // livePulse: when false, a live refresh leaves the indicator still.
    livePulse: true,
    // columnOrder: [colKey] — user's left-to-right column order. Sent to the
    // server (col_order) which renders columns in this order.
    columnOrder: [],
    // columnWidths: { [colKey]: pixels } — client-side resize widths, applied
    // to <th> elements after render and persisted in the URL.
    columnWidths: {},

    // Persist() uses browser storage unless server-side load/save hooks are configured.
    persistLocal: false,
    filterKeys: [],
    modalFilterKeys: [],

    // Config (read from data-table-config in init)
    pollInterval: 0,
    pollTimer: null,
    isPolling: false,
    loading: false,
    _infiniteObservers: [],
    loadingDelayMs: 500,
    loadingTimer: null,
    shouldShowSkeleton: false,
    isDragging: false,
    basePath: '',
    feId: '',
    isInfinite: false,
    isLive: false,
    dragSelectRows: false,
    dragSelectionTarget: true,
    dragSelectionVisitedRows: [],
    suppressNextRowClick: false,
    pendingRowSelection: null,
    pendingRowClick: null,
    rowSelectionToken: 0,
    rowClickToken: 0,
    rowDoubleClickDelayMs: 250,
    infiniteTableHeight: null,
    infiniteTableUserHeight: false,
    infiniteTableHeightMeasurementPending: false,
    infiniteTableMaxInitialRows: 10,
    infiniteWindowMaxPages: 10,
    infinitePrefetchPx: 320,
    loadedFromPage: 1,
    loadedThroughPage: 1,
    infiniteRequestInFlight: false,
    infiniteScrollDirection: 'next',
    infiniteLastScrollTop: null,
    infiniteObservationQueued: false,
    infiniteObserverGeneration: 0,
    infiniteRetryTimer: null,
    infiniteRetryAttempts: 0,
    infiniteRetryBaseDelayMs: 1000,
    infiniteRetryMaxDelayMs: 30000,
    infiniteCanScrollToTop: false,
    scrollInfiniteToTopAfterRefresh: false,
    scrollInfiniteToBottomAfterRefresh: false,
    pendingViewportRestore: null,
    pendingInfinitePreviousViewport: null,
    backgroundRefreshInFlight: false,
    backgroundRefreshQueued: false,
    backgroundRefreshTimer: null,
    tableReloadQueued: false,
    tableReloadInFlight: false,
    tableRequestGeneration: 0,
    latestAppliedTableGeneration: 0,
    rejectedTableGenerations: {},
    lastLiveRefreshAt: 0,
    liveRefreshThrottleMs: 400,
    liveUpdatesEnabled: true,
    liveUpdatePending: false,
    liveUpdatePulse: false,
    liveUpdatePulseTimer: null,
    pendingLiveSelectionRowIds: null,
    _configObserver: null,
    _windowListeners: [],
    _rootListeners: [],
    _suppressTableRefresh: false,
    _managedTableSettleTarget: null,
    pendingTableLayout: null,
    _widthObserver: null,
    _observedTableWidth: null,
    _columnPadding: {},

    init() {
        this.tableRoot = this.$el;
        const raw = this.$el.dataset.tableConfig;
        if (raw) {
            try {
                const config = JSON.parse(raw);
                this.pollInterval = config.pollms ?? 0;
                this.basePath = config.basePath ?? '';
                this.feId = config.feid ?? '';
                this.isInfinite = config.infinite ?? false;
                this.isLive = config.live ?? false;
                this.dragSelectRows = config.dragSelectRows ?? false;
                this.allToggleableColumnKeys = config.allToggleableColKeys ?? [];
                this.defaultHiddenColumns = [...(config.defaultHiddenColKeys ?? [])];
                this.hiddenColumns = [...this.defaultHiddenColumns];
                this.filterLabels = config.filterLabels ?? {};
                this.filterNames = config.filterNames ?? {};
                this.requiredFilters = config.requiredFilters ?? {};
                this.defaultFilters = config.defaultFilters ?? {};
                this.hiddenActiveFilters = config.hiddenActiveFilters ?? [];
                this.showSortLabels = config.showSortLabels ?? true;
                this.multiSort = config.multiSort ?? true;
                this.livePulse = !config.hideLivePulse;
                this.columnLabels = config.columnLabels ?? {};
                this.filterKeys = config.filterKeys ?? [];
                this.modalFilterKeys = config.modalFilterKeys ?? [];
                this.persistLocal = config.persistLocal ?? false;
                this.defaultPerPage = this.normalisePerPage(config.defaultPerPage, 10);
                const initial = config.initialState ?? {};
                this.search = initial.search ?? '';
                this.page = initial.page ?? 1;
                this.perPage = this.normalisePerPage(initial.perPage, this.defaultPerPage);
                this.filters = initial.filters ?? {};
                const initialSorts = initial.sorts ?? {};
                const initialSortOrder = Array.isArray(initial.sortOrder) ? initial.sortOrder : [];
                this.sorts = {};
                initialSortOrder.forEach(key => {
                    if (initialSorts[key]) this.sorts[key] = initialSorts[key];
                });
                Object.entries(initialSorts).forEach(([key, value]) => {
                    if (!(key in this.sorts)) this.sorts[key] = value;
                });
                this.enforceSortMode();
                this.hiddenColumns = initial.hiddenColumns ?? this.hiddenColumns;
                this.columnOrder = initial.columnOrder ?? [];
            } catch { /* ignore parse errors */ }
        }

        if (!this.basePath.endsWith('/')) this.basePath += '/';

        if (typeof MutationObserver !== 'undefined') {
            this._configObserver = new MutationObserver(() => this.syncRuntimeConfigFromDOM());
            this._configObserver.observe(this.$el, {
                attributes: true,
                attributeFilter: ['data-table-config'],
            });
        }

        if (typeof ResizeObserver !== 'undefined') {
            this._widthObserver = new ResizeObserver(entries => {
                this.handleTableWidthChange(entries[entries.length - 1].contentRect.width);
            });
            this._widthObserver.observe(this.$el);
        }

        // An explicit URL is authoritative so shared links never get replaced
        // by an older browser-local state.
        if (this.persistLocal) this.restoreInfiniteTableHeightFromLocalStorage();
        // Snapshot the state the server rendered so a restore that matches it
        // does not re-request rows the page already contains.
        const renderedQuery = this.persistLocal ? this.serverStateKey() : '';
        const restoredLocalState = this.persistLocal
            && !this.hasExplicitTableStateInURL()
            && this.restoreStateFromLocalStorage();

        // URL widths are client-only and take precedence over stored widths.
        this.hydrateClientPreferencesFromURL();

        // Seed filter defaults the URL didn't already specify. Done BEFORE the
        // watchers below are attached so it does NOT trigger a refresh — the
        // server has already rendered the table with these same defaults applied
        // (see applyFilterDefaults in table_resolvers.go). This keeps the control
        // (tab strip, select) showing as selected on first paint and avoids the
        // wasted "apply default" round-trip that used to flash unfiltered rows.
        const seededFilters = { ...this.filters };
        let didSeedDefault = false;
        Object.entries(this.defaultFilters).forEach(([k, v]) => {
            if (v && seededFilters[k] === undefined) {
                seededFilters[k] = v;
                didSeedDefault = true;
            }
        });
        this.filters = seededFilters;

        // Drop any empty-string filter values that arrived from the URL, local
        // storage, or the server-rendered config before watchers attach, so
        // they never surface as blank chips on first paint.
        this.sweepEmptyFilters();

        // Reflect any newly-seeded defaults in the browser URL so a reload or a
        // shared/bookmarked link carries the same filter state the server just
        // rendered with. updateBrowserURL only rewrites the URL (replaceState);
        // it does NOT trigger a server refresh, and we call it before the
        // watchers attach, so the already-correct first paint is left untouched.
        // Gated on didSeedDefault so only tables that actually have a default
        // filter (and didn't already get it from the URL) touch the URL here.
        if (didSeedDefault) this.updateBrowserURL();

        // Add all watchers.
        const watchList = ['search', 'page', 'sorts'];
        watchList.forEach(key => this.$watch(key, () => {
            if (!this._suppressTableRefresh) this.updateAndRefresh();
        }));
        // Filters refresh through a dedicated watcher so empty-string values
        // (written directly by an x-model an app puts on a filter) are swept
        // from state before the refresh and never surface as blank chips.
        this.$watch('filters', () => {
            if (this._suppressTableRefresh) return;
            this.sweepEmptyFilters();
            this.updateAndRefresh();
        });
        this.$watch('perPage', () => {
            if (this._suppressTableRefresh) return;
            this.mutateAndRefresh(() => {
                this.page = 1;
            });
        });

        if (this.persistLocal) this.persistStateToLocalStorage();
        if (restoredLocalState) {
            this.updateBrowserURL();
            if (this.serverStateKey() !== renderedQuery) this.triggerTableUpdate();
        }

        // Allow sse events (or any client side event) to force refresh the table.
        this.$nextTick(() => {
            this.addWindowListener(`sync-${this.feId}`, () => this.handleLiveSync());
            this.addWindowListener(`invalidate-selection-${this.feId}`, event => {
                this.handleLiveSelectionInvalidation(event);
            });
            this.addWindowListener('refresh-table', (event) => this.handleRefreshTable(event));
        });

        this.addRootListener('iridium:field-broadcast', (e) => {
            const { name } = e.detail;
            if (!e.detail.tableScoped) return;
            if (!this.filterKeys.includes(name)) return;
            this.setFilter(name, readFieldValuePayload(e.detail));
        });

        // The table root survives content morphs, so this catches completed
        // swaps even when Alpine renders the real tbody after htmx:after:swap.
        this.addRootListener('htmx:after:settle', event => this.handleTableAfterSettle(event));
        this.addWindowListener('iridium:field-broadcast', (e) => {
            const { name } = e.detail;
            if (!e.detail.global) return;
            if (!this.filterKeys.includes(name)) return;
            this.setFilter(name, readFieldValuePayload(e.detail));
        });

        this.addWindowListener(`table-columns:change:${this.feId}`, (e) => {
            const { visibleKeys } = e.detail;
            this.hiddenColumns = this.allToggleableColumnKeys.filter(k => !visibleKeys.includes(k));
        });

        // The page-size select dispatches from inside its own table. Listening on
        // the root keeps other tables on the page from following it.
        this.addRootListener('table-pagination:change', (e) => {
            const { page, perPage } = e.detail;
            if (perPage !== undefined) {
                this.mutateAndRefresh(() => {
                    this.perPage = this.normalisePerPage(perPage, this.perPage);
                    this.page = 1;
                });
                return;
            }
            if (page !== undefined) this.page = page;
        });

        this.addWindowListener('keydown', event => {
            this.handleRowNavigationKeydown(event);
            this.handlePaginationKeydown(event);
        });
        this.addWindowListener('htmx:after:request', event => this.handleBulkActionRequestFinished(event));
        // The content region is replaced by normal table refreshes. Keep these
        // listeners on the table root so they survive every content swap.
        this.addRootListener('htmx:before:request', event => this.handleTableBeforeRequest(event));
        this.addRootListener('htmx:before:swap', event => this.handleTableBeforeSwap(event));
        this.addRootListener('htmx:after:swap', event => this.handleTableAfterSwap(event));
        this.addRootListener('htmx:response:error', event => this.handleTableResponseError(event));
        this.addRootListener('htmx:response:error', restoreInlineEdit);
        this.addRootListener('htmx:error', restoreInlineEdit);

        if (this.pollInterval > 0) this.startPolling();

        // Cap an infinite table's height before the browser first paints it.
        this.updateInfiniteTableHeight();
        // Sync row IDs after Alpine processes x-if templates on initial render
        this.$nextTick(() => this.reconcileTable());
    },

    addWindowListener(name, handler) {
        window.addEventListener(name, handler);
        this._windowListeners.push({ name, handler });
    },

    addRootListener(name, handler) {
        this.$el.addEventListener(name, handler);
        this._rootListeners.push({ name, handler });
    },

    isTableReloadTrigger(trigger) {
        if (!trigger?.hasAttribute || !trigger?.closest) return;

        return Boolean(
            trigger.id === `table-content-${this.feId}` ||
            trigger.hasAttribute('data-table-reload') ||
            trigger.closest('[data-pagination]')
        );
    },

    handleTableBeforeRequest(event) {
        if (this.isTableReloadTrigger(event.detail?.ctx?.sourceElement || event.detail?.elt)) this.startLoading();
    },

    handleTableAfterSwap(event) {
        const target = event.detail?.ctx?.target || event.detail?.target;
        if (target?.id === `table-content-${this.feId}`) {
            this.stopLoading();
            this.applyColumnWidths();
            this.pendingTableLayout = null;
        }
        if (target?.id === `table-body-${this.feId}`) {
            this.reconcileLiveSelection();
        }
    },

    handleTableBeforeSwap(event) {
        const ctx = event.detail?.ctx;
        // A table swap invalidates delayed row clicks. The old row may be gone
        // before the timer fires, so it must not be allowed to change selection
        // in the new table.
        this.clearPendingRowSelection();
        this.clearPendingRowClick();

        // The reader can scroll on while a live refresh or a page of earlier
        // rows is on its way. Note their place again just before the swap, so
        // the table doesn't go back to where it was when it sent the request.
        if (
            (this.pendingViewportRestore || this.pendingInfinitePreviousViewport) &&
            this.isManagedTableTarget(ctx?.target)
        ) {
            const viewport = this.captureInfiniteViewport({ preserveTop: true });
            if (viewport && this.pendingViewportRestore) this.pendingViewportRestore = viewport;
            if (viewport && this.pendingInfinitePreviousViewport) this.pendingInfinitePreviousViewport = viewport;
        }

        const rawGeneration = ctx?.response?.headers.get('X-Iridium-Table-Generation');
        const generation = Number.parseInt(rawGeneration, 10);
        if (!Number.isFinite(generation) || generation < 1) return;

        if (generation < this.tableRequestGeneration) {
            event.preventDefault();
            this.rejectedTableGenerations[generation] = true;
            return;
        }
        this.latestAppliedTableGeneration = Math.max(this.latestAppliedTableGeneration, generation);

        if (ctx?.target?.id === `table-content-${this.feId}`) {
            this.applyPendingTableLayoutToSwap(event.detail?.tasks, generation);
        }
    },

    handleTableAfterSettle(event) {
        if (this.consumeManagedTableSettle(event.target)) {
            // A live refresh puts the reader back in the task that swapped its
            // rows. A tick later the browser could have painted them, or moved
            // on with the reader's scrolling, which the restore would undo.
            const restoredViewport = this.restoreInfiniteViewport();
            this.$nextTick(() => {
                if (restoredViewport) this.finishBackgroundRefresh();
                this.finishInfiniteScrollToTop();
                this.finishInfiniteScrollToBottom();
                this.resumeQueuedBackgroundRefresh();
            });
            return;
        }
        this.syncRuntimeConfigFromDOM();
        this.$nextTick(() => this.reconcileTable());
    },

    handleTableResponseError(event) {
        if (!this.isTableReloadTrigger(event.detail?.ctx?.sourceElement || event.detail?.elt)) return;
        this.stopLoading();
        this.pendingTableLayout = null;
        this.pendingViewportRestore = null;
        this.finishBackgroundRefresh();
    },

    // Whether the table's own request swaps this element. A refresh names it by
    // a selector, an infinite page by the row it loads beside.
    isManagedTableTarget(target) {
        const managedTarget = this._managedTableSettleTarget;
        if (!managedTarget) return false;

        return typeof managedTarget === 'string'
            ? target?.matches?.(managedTarget) === true
            : target === managedTarget;
    },

    consumeManagedTableSettle(target) {
        if (!this.isManagedTableTarget(target)) return false;
        this._managedTableSettleTarget = null;
        return true;
    },

    nextTableRequestGeneration() {
        this.tableRequestGeneration++;
        return this.tableRequestGeneration;
    },

    consumeRejectedTableGeneration(generation) {
        if (!this.rejectedTableGenerations[generation]) return false;
        delete this.rejectedTableGenerations[generation];
        return true;
    },

    destroy() {
        releaseHeight(this.tableRoot);
        this._windowListeners.forEach(({ name, handler }) => {
            window.removeEventListener(name, handler);
        });
        this._windowListeners = [];
        this._rootListeners.forEach(({ name, handler }) => {
            this.$el.removeEventListener(name, handler);
        });
        this._rootListeners = [];

        if (this.pollTimer) window.clearInterval(this.pollTimer);
        if (this.backgroundRefreshTimer) window.clearTimeout(this.backgroundRefreshTimer);
        if (this.loadingTimer) window.clearTimeout(this.loadingTimer);
        if (this.infiniteRetryTimer) window.clearTimeout(this.infiniteRetryTimer);
        if (this.liveUpdatePulseTimer) window.clearTimeout(this.liveUpdatePulseTimer);
        this.clearPendingRowSelection();
        this.clearPendingRowClick();
        this._configObserver?.disconnect();
        this._configObserver = null;
        this._widthObserver?.disconnect();
        this._widthObserver = null;
        this._managedTableSettleTarget = null;
        this.pendingTableLayout = null;
        this.pendingLiveSelectionRowIds = null;
        this.pendingInfinitePreviousViewport = null;
        this.infiniteObservationQueued = false;
        this.disconnectInfiniteObservers();
    },


    // Helper: "ctxPage" -> "users_page"
    paramKey(key) {
        return this.feId ? `${this.feId}_${key}` : key;
    },

    // Page sizes arrive as strings from the page-size select and storage.
    normalisePerPage(value, fallback) {
        const size = Number.parseInt(value, 10);
        if (!Number.isFinite(size) || size < 1) return fallback;
        return Math.min(500, size);
    },

    tableStateStorageKey() {
        return tableStateKey(this.feId);
    },

    hasExplicitTableStateInURL() {
        const params = new URLSearchParams(window.location.search);
        const prefix = this.feId ? `${this.feId}_` : '';
        for (const key of params.keys()) {
            if (key === this.paramKey('search') || key === this.paramKey('page') ||
                key === this.paramKey('per_page') || key === this.paramKey('hidden_cols') ||
                key === this.paramKey('col_order') || key.startsWith(`${prefix}filter[`) ||
                key.startsWith(`${prefix}sort[`)) return true;
        }
        return false;
    },

    persistStateToLocalStorage() {
        if (!this.persistLocal || !this.feId) return;
        const state = {
            search: String(this.search ?? '').slice(0, 255),
            page: Math.max(1, Number(this.page) || 1),
            perPage: this.normalisePerPage(this.perPage, this.defaultPerPage),
            filters: this.filters,
            sorts: this.sortStateForCurrentMode(),
            hiddenColumns: this.hiddenColumns,
            columnOrder: this.columnOrder,
            columnWidths: this.columnWidths,
            infiniteTableHeight: this.isInfinite && this.infiniteTableUserHeight
                ? Math.min(4000, Math.max(96, Math.round(Number(this.infiniteTableHeight) || 96)))
                : null,
        };
        try {
            localStorage.setItem(this.tableStateStorageKey(), JSON.stringify({ version: 1, state }));
        } catch { /* Browser storage may be unavailable or full. */ }
    },

    restoreStateFromLocalStorage() {
        if (!this.feId) return false;
        try {
            const persisted = JSON.parse(localStorage.getItem(this.tableStateStorageKey()) || 'null');
            if (!persisted || persisted.version !== 1 || !persisted.state) return false;

            const state = persisted.state;
            const allowedFilters = new Set(this.filterKeys);
            const allowedColumns = new Set(Object.keys(this.columnLabels));
            const cleanMap = (value, allowed, validValue, limit = 20) => {
                if (!value || typeof value !== 'object' || Array.isArray(value)) return {};
                return Object.fromEntries(Object.entries(value)
                    .filter(([key, item]) => allowed.has(key) && validValue(item))
                    .slice(0, limit)
                    .map(([key, item]) => [key, Array.isArray(item)
                        ? [...new Set(item.map(value => String(value).slice(0, 255)).filter(Boolean))].slice(0, 50)
                        : String(item).slice(0, 255)]));
            };
            const cleanColumns = (value) => Array.isArray(value)
                ? [...new Set(value.filter(key => typeof key === 'string' && allowedColumns.has(key)))].slice(0, 100)
                : [];

            this.search = typeof state.search === 'string' ? state.search.slice(0, 255) : '';
            this.page = Math.max(1, Number.parseInt(state.page, 10) || 1);
            this.perPage = this.normalisePerPage(state.perPage, this.defaultPerPage);
            // Empty-string / empty-array filter values are "no filter" and are
            // never restored (a prior session's stray blank text filter would
            // otherwise re-surface as a blank chip on every load).
            this.filters = cleanMap(state.filters, allowedFilters, value =>
                (typeof value === 'string' && value !== '')
                || (Array.isArray(value) && value.length > 0 && value.every(item => typeof item === 'string' && item !== '')));
            this.sorts = cleanMap(state.sorts, allowedColumns, value => value === 'asc' || value === 'desc');
            this.enforceSortMode();
            this.hiddenColumns = cleanColumns(state.hiddenColumns)
                .filter(key => this.allToggleableColumnKeys.includes(key));
            this.columnOrder = cleanColumns(state.columnOrder);
            this.columnWidths = Object.fromEntries(Object.entries(state.columnWidths || {})
                .filter(([key, width]) => allowedColumns.has(key) && Number.isFinite(Number(width)))
                .slice(0, 100)
                .map(([key, width]) => [key, Math.min(2000, Math.max(48, Number(width)))]));
            return true;
        } catch {
            this.clearPersistedState();
            return false;
        }
    },

    restoreInfiniteTableHeightFromLocalStorage() {
        if (!this.feId || !this.isInfinite) return false;
        try {
            const persisted = JSON.parse(localStorage.getItem(this.tableStateStorageKey()) || 'null');
            const height = Number(persisted?.state?.infiniteTableHeight);
            if (persisted?.version !== 1 || !Number.isFinite(height) || height < 96) return false;

            this.infiniteTableHeight = Math.min(4000, Math.round(height));
            this.infiniteTableUserHeight = true;
            return true;
        } catch {
            this.clearPersistedState();
            return false;
        }
    },

    clearPersistedState() {
        if (!this.feId) return;
        try { localStorage.removeItem(this.tableStateStorageKey()); } catch { /* Ignore unavailable storage. */ }
    },

    hydrateClientPreferencesFromURL() {
        const params = new URLSearchParams(window.location.search);
        const widthsKey = this.paramKey('col_widths');
        if (params.has(widthsKey)) {
            this.columnWidths = {};
            params.get(widthsKey).split(',').forEach(pair => {
                const [k, w] = pair.split(':');
                const n = parseInt(w);
                if (k && !Number.isNaN(n)) this.columnWidths[k] = n;
            });
        }
    },

    updateAndRefresh() {
        this.updateBrowserURL();
        this.triggerTableUpdate();
    },

    syncRuntimeConfigFromDOM() {
        const raw = this.$el?.dataset?.tableConfig;
        if (!raw) return;

        let config;
        try {
            config = JSON.parse(raw);
        } catch {
            return;
        }

        const nextInfinite = config.infinite ?? false;
        this.isLive = config.live ?? false;
        this.multiSort = config.multiSort ?? true;
        this.livePulse = !config.hideLivePulse;
        this.enforceSortMode();
        this.defaultHiddenColumns = [...(config.defaultHiddenColKeys ?? this.defaultHiddenColumns)];
        if (nextInfinite === this.isInfinite) return;

        this.isInfinite = nextInfinite;
        this.pendingViewportRestore = null;
        this.pendingInfinitePreviousViewport = null;
        this.backgroundRefreshInFlight = false;
        this.backgroundRefreshQueued = false;
        this.tableReloadQueued = false;
        this.tableReloadInFlight = false;
        if (this.backgroundRefreshTimer) window.clearTimeout(this.backgroundRefreshTimer);
        this.backgroundRefreshTimer = null;
        this._infiniteObservers.forEach(observer => observer.disconnect());
        this._infiniteObservers = [];
        this.loadedFromPage = 1;
        this.loadedThroughPage = 1;
        this.infiniteRequestInFlight = false;
        this.infiniteScrollDirection = 'next';
        this.infiniteLastScrollTop = null;
        this.infiniteObservationQueued = false;
        this.clearInfiniteRetry();
        this._managedTableSettleTarget = null;
        this.infiniteCanScrollToTop = false;
        this.scrollInfiniteToTopAfterRefresh = false;
        this.scrollInfiniteToBottomAfterRefresh = false;
        this.infiniteTableHeight = null;
        this.infiniteTableUserHeight = false;
        this.infiniteTableHeightMeasurementPending = false;
        this.stopLoading();
    },

    mutateAndRefresh(fn) {
        this._suppressTableRefresh = true;
        fn();
        this.$nextTick(() => {
            this._suppressTableRefresh = false;
            this.updateAndRefresh();
        });
    },

    updateBrowserURL() {
        this.persistStateToLocalStorage();
        const urlParams = new URLSearchParams(window.location.search);
        const prefix = this.feId ? `${this.feId}_` : '';

        // Clean existing params for THIS table
        const keysToDelete = [];
        for (const key of urlParams.keys()) {
            if (key === this.paramKey('search') || key === this.paramKey('page') ||
                key === this.paramKey('per_page') || key === this.paramKey('selected') ||
                key === this.paramKey('hidden_cols') || key === this.paramKey('col_order') ||
                key === this.paramKey('col_widths') ||
                key === this.paramKey('sort_order') ||
                key.startsWith(`${prefix}filter[`) || key.startsWith(`${prefix}sort[`)) {
                keysToDelete.push(key);
            }
        }
        keysToDelete.forEach(k => urlParams.delete(k));

        // Set new values (Namespaced)
        if (this.search) urlParams.set(this.paramKey('search'), this.search);
        if (this.page > 1) urlParams.set(this.paramKey('page'), this.page);
        if (this.perPage !== this.defaultPerPage) urlParams.set(this.paramKey('per_page'), this.perPage);

        Object.entries(this.filters).forEach(([k, v]) => v && urlParams.set(`${prefix}filter[${k}]`, serializeFieldValue(v)));
        const sorts = this.sortStateForCurrentMode();
        Object.entries(sorts).forEach(([k, v]) => v && urlParams.set(`${prefix}sort[${k}]`, v));
        const sortOrder = Object.entries(sorts).filter(([, value]) => value).map(([key]) => key);
        if (sortOrder.length > 0) urlParams.set(this.paramKey('sort_order'), sortOrder.join(','));

        // Persist column visibility so a reload / shared link keeps the user's
        // chosen columns. Only written once the user has hidden something — an
        // empty selection falls back to the per-column defaults on next load.
        if (this.hiddenColumns.length > 0)
            urlParams.set(this.paramKey('hidden_cols'), this.hiddenColumns.join(','));

        // Persist column order and any resized widths.
        if (this.columnOrder.length > 0)
            urlParams.set(this.paramKey('col_order'), this.columnOrder.join(','));
        const widthPairs = Object.entries(this.columnWidths).map(([k, w]) => `${k}:${w}`);
        if (widthPairs.length > 0)
            urlParams.set(this.paramKey('col_widths'), widthPairs.join(','));

        // Selected rows stay out of the URL: nothing reads them back, and the
        // URL isn't rewritten when the selection changes. A stale one from an
        // older link is removed above.

        const newPath = window.location.pathname + (urlParams.toString() ? '?' + urlParams.toString() : '');
        // Keep the entry's state: htmx restores a page on Back only when the
        // entry still carries the state it wrote.
        window.history.replaceState(window.history.state, '', newPath);
    },


    // Returns paramaters required by the server
    getServerParams() {
        const p = {};
        // Echo our front-end id back so the server renders the data fragment with
        // the SAME id we already have in the DOM. Required when one table
        // definition is rendered multiple times per page.
        // each instance carries a distinct feid, and without sending it the data
        // route would fall back to the definition's id and break per-instance
        // targeting/namespacing on refresh.
        if (this.feId) p.feid = this.feId;
        if (this.search) p.search = this.search;
        if (this.page > 1) p.page = this.page;
        // Always sent: without it the server falls back to the table's default
        // page size, which is only right while the user has not picked another.
        p.per_page = this.perPage;

        Object.entries(this.filters).forEach(([k, v]) => v && (p[`filter[${k}]`] = serializeFieldValue(v)));
        const sorts = this.sortStateForCurrentMode();
        Object.entries(sorts).forEach(([k, v]) => v && (p[`sort[${k}]`] = v));
        const sortOrder = Object.entries(sorts).filter(([, value]) => value).map(([key]) => key);
        if (sortOrder.length > 0) p.sort_order = sortOrder.join(',');
        // Always send hidden_cols (even empty) so the server treats the client's
        // column-visibility selection as authoritative rather than re-applying
        // the per-column defaults.
        p.hidden_cols = this.hiddenColumns.join(',');
        // Column order is resolved server-side (col_order); widths are client-only.
        if (this.columnOrder.length > 0) p.col_order = this.columnOrder.join(',');
        return p;
    },

    // Order-independent key for the server-side table state, used to detect
    // whether client state differs from what the server rendered.
    serverStateKey() {
        const params = this.getServerParams();
        delete params.feid;
        return new URLSearchParams(Object.entries(params).sort(([a], [b]) => a.localeCompare(b))).toString();
    },

    // Returns String: "search=foo&ctxPage=1" as an example
    getServerQueryString() {
        return new URLSearchParams(this.getServerParams()).toString();
    },

    // This is simply a utility function to wrap the server query string in base url.
    // This is mostly used by actions to insure they include the current query params of their parent table
    // so they can populate their ctx's table request field as well (useful for action fn callbacks)
    wrapServerQueryString(qs) {
        return qs + "?" + new URLSearchParams(this.getServerParams()).toString();
    },

    triggerTableUpdate({ preserveViewport = false } = {}) {
        if (!preserveViewport && (
            this.tableReloadInFlight ||
            this.infiniteRequestInFlight ||
            this.backgroundRefreshInFlight
        )) {
            this.tableReloadQueued = true;
            return;
        }
        if (!preserveViewport) {
            this.tableReloadInFlight = true;
            if (this.isInfinite) {
                this.disconnectInfiniteObservers();
                this.infiniteObservationQueued = false;
            }
        }
        this.$nextTick(() => {
            // Live refreshes replace only tbody contents. Query changes still
            // refresh the complete data region so headers and table chrome can
            // respond to filters, sorting and authorization changes.
            const liveRefresh = preserveViewport;
            const swap = liveRefresh ? 'outerMorph' : 'outerHTML';
            const target = liveRefresh
                ? '#table-body-' + this.feId
                : '#table-content-' + this.feId;
            const path = liveRefresh ? 'table/row' : 'table/data';
            const values = this.getServerParams();
            const generation = this.nextTableRequestGeneration();
            values.request_generation = generation;
            let hasViewportSnapshot = false;
            if (liveRefresh) {
                this.pendingTableLayout = null;
                this.pendingLiveSelectionRowIds = this.renderedRowIds();
                this.freezeLiveColumnLayout();
                values.live_refresh = 'true';
                if (this.isInfinite) {
                    this.pendingViewportRestore = this.captureInfiniteViewport({ preserveTop: true });
                    hasViewportSnapshot = this.pendingViewportRestore !== null;
                    const pageWindow = this.infinitePageWindow();
                    values.loaded_from_page = pageWindow.from;
                    values.loaded_through_page = pageWindow.through;
                } else {
                    this.pendingViewportRestore = null;
                }
            } else {
                const layout = this.captureTableLayout();
                this.pendingTableLayout = layout ? { ...layout, generation } : null;
                this.pendingViewportRestore = null;
                this.backgroundRefreshQueued = false;
                // A shorter result must not shorten the page under the reader
                // and pull them away from the table (held_height.js).
                holdHeight(this.tableRoot);
            }
            this._managedTableSettleTarget = target;
            htmx.ajax('get', this.basePath + path, {
                target,
                source: target,
                swap,
                values,
                push: 'false',
            }).then(() => {
                this.stopLoading();
                const rejected = this.consumeRejectedTableGeneration(generation);
                if (rejected) {
                    this.pendingViewportRestore = null;
                    if (liveRefresh) this.pendingLiveSelectionRowIds = null;
                    if (liveRefresh) this.finishBackgroundRefresh();
                    if (!liveRefresh) {
                        this.tableReloadInFlight = false;
                        if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                    }
                    return;
                }
                this.$nextTick(() => {
                    this.reconcileTable();
                    if (!liveRefresh) this.finishInfiniteScrollToTop();
                    if (!liveRefresh) this.finishInfiniteScrollToBottom();
                    if (!liveRefresh) {
                        checkHeldHeight(this.tableRoot);
                        this.tableReloadInFlight = false;
                        if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                    }
                });
                if (liveRefresh && this.pendingLiveSelectionRowIds !== null) {
                    this.pendingLiveSelectionRowIds = null;
                }
                if (liveRefresh) this.flashLiveUpdateIndicator();
                if (liveRefresh && !hasViewportSnapshot) this.finishBackgroundRefresh();
            }).catch(() => {
                this._managedTableSettleTarget = null;
                this.stopLoading();
                if (this.pendingTableLayout?.generation === generation) this.pendingTableLayout = null;
                this.pendingViewportRestore = null;
                if (liveRefresh) this.pendingLiveSelectionRowIds = null;
                this.scrollInfiniteToTopAfterRefresh = false;
                this.scrollInfiniteToBottomAfterRefresh = false;
                this.finishBackgroundRefresh();
                if (!liveRefresh) {
                    checkHeldHeight(this.tableRoot);
                    this.tableReloadInFlight = false;
                    if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                }
                if (liveRefresh || this.isInfinite) this.$nextTick(() => this.reconcileTable());
            });
        });
    },

    refreshInBackground() {
        if (!this.liveUpdatesEnabled) {
            this.liveUpdatePending = true;
            return;
        }
        if (this.backgroundRefreshInFlight) {
            this.backgroundRefreshQueued = true;
            return;
        }
        if (this.tableReloadInFlight || this.tableReloadQueued) {
            this.backgroundRefreshQueued = true;
            return;
        }
        if (this.isInfinite && this.infiniteRequestInFlight) {
            this.backgroundRefreshQueued = true;
            return;
        }

        const elapsed = Date.now() - this.lastLiveRefreshAt;
        const wait = Math.max(0, this.liveRefreshThrottleMs - elapsed);
        if (wait > 0) {
            this.backgroundRefreshQueued = true;
            if (!this.backgroundRefreshTimer) {
                this.backgroundRefreshTimer = window.setTimeout(() => {
                    this.backgroundRefreshTimer = null;
                    if (!this.backgroundRefreshQueued) return;
                    this.backgroundRefreshQueued = false;
                    this.refreshInBackground();
                }, wait);
            }
            return;
        }

        this.backgroundRefreshInFlight = true;
        this.lastLiveRefreshAt = Date.now();
        this.disconnectInfiniteObservers();
        this.triggerTableUpdate({ preserveViewport: true });
    },

    resumeQueuedBackgroundRefresh() {
        if (
            !this.backgroundRefreshQueued ||
            this.tableReloadInFlight ||
            this.tableReloadQueued ||
            this.backgroundRefreshInFlight ||
            this.backgroundRefreshTimer
        ) return;
        this.backgroundRefreshQueued = false;
        this.$nextTick(() => this.refreshInBackground());
    },

    handleLiveSync() {
        if (this.isLive) this.refreshInBackground();
    },

    handleLiveSelectionInvalidation(event) {
        if (!this.isLive) return;

        const ids = event?.detail?.ids ?? [event?.detail?.id];
        const invalidated = new Set(this.normaliseRowIds(Array.isArray(ids) ? ids : [ids]));
        if (invalidated.size === 0) return;

        this.clearPendingRowSelection();
        this.clearPendingRowClick();
        this.replaceSelectedRows(this.selectedRows.filter(id => !invalidated.has(id)));
        this.updateBrowserURL();
    },

    reconcileLiveSelection() {
        const previousRows = this.pendingLiveSelectionRowIds;
        this.pendingLiveSelectionRowIds = null;
        if (previousRows === null) return;

        const currentRows = new Set(this.renderedRowIds());
        const disappeared = previousRows.filter(id => !currentRows.has(id));
        if (disappeared.length === 0) return;

        const invalidated = new Set(disappeared);
        this.replaceSelectedRows(this.selectedRows.filter(id => !invalidated.has(id)));
        this.updateBrowserURL();
    },

    handleRefreshTable(event) {
        if (event?.detail?.sse && !this.isLive) return;
        this.refreshInBackground();
    },

    toggleLiveUpdates() {
        this.liveUpdatesEnabled = !this.liveUpdatesEnabled;
        if (!this.liveUpdatesEnabled || !this.liveUpdatePending) return;

        this.liveUpdatePending = false;
        this.refreshInBackground();
    },

    flashLiveUpdateIndicator() {
        if (!this.livePulse) return;
        if (this.liveUpdatePulseTimer) window.clearTimeout(this.liveUpdatePulseTimer);
        this.liveUpdatePulse = false;
        this.$nextTick(() => {
            this.liveUpdatePulse = true;
            this.liveUpdatePulseTimer = window.setTimeout(() => {
                this.liveUpdatePulse = false;
                this.liveUpdatePulseTimer = null;
            }, 900);
        });
    },

    finishBackgroundRefresh() {
        if (!this.backgroundRefreshInFlight) return;
        this.backgroundRefreshInFlight = false;
        if (this.resumeQueuedTableReload()) return;
        if (!this.backgroundRefreshQueued) {
            this.resumeQueuedInfiniteObservation();
            return;
        }

        this.backgroundRefreshQueued = false;
        this.$nextTick(() => this.refreshInBackground());
    },

    resumeQueuedTableReload() {
        if (
            !this.tableReloadQueued ||
            this.tableReloadInFlight ||
            this.infiniteRequestInFlight ||
            this.backgroundRefreshInFlight
        ) return false;
        this.tableReloadQueued = false;
        this.triggerTableUpdate();
        return true;
    },

    // Infinite Scroll //

    infiniteRows() {
        if (!this.tableRoot) return [];
        return Array.from(this.tableRoot.querySelectorAll('tbody tr[data-row-id][data-infinite-page]'));
    },

    disconnectInfiniteObservers() {
        this.infiniteObserverGeneration++;
        this._infiniteObservers.forEach(observer => observer.disconnect());
        this._infiniteObservers = [];
    },

    resumeQueuedInfiniteObservation() {
        if (
            !this.infiniteObservationQueued ||
            this.tableReloadInFlight ||
            this.infiniteRequestInFlight ||
            this.backgroundRefreshInFlight
        ) return;
        this.infiniteObservationQueued = false;
        this.$nextTick(() => this.reconcileTable());
    },

    clearInfiniteRetry() {
        if (this.infiniteRetryTimer) window.clearTimeout(this.infiniteRetryTimer);
        this.infiniteRetryTimer = null;
        this.infiniteRetryAttempts = 0;
    },

    scheduleInfiniteRetry(el, triggeredAttribute) {
        if (this.infiniteRetryTimer) window.clearTimeout(this.infiniteRetryTimer);
        this.infiniteRetryAttempts++;
        const delay = Math.min(
            this.infiniteRetryMaxDelayMs,
            this.infiniteRetryBaseDelayMs * (2 ** (this.infiniteRetryAttempts - 1)),
        );
        this.infiniteRetryTimer = window.setTimeout(() => {
            this.infiniteRetryTimer = null;
            if (el.isConnected === false) return;
            el.removeAttribute(triggeredAttribute);
            this.reconcileTable();
        }, delay);
    },

    infinitePageWindow() {
        const pages = [...new Set(this.infiniteRows()
            .map(row => Number.parseInt(row.dataset.infinitePage, 10))
            .filter(page => Number.isFinite(page) && page > 0))]
            .sort((a, b) => a - b);
        return {
            pages,
            from: pages[0] || 1,
            through: pages[pages.length - 1] || 1,
        };
    },

    // Once the window is full, each forward load trims its oldest page.
    infiniteWindowFull() {
        return this.infinitePageWindow().pages.length >= this.infiniteWindowMaxPages;
    },

    syncInfinitePageState() {
        const pageWindow = this.infinitePageWindow();
        this.loadedFromPage = pageWindow.from;
        this.loadedThroughPage = pageWindow.through;
        const content = document.getElementById('table-content-' + this.feId);
        if (content) {
            content.dataset.loadedFromPage = this.loadedFromPage;
            content.dataset.loadedThroughPage = this.loadedThroughPage;
        }
        return pageWindow;
    },

    trimInfiniteWindow(removeFrom = 'start') {
        const pageWindow = this.infinitePageWindow();
        if (pageWindow.pages.length <= this.infiniteWindowMaxPages) {
            this.syncInfinitePageState();
            return false;
        }

        const viewport = removeFrom === 'start' ? this.captureInfiniteViewport() : null;
        const excessPageCount = pageWindow.pages.length - this.infiniteWindowMaxPages;
        const removedPages = removeFrom === 'end'
            ? pageWindow.pages.slice(-excessPageCount)
            : pageWindow.pages.slice(0, excessPageCount);
        const removedPageSet = new Set(removedPages);
        this.infiniteRows().forEach(row => {
            const page = Number.parseInt(row.dataset.infinitePage, 10);
            if (removedPageSet.has(page)) row.remove();
        });

        this.syncInfinitePageState();
        if (viewport) this.restoreInfiniteViewportSnapshot(viewport);
        return true;
    },

    handleInfiniteScroll(event) {
        const wrapper = event.currentTarget;
        const previousDirection = this.infiniteScrollDirection;
        if (this.infiniteLastScrollTop !== null) {
            if (wrapper.scrollTop > this.infiniteLastScrollTop + 1) this.infiniteScrollDirection = 'next';
            if (wrapper.scrollTop < this.infiniteLastScrollTop - 1) this.infiniteScrollDirection = 'previous';
        }
        this.infiniteLastScrollTop = wrapper.scrollTop;
        this.updateInfiniteScrollTopVisibility(wrapper);

        if (
            previousDirection !== this.infiniteScrollDirection &&
            !this.tableReloadInFlight &&
            !this.infiniteRequestInFlight &&
            !this.backgroundRefreshInFlight
        ) {
            this.$nextTick(() => this.reconcileTable());
        }
    },

    updateInfiniteScrollTopVisibility(wrapper = this.$refs.tableScrollWrapper) {
        if (!this.isInfinite || !wrapper) {
            this.infiniteCanScrollToTop = false;
            return;
        }

        const threshold = Math.max(160, wrapper.clientHeight * 0.5);
        const canScrollToTop = this.loadedFromPage > 1 || wrapper.scrollTop > threshold;
        if (this.infiniteCanScrollToTop !== canScrollToTop) {
            this.infiniteCanScrollToTop = canScrollToTop;
        }
    },

    scrollInfiniteTableToTop() {
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;

        if (this.loadedFromPage > 1) {
            this.scrollInfiniteToBottomAfterRefresh = false;
            this.scrollInfiniteToTopAfterRefresh = true;
            if (this.page === 1) {
                this.triggerTableUpdate();
                return;
            }

            this._suppressTableRefresh = true;
            this.page = 1;
            this.$nextTick(() => {
                this._suppressTableRefresh = false;
                this.triggerTableUpdate();
            });
            return;
        }

        wrapper.scrollTo({ top: 0, left: wrapper.scrollLeft, behavior: 'smooth' });
    },

    // The last page, from the record count the server rendered.
    infiniteLastPage() {
        const content = document.getElementById?.('table-content-' + this.feId);
        const total = Number.parseInt(content?.dataset?.totalRecords, 10);
        if (!Number.isFinite(total) || total <= 0 || this.perPage < 1) return 1;
        return Math.max(1, Math.ceil(total / this.perPage));
    },

    // Scrolls to the last row. When the loaded window stops short of the last
    // page, the table reloads at the last page and scrolls once it lands.
    scrollInfiniteTableToBottom() {
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;

        const lastPage = this.infiniteLastPage();
        if (this.loadedThroughPage < lastPage) {
            this.scrollInfiniteToTopAfterRefresh = false;
            this.scrollInfiniteToBottomAfterRefresh = true;
            if (this.page === lastPage) {
                this.triggerTableUpdate();
                return;
            }

            this._suppressTableRefresh = true;
            this.page = lastPage;
            this.$nextTick(() => {
                this._suppressTableRefresh = false;
                this.triggerTableUpdate();
            });
            return;
        }

        wrapper.scrollTo({ top: wrapper.scrollHeight, left: wrapper.scrollLeft, behavior: 'smooth' });
    },

    finishInfiniteScrollToBottom() {
        if (!this.scrollInfiniteToBottomAfterRefresh) return;
        this.scrollInfiniteToBottomAfterRefresh = false;
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;
        wrapper.scrollTo({ top: wrapper.scrollHeight, left: wrapper.scrollLeft });
        this.infiniteLastScrollTop = wrapper.scrollTop;
        this.updateInfiniteScrollTopVisibility(wrapper);
    },

    finishInfiniteScrollToTop() {
        if (!this.scrollInfiniteToTopAfterRefresh) return;
        this.scrollInfiniteToTopAfterRefresh = false;
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;
        wrapper.scrollTo({ top: 0, left: wrapper.scrollLeft });
        this.updateInfiniteScrollTopVisibility(wrapper);
    },

    captureInfiniteViewport({ preserveTop = false } = {}) {
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return null;

        const wrapperRect = wrapper.getBoundingClientRect();
        const header = wrapper.querySelector('thead');
        const visibleTop = Math.max(wrapperRect.top, header?.getBoundingClientRect().bottom || wrapperRect.top);
        const rows = Array.from(wrapper.querySelectorAll('tbody tr[data-row-id]'));
        const anchor = rows.find(row => row.getBoundingClientRect().bottom > visibleTop);

        return {
            rowId: anchor?.dataset.rowId || '',
            rowOffset: anchor ? anchor.getBoundingClientRect().top - visibleTop : 0,
            scrollTop: wrapper.scrollTop,
            scrollLeft: wrapper.scrollLeft,
            atTop: preserveTop && wrapper.scrollTop <= 1,
        };
    },

    restoreInfiniteViewport() {
        const snapshot = this.pendingViewportRestore;
        if (!snapshot) return false;
        this.pendingViewportRestore = null;

        this.restoreInfiniteViewportSnapshot(snapshot);
        return true;
    },

    // Setting a scroll position, even the one the table has, ends a smooth
    // scroll such as the one back to the top, so the table only moves when
    // the rows did. It moves by a distance: Safari, which scrolls apart from
    // the page, then keeps what the reader scrolled meanwhile.
    restoreInfiniteViewportSnapshot(snapshot) {
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;
        if (wrapper.scrollLeft !== snapshot.scrollLeft) wrapper.scrollLeft = snapshot.scrollLeft;
        if (snapshot.atTop) {
            if (wrapper.scrollTop !== 0) wrapper.scrollTop = 0;
            this.infiniteLastScrollTop = wrapper.scrollTop;
            return;
        }

        const anchor = Array.from(wrapper.querySelectorAll('tbody tr[data-row-id]'))
            .find(row => row.dataset.rowId === snapshot.rowId);
        if (anchor) {
            const wrapperRect = wrapper.getBoundingClientRect();
            const header = wrapper.querySelector('thead');
            const visibleTop = Math.max(wrapperRect.top, header?.getBoundingClientRect().bottom || wrapperRect.top);
            const moved = anchor.getBoundingClientRect().top - visibleTop - snapshot.rowOffset;
            if (Math.abs(moved) >= 0.5) wrapper.scrollBy(0, moved);
            this.infiniteLastScrollTop = wrapper.scrollTop;
            return;
        }

        const maxScrollTop = Math.max(0, wrapper.scrollHeight - wrapper.clientHeight);
        const scrollTop = Math.min(snapshot.scrollTop, maxScrollTop);
        if (wrapper.scrollTop !== scrollTop) wrapper.scrollTop = scrollTop;
        this.infiniteLastScrollTop = wrapper.scrollTop;
    },


    // Actions & Helpers

    getHxVals() {
        return JSON.stringify(this.getServerParams());
    },

    // Used for Export/Bulk Actions via Form Submit
    getFormData() {
        const fd = new FormData();
        const params = this.getServerParams(); // Get base params

        // Append base params to FormData
        Object.entries(params).forEach(([k, v]) => fd.append(k, v));

        if (this.selectedRows.length > 0)
            fd.append('selected', this.selectedRows.join(','));

        return fd;
    },

    // Polling
    pollingDisabled() { return this.pollInterval === 0; },
    startPolling() {
        if (this.pollingDisabled() || this.isPolling) return;
        this.isPolling = true;
        this.pollTimer = setInterval(() => this.refreshInBackground(), this.pollInterval);
    },
    stopPolling() {
        if (this.pollingDisabled()) return;
        this.isPolling = false;
        if (this.pollTimer) { clearInterval(this.pollTimer); this.pollTimer = null; }
    },
    togglePolling(v) {
        if (this.pollingDisabled()) return;
        v ? this.startPolling() : this.stopPolling();
    },

    setSearch(v) { this.search = v; this.page = 1; },
    setPage(v) { this.page = Math.max(1, v); },
    setPerPage(v) { this.perPage = this.normalisePerPage(v, this.perPage); this.page = 1; },

    // Page keys: the arrows, PageUp/PageDown and Home/End move a paginated
    // table between pages, and scroll an infinite one.
    handlePaginationKeydown(event) {
        if (event.defaultPrevented) return;
        if (event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return;
        if (!['ArrowLeft', 'ArrowRight', 'PageUp', 'PageDown', 'Home', 'End'].includes(event.key)) return;
        if (this.isInfinite && (event.key === 'ArrowLeft' || event.key === 'ArrowRight')) return;
        // Holding PageUp/PageDown keeps an infinite table scrolling; every other
        // key acts once per press.
        if (event.repeat && !(this.isInfinite && (event.key === 'PageUp' || event.key === 'PageDown'))) return;

        const target = event.target;
        if (target?.closest?.('input, textarea, select, [contenteditable="true"]')) return;
        if (this.hasBlockingKeyboardOverlay()) return;

        const targetTable = target?.closest?.('[data-table-root]');
        if (targetTable && targetTable !== this.tableRoot) return;
        if (!targetTable && document.querySelectorAll('[data-table-root]').length !== 1) return;
        if (this.shortcutTakesKey(event)) return;

        if (this.isInfinite) {
            if (this.handleInfiniteScrollKeydown(event)) event.preventDefault();
            return;
        }

        const targetPage = this.paginationKeyTargetPage(event.key);
        if (targetPage === null) return;

        event.preventDefault();
        this.setPage(targetPage);
    },

    // The page a pagination key moves to, or null when the key does nothing
    // here. The rendered paginator carries absolute page numbers; the client
    // page can be stale after the server moved an out-of-range page back.
    paginationKeyTargetPage(key) {
        if (key === 'Home' || key === 'End') {
            const nav = this.tableRoot?.querySelector?.('[data-last-page]');
            const current = Number.parseInt(nav?.dataset?.currentPage, 10);
            const target = key === 'Home' ? 1 : Number.parseInt(nav?.dataset?.lastPage, 10);
            if (!Number.isFinite(current) || !Number.isFinite(target) || target === current) return null;
            return target;
        }

        const direction = key === 'ArrowLeft' || key === 'PageUp' ? -1 : 1;
        const selector = direction < 0 ? '.paginator-btn-prev' : '.paginator-btn-next';
        const button = this.tableRoot?.querySelector?.(selector);
        if (!button || button.disabled) return null;
        const targetPage = Number.parseInt(button.dataset?.page, 10);
        return Number.isFinite(targetPage) ? targetPage : this.page + direction;
    },

    // Scrolls an infinite table for a page key. Returns whether it used the key.
    handleInfiniteScrollKeydown(event) {
        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return false;

        if (event.key === 'Home') {
            if (wrapper.scrollTop <= 0 && this.loadedFromPage <= 1) return false;
            this.scrollInfiniteTableToTop();
            return true;
        }
        if (event.key === 'End') {
            this.scrollInfiniteTableToBottom();
            return true;
        }

        // A page is the visible rows less one, so the last row stays in view.
        const header = wrapper.querySelector?.('thead');
        const headerHeight = header?.getBoundingClientRect?.().height || 0;
        const rowHeight = this.renderedRowElements()[0]?.getBoundingClientRect?.().height || 0;
        const distance = Math.max(rowHeight, wrapper.clientHeight - headerHeight - rowHeight);
        if (distance <= 0) return false;
        wrapper.scrollBy({
            top: event.key === 'PageUp' ? -distance : distance,
            left: 0,
            behavior: event.repeat ? 'auto' : 'smooth',
        });
        return true;
    },

    // Whether a keyboard shortcut on the page (a header action's, or a row
    // action's on the focused row) takes this key.
    shortcutTakesKey(event) {
        const elements = document.querySelectorAll?.('[x-shortcut]') ?? [];
        return Array.from(elements).some(el => shortcutTakesKey(el, event));
    },

    isTableKeyboardEvent(event) {
        if (this.hasBlockingKeyboardOverlay()) return false;

        const target = event.target;
        if (target?.closest?.('input, textarea, select, button, a, [contenteditable="true"], [role="button"], [role="combobox"]')) {
            return false;
        }

        const targetTable = target?.closest?.('[data-table-root]');
        if (targetTable) return targetTable === this.tableRoot;
        return document.querySelectorAll('[data-table-root]').length === 1;
    },

    renderedRowElements() {
        if (!this.tableRoot?.querySelectorAll) return [];
        return Array.from(this.tableRoot.querySelectorAll('tbody tr[data-row-id]'));
    },

    tableSearchInput() {
        return this.tableRoot?.querySelector?.('[data-table-search]') ?? null;
    },

    hasBlockingKeyboardOverlay() {
        return Boolean(document.querySelector?.(
            '#global-modal[aria-hidden="false"], #global-modal.pointer-events-auto, [data-iridium-dialog][open]'
        ));
    },

    setActiveRow(row, keyboard = false) {
        if (!row?.dataset?.rowId) return;
        this.activeRowId = String(row.dataset.rowId);
        this.rowKeyboardNavigationActive = keyboard;
        row.focus?.({ preventScroll: true });
        row.scrollIntoView?.({ block: 'nearest' });
    },

    clearActiveRow() {
        const activeRow = this.renderedRowElements().find(row => this.isKeyboardActiveRow(row));
        this.activeRowId = '';
        this.rowKeyboardNavigationActive = false;
        activeRow?.blur?.();
    },

    activateTableRowFromEvent(event) {
        if (event.target?.closest?.('button, a, input, select, textarea, label, [role="button"], [role="combobox"]')) return;
        this.setActiveRow(event.currentTarget);
    },

    isKeyboardActiveRow(row) {
        return !!this.activeRowId && String(row?.dataset?.rowId) === this.activeRowId;
    },

    handleRowNavigationKeydown(event) {
        if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) return;
        if (event.shiftKey && (event.key.length !== 1 || event.key === ' ')) return;

        if (event.key === 'Escape' && this.rowKeyboardNavigationActive && this.activeRowId) {
            // The key is used: the sidebar doesn't resize for it too.
            event.preventDefault();
            this.clearActiveRow();
            return;
        }

        const searchInput = this.tableSearchInput();
        const searchTarget = searchInput && event.target === searchInput;
        const rows = this.renderedRowElements();
        if (searchTarget && event.key === 'ArrowDown' && rows.length > 0) {
            event.preventDefault();
            const activeRow = rows.find(row => this.isKeyboardActiveRow(row));
            this.setActiveRow(activeRow ?? rows[0], true);
            return;
        }

        if (!this.isTableKeyboardEvent(event)) return;
        // A keyboard shortcut takes its key before type-to-search does.
        if (this.shortcutTakesKey(event)) return;

        if (event.key === 'Backspace' && searchInput) {
            event.preventDefault();
            searchInput.focus?.();
            const value = String(this.search ?? '');
            if (!value) return;
            this.setSearch(value.slice(0, -1));
            return;
        }

        if (event.key.length === 1 && event.key !== ' ' && searchInput) {
            event.preventDefault();
            searchInput.focus?.();
            this.setSearch(`${this.search ?? ''}${event.key}`);
            return;
        }

        if (rows.length === 0) return;
        const currentIndex = rows.findIndex(row => this.isKeyboardActiveRow(row));

        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            const direction = event.key === 'ArrowDown' ? 1 : -1;
            const nextIndex = currentIndex < 0
                ? (direction > 0 ? 0 : rows.length - 1)
                : Math.min(rows.length - 1, Math.max(0, currentIndex + direction));
            event.preventDefault();
            this.setActiveRow(rows[nextIndex], true);
            return;
        }

        if (currentIndex < 0 || event.repeat) return;
        const row = rows[currentIndex];
        if ((event.key === ' ' || event.key === 'Spacebar') && row.hasAttribute('data-row-selectable')) {
            event.preventDefault();
            this.toggleRowSelection(row.dataset.rowId);
            return;
        }

        // A row with a double-click operation marks itself; the request
        // itself sits on a hidden button inside the row, not on the row.
        if (event.key === 'Enter' && row.hasAttribute?.('data-row-double-click')) {
            event.preventDefault();
            this.doubleClickTableRow({
                currentTarget: row,
                target: row,
                preventDefault() {},
                stopPropagation() {},
            });
            return;
        }
        const triggers = row.getAttribute?.('hx-trigger')?.split(/\s+/) ?? [];
        if (event.key === 'Enter' && triggers.includes('row-click')) {
            event.preventDefault();
            row.click();
        }
    },

    setFilter(col, value) {
        value = Array.isArray(value) ? [...value] : value;
        const current = this.filters[col] ?? '';
        const hasValue = Array.isArray(value) ? value.length > 0 : !!value;
        const next = hasValue ? value : '';
        if (fieldValuesEqual(current, next) && this.page === 1) return;

        this.mutateAndRefresh(() => {
            if (!hasValue) {
                const updated = { ...this.filters };
                delete updated[col];
                this.filters = updated;  // reassign to trigger reactivity
            } else {
                this.filters = { ...this.filters, [col]: value };
            }
            this.page = 1;
        });
    },

    copyColumnValue(event) {
        return copyToClipboard(event.currentTarget?.dataset?.copyValue ?? '');
    },

    clearFilter(col) {
        // Non-dismissable filters never clear away to an unfiltered state — they
        // revert to their configured default instead.
        if (this.isFilterRequired(col)) {
            this.setFilter(col, this.requiredFilters[col]);
            return;
        }
        if (this.filters[col] === undefined && this.page === 1) return;
        this.mutateAndRefresh(() => {
            const updated = { ...this.filters };
            delete updated[col];
            this.filters = updated;
            this.page = 1;
        });
        // Tell this table's filter controls (time, select) to clear their state.
        dispatchTableFilterClear(this.feId, col);
    },

    clearAllFilters() {
        this.setSearch("")
        const keys = Object.keys(this.filters);
        const preserved = {};
        keys.forEach(col => {
            if (this.isFilterHiddenFromActive(col)) {
                // Hidden/self-managed filters are left exactly as they are.
                preserved[col] = this.filters[col];
            } else if (this.isFilterRequired(col)) {
                // Required (visible) filters can't be emptied — reset to default.
                preserved[col] = this.requiredFilters[col];
            }
            // Everything else is dropped.
        });
        // Ensure any required filter not currently present is applied at default.
        Object.keys(this.requiredFilters).forEach(col => {
            if (preserved[col] === undefined) preserved[col] = this.requiredFilters[col];
        });
        this.filters = preserved;
        // When sorts are surfaced as active chips, "Clear all" clears them too so
        // every chip in the bar is removed in one action.
        if (this.showSortLabels) this.sorts = {};
        this.page = 1;
        keys.forEach(col => {
            if (this.isFilterRequired(col) || this.isFilterHiddenFromActive(col)) return;
            dispatchTableFilterClear(this.feId, col);
        });
    },
    clearFilters(keys) {
        const updated = { ...this.filters };
        keys.forEach(col => {
            if (this.isFilterRequired(col)) updated[col] = this.requiredFilters[col];
            else delete updated[col];
        });
        this.filters = updated;
        this.page = 1;
        keys.forEach(col => {
            if (this.isFilterRequired(col)) return;
            dispatchTableFilterClear(this.feId, col);
        });
    },
    setSort(col, dir) {
        if (!dir) {
            const updated = { ...this.sorts };
            delete updated[col];
            this.sorts = updated;
        } else if (this.multiSort) {
            this.sorts = { ...this.sorts, [col]: dir };
        } else {
            this.sorts = { [col]: dir };
        }
        this.page = 1;
    },

    removeSort(col) {
        const updated = { ...this.sorts };
        delete updated[col];
        this.sorts = updated;
        this.page = 1;
    },

    clearSorts() {
        this.sorts = {};
        this.page = 1;
    },

    toggleSort(col) {
        const dir = this.sorts[col];
        if (dir === 'asc') {
            this.setSort(col, 'desc');
        } else if (dir === 'desc') {
            this.setSort(col, null);
        } else {
            this.setSort(col, 'asc');
        }
    },
    // Selection Logic
    clearRowIds() { this.rowIds = []; },
    addRowId(id) { if (!this.rowIds.includes(id)) this.rowIds.push(id); },
    normaliseRowIds(ids) {
        return [...new Set((ids || []).filter(id => id !== null && id !== undefined && id !== '').map(String))];
    },
    renderedRowIds() {
        if (!this.tableRoot?.querySelectorAll) return this.normaliseRowIds(this.rowIds);
        return this.normaliseRowIds(
            Array.from(this.tableRoot.querySelectorAll('tr[data-row-id]')).map(row => row.dataset.rowId),
        );
    },
    refreshRowIds() {
        this.rowIds = this.renderedRowIds();
        return this.rowIds;
    },
    replaceSelectedRows(ids) {
        this.selectedRows = this.normaliseRowIds(ids);
        this.syncSelectionControls();
    },
    toggleSelectAllVisibleRows() {
        const visibleRows = this.refreshRowIds();
        if (this.areAllRowsSelected(visibleRows)) this.clearAllVisibleRowSelections(visibleRows);
        else this.replaceSelectedRows([...this.selectedRows, ...visibleRows]);
    },
    isAllVisibleRowsSelected() {
        return this.areAllRowsSelected(this.renderedRowIds());
    },
    areAllRowsSelected(rowIds) {
        return rowIds.length > 0 && rowIds.every(id => this.selectedRows.includes(id));
    },
    isRowSelected(id) { return this.selectedRows.includes(String(id)); },
    selectRow(id) { this.replaceSelectedRows([...this.selectedRows, id]); },
    deselectRow(id) { this.replaceSelectedRows(this.selectedRows.filter(x => x !== String(id))); },
    toggleRowSelection(id) { this.isRowSelected(id) ? this.deselectRow(id) : this.selectRow(id); },
    setRowSelection(id, selected) { selected ? this.selectRow(id) : this.deselectRow(id); },
    clearAllVisibleRowSelections(rowIds = this.renderedRowIds()) {
        const visible = new Set(rowIds);
        this.replaceSelectedRows(this.selectedRows.filter(id => !visible.has(id)));
    },
    clearAllSelections() {
        this.replaceSelectedRows([]);
    },
    syncSelectionControls() {
        this.syncRowSelectionControls();
        this.syncSelectAllControl();
    },
    syncRowSelectionControls() {
        if (!this.tableRoot?.querySelectorAll) return;
        this.tableRoot.querySelectorAll('tr[data-row-id]').forEach(row => {
            const control = row.querySelector?.('[data-table-select-row]');
            if (!control) return;
            control.checked = this.isRowSelected(row.dataset?.rowId);
        });
    },
    syncSelectAllControl() {
        const selectAll = this.tableRoot?.querySelector?.('[data-table-select-all]');
        if (!selectAll) return;
        const visibleRows = this.renderedRowIds();
        const selectedVisibleRows = visibleRows.filter(id => this.selectedRows.includes(id));
        selectAll.checked = visibleRows.length > 0 && selectedVisibleRows.length === visibleRows.length;
        selectAll.indeterminate = selectedVisibleRows.length > 0 && selectedVisibleRows.length < visibleRows.length;
    },
    clearAllSelectionsFromTable() {
        this.clearAllSelections();
        this.updateBrowserURL();
    },
    resetBulkActionSelections() {
        this.clearAllSelectionsFromTable();
    },
    handleBulkActionRequestFinished(event) {
        if (!this.isSuccessfulHtmxRequest(event)) return;
        const bulkActions = event.detail?.ctx?.sourceElement?.closest?.('.ir-table-bulk-actions');
        if (!bulkActions || bulkActions.closest?.('[data-table-root]') !== this.tableRoot) return;
        this.resetBulkActionSelections();
    },
    get hasSelectedRows() { return this.selectedRows.length > 0; },
    get selectedRowCount() { return this.selectedRows.length; },
    // The CSP build can't reach globals such as Object from a view.
    get hasNoColumnWidths() { return Object.keys(this.columnWidths).length === 0; },
    selectedRowCountLabel() {
        return t('ui.table.selected_count', this.selectedRowCount);
    },

    isSuccessfulHtmxRequest(event) {
        const status = event.detail?.ctx?.response?.status || 0;
        return status >= 200 && status < 400;
    },

    // Sort Helpers
    getSortDirection(col) { return this.sorts[col] || null; },
    isSorted(col) { return this.sorts.hasOwnProperty(col); },
    enforceSortMode() {
        if (this.multiSort) return;
        const entries = Object.entries(this.sorts).filter(([, direction]) => !!direction);
        if (entries.length <= 1) return;
        const first = entries[0];
        this.sorts = first ? { [first[0]]: first[1] } : {};
    },
    sortStateForCurrentMode() {
        if (this.multiSort) return this.sorts;
        const first = Object.entries(this.sorts).find(([, direction]) => !!direction);
        return first ? { [first[0]]: first[1] } : {};
    },

    // Loading State
    startLoading() {
        if (this.loadingTimer) clearTimeout(this.loadingTimer);
        this.loadingTimer = setTimeout(() => {
            this.loadingTimer = null;
            this.loading = true;
            this.shouldShowSkeleton = true;
        }, this.loadingDelayMs);
    },
    stopLoading() {
        if (this.loadingTimer) clearTimeout(this.loadingTimer);
        this.loadingTimer = null;
        this.loading = false;
        this.shouldShowSkeleton = false;
    },



    // The ids go as one JSON array value: htmx would join an array with
    // commas, splitting any id that contains one.
    getSelectedRowsJSON() {
        return JSON.stringify({ ids: JSON.stringify(this.selectedRows) });
    },

    // Table helpers
    // Empty string / empty-array filter values mean "no filter". They must
    // never surface in the active-filters bar or get sent to the server.
    isEmptyFilterValue(value) {
        return value === '' || value == null || (Array.isArray(value) && value.length === 0);
    },
    // Removes empty filter values from state. They arrive from the URL, local
    // storage, or an x-model an app puts on a filter (which bypasses
    // setFilter's empty-value handling), so sweep them before anything reads
    // state.
    sweepEmptyFilters() {
        let changed = false;
        for (const [key, value] of Object.entries(this.filters)) {
            if (this.isEmptyFilterValue(value)) {
                delete this.filters[key];
                changed = true;
            }
        }
        if (changed) {
            this._suppressTableRefresh = true;
            this.filters = { ...this.filters };
            this.$nextTick(() => { this._suppressTableRefresh = false; });
        }
        return changed;
    },
    isFilterHiddenFromActive(key) {
        return this.hiddenActiveFilters.includes(key);
    },
    // Keys of filters that ARE surfaced in the active-filters bar (excludes the
    // hidden/self-managed ones like sticky tab filters and any empty values).
    visibleFilterKeys() {
        return Object.keys(this.filters).filter(k => !this.isFilterHiddenFromActive(k))
            .filter(k => !this.isEmptyFilterValue(this.filters[k]));
    },
    hasActiveFilters() {
        return this.visibleFilterKeys().length > 0
            || !!this.search
            || (this.showSortLabels && this.activeSortEntries().length > 0);
    },
    // Active sort chips for the active-filters bar. Each entry carries the
    // readable column label and a direction word so an operator can plainly
    // see the table is sorted.
    activeSortEntries() {
        if (!this.showSortLabels) return [];
        return Object.entries(this.sortStateForCurrentMode())
            .filter(([, dir]) => !!dir)
            .map(([col, dir]) => ({
                col,
                dir,
                label: this.columnLabels[col] || col,
                dirLabel: dir === 'asc' ? t('ui.table.ascending') : t('ui.table.descending'),
            }));
    },
    activeFilterCount() {
        return this.visibleFilterKeys().length;
    },
    // Maps a stored filter value to its display label (falls back to the raw
    // value when the filter has no registered labels).
    filterDisplayValue(key, value) {
        if (typeof value === 'string' && value.startsWith('[')) {
            value = deserializeFieldValue(value, true);
        }
        const labels = this.filterLabels[key];
        if (Array.isArray(value)) {
            return value.map(item => labels?.[item] ?? item).join(', ');
        }
        if (labels && labels[value] !== undefined) return labels[value];
        return value;
    },
    isFilterRequired(key) {
        return Object.prototype.hasOwnProperty.call(this.requiredFilters, key);
    },
    // Returns enriched entries for the active-filters bar. Objects (not tuples)
    // so the CSP-safe template can use member access: entry.key/label/required.
    activeFilterEntries() {
        return Object.entries(this.filters)
            // Filters with their own control (sticky tab filters, etc.) are not
            // shown as chips here, and empty values are not filters.
            .filter(([key]) => !this.isFilterHiddenFromActive(key))
            .filter(([, value]) => !this.isEmptyFilterValue(value))
            .map(([key, value]) => ({
                key,
                name: this.filterNames[key] || key,
                value,
                label: this.filterDisplayValue(key, value),
                required: this.isFilterRequired(key),
                dismissable: !this.isFilterRequired(key),
            }));
    },

    // Column Visibility
    isColumnHidden(key) {
        return this.hiddenColumns.includes(key);
    },
    toggleColumnVisibility(key) {
        if (this.hiddenColumns.includes(key)) {
            this.hiddenColumns = this.hiddenColumns.filter(k => k !== key);
        } else {
            this.hiddenColumns = [...this.hiddenColumns, key];
        }
        // Column visibility is resolved server-side: re-fetch so hidden columns
        // are genuinely removed from the rendered table (not just CSS-hidden).
        this.updateAndRefresh();
    },
    isColumnVisibilityDefault() {
        const current = [...this.hiddenColumns].sort();
        const defaults = [...this.defaultHiddenColumns].sort();
        return current.length === defaults.length && current.every((key, index) => key === defaults[index]);
    },
    resetColumnVisibility() {
        if (this.isColumnVisibilityDefault()) return;
        this.hiddenColumns = [...this.defaultHiddenColumns];
        this.updateAndRefresh();
    },

    // Column Reordering (server-side via Alpine sort) //

    // Called by x-sort after the user drags a column header. Alpine has already
    // reordered the <th> elements in the DOM, so we read the new order off them
    // and re-fetch — the server renders columns in this order (col_order).
    handleColumnSort() {
        const root = document.getElementById('table-content-' + this.feId);
        if (!root) return;
        const ths = Array.from(root.querySelectorAll('thead th[data-col-key]'));
        this.columnOrder = ths.map(th => th.dataset.colKey).filter(Boolean);
        this.updateAndRefresh();
    },
    resetColumnOrder() {
        if (this.columnOrder.length === 0) return;
        this.columnOrder = [];
        this.updateAndRefresh();
    },

    // Column Resizing (client-side width + URL persistence) //

    // At rest the browser lays the table out: a data column has no width of
    // its own and the columns share the table's width by content. Script sets
    // a width in two cases only:
    //   - a column the user resized keeps that width (columnWidths);
    //   - across a refresh every data column is held at the width it had, so
    //     the new rows don't shift the columns. The hold is dropped when the
    //     table's own width changes or the user resizes a column, because the
    //     columns nobody resized take up the difference.

    startColumnResize(event) {
        const handle = event.currentTarget;
        const key = handle.dataset.colKey;
        const th = handle.closest('th');
        if (!th || !key) return;
        if (event.button !== undefined && event.button !== 0) return;
        event.preventDefault();
        event.stopPropagation();

        const root = document.getElementById('table-content-' + this.feId);
        if (!root) return;

        const startX = event.clientX;
        const start = th.getBoundingClientRect();
        const drag = { startWidth: start.width, startRight: start.right, width: start.width, delta: 0 };
        const pointerId = event.pointerId;
        const previousCursor = document.body.style.cursor;
        const previousUserSelect = document.body.style.userSelect;
        document.body.style.cursor = 'col-resize';
        document.body.style.userSelect = 'none';

        let moved = false;
        const onMove = (e) => {
            if (pointerId !== undefined && e.pointerId !== pointerId) return;
            if (!moved) {
                moved = true;
                this.releaseHeldColumnWidths(root);
            }
            this.columnWidths[key] = this.resizeColumnToPointer(key, th, root, drag, e.clientX - startX);
        };
        let finished = false;
        const finish = () => {
            if (finished) return;
            finished = true;
            document.removeEventListener('pointermove', onMove);
            document.removeEventListener('pointerup', onUp);
            document.removeEventListener('pointercancel', onUp);
            window.removeEventListener('blur', finish);
            document.body.style.cursor = previousCursor;
            document.body.style.userSelect = previousUserSelect;
            // Persist resized widths to the URL (no server round-trip needed).
            this.updateBrowserURL();
        };
        const onUp = (e) => {
            if (pointerId !== undefined && e.pointerId !== pointerId) return;
            finish();
        };
        document.addEventListener('pointermove', onMove);
        document.addEventListener('pointerup', onUp);
        document.addEventListener('pointercancel', onUp);
        window.addEventListener('blur', finish);
    },

    // Gives a dragged column the width that keeps its divider under the
    // pointer, and returns it. The columns nobody resized take up every
    // change, and those to the left move the dragged column's own left edge
    // as they do, so the pointer's travel alone would leave the divider
    // behind. The width is corrected against where the divider landed.
    resizeColumnToPointer(key, th, root, drag, delta) {
        const plain = drag.startWidth + delta;
        // The pointer's travel bounds the correction, so a divider that cannot
        // follow (a table scrolled sideways slides instead of shrinking) never
        // runs the width away.
        const furthest = drag.startWidth + 3 * delta;
        const fit = width => Math.max(
            48,
            Math.round(Math.min(Math.max(width, Math.min(plain, furthest)), Math.max(plain, furthest))),
        );

        let width = fit(drag.width + (delta - drag.delta));
        this.applyColumnWidth(key, width, root);
        if (this.dividerFollowsPointer(th, root)) {
            const targetRight = drag.startRight + delta;
            // How far the divider moves for each pixel of width; the columns
            // to the left take the rest. Measured from the first correction.
            let travel = 1;
            let right = th.getBoundingClientRect().right;
            for (let pass = 0; pass < 4; pass++) {
                const gap = targetRight - right;
                if (!Number.isFinite(gap) || Math.abs(gap) < 0.5) break;
                const corrected = fit(width + gap / travel);
                if (corrected === width) break;
                this.applyColumnWidth(key, corrected, root);
                const landed = th.getBoundingClientRect().right;
                const measured = (landed - right) / (corrected - width);
                if (measured >= 0.25 && measured <= 1) travel = measured;
                right = landed;
                width = corrected;
            }
        }
        drag.width = width;
        drag.delta = delta;
        return width;
    },

    // The divider sits on a column's right edge. It follows the pointer only
    // where widening the column moves that edge: in a left-to-right table
    // that is not scrolled sideways.
    dividerFollowsPointer(th, root) {
        if (typeof getComputedStyle !== 'function') return false;
        if (getComputedStyle(th).direction === 'rtl') return false;
        const wrapper = root.querySelector('.ir-table-scroll-wrapper');
        return !wrapper || !wrapper.scrollLeft;
    },

    // Re-applies stored column widths to the header cells. Called on init and
    // after every table-content swap (outerMorph re-renders the <th> elements).
    applyColumnWidths() {
        const root = document.getElementById('table-content-' + this.feId);
        if (!root) return;
        this._columnPadding = {};
        const headers = Array.from(root.querySelectorAll('thead th[data-col-key]'));
        headers.forEach(th => {
            const key = th.dataset.colKey;
            const maxWidth = parseInt(th.dataset.maxTextWidth || '0');
            if (maxWidth > 0) {
                this.columnCells(root, key).forEach(cell => {
                    cell.style.maxWidth = maxWidth + 'px';
                    cell.style.setProperty('--ir-column-max-width', maxWidth + 'px');
                    if (cell.tagName !== 'TH') cell.dataset.columnCropped = 'true';
                });
            }
        });

        headers.forEach(th => {
            const key = th.dataset.colKey;
            const width = this.columnWidths[key];
            if (width) this.applyColumnWidth(key, width, root);
        });
    },

    columnCells(root, key) {
        return Array.from(root.querySelectorAll(':is(th, td)[data-col-key]'))
            .filter(cell => cell.dataset.colKey === key);
    },

    columnDefinition(root, key) {
        return Array.from(root.querySelectorAll('colgroup col[data-col-key]'))
            .find(col => col.dataset.colKey === key) || null;
    },

    freezeLiveColumnLayout() {
        const root = document.getElementById('table-content-' + this.feId);
        this.holdColumnWidths(root);
    },

    captureTableLayout() {
        if (typeof document === 'undefined') return null;

        const root = document.getElementById('table-content-' + this.feId);
        const held = this.holdColumnWidths(root);
        if (!held) return null;

        return {
            tableWidth: held.tableWidth,
            columns: Array.from(held.widths, ([key, width]) => ({ key, width })),
        };
    },

    // Gives the table about to be swapped in the layout captured before the
    // request, so it arrives with its columns where they were. htmx has
    // parsed the response by the time it announces the swap, so the layout
    // goes on the parsed content; the response text is no longer read.
    applyPendingTableLayoutToSwap(tasks, generation) {
        const snapshot = this.pendingTableLayout;
        if (!snapshot || snapshot.generation !== generation || !Array.isArray(tasks)) return;

        const contentId = `table-content-${this.feId}`;
        let root = null;
        for (const task of tasks) {
            root = Array.from(task?.fragment?.querySelectorAll?.('[id]') || [])
                .find(element => element.id === contentId);
            if (root) break;
        }
        const table = root?.querySelector('table.ir-table');
        if (!table) return;

        const columns = Array.from(table.querySelectorAll('colgroup > col[data-col-key]'));
        const snapshotWidths = new Map(snapshot.columns.map(column => [column.key, column.width]));
        const sameShape = columns.length === snapshotWidths.size
            && columns.every(column => snapshotWidths.has(column.dataset.colKey));
        if (!sameShape) return;

        columns.forEach(column => {
            column.style.width = snapshotWidths.get(column.dataset.colKey) + 'px';
        });
        table.style.minWidth = snapshot.tableWidth + 'px';
    },

    // Holds every data column at the width it has now, so rows that arrive
    // with other content don't shift the columns. The table keeps at least
    // its width (a table wider than its wrapper stays that wide), but is
    // never given a width: it still follows its wrapper.
    holdColumnWidths(root) {
        if (!root) return null;
        const table = root.querySelector('table.ir-table');
        if (!table) return null;
        const headers = Array.from(table.querySelectorAll('thead tr > th[data-col-key]'));
        const columns = Array.from(table.querySelectorAll('colgroup > col[data-col-key]'));
        if (headers.length === 0 || headers.length !== columns.length) return null;

        const columnsByKey = new Map(columns.map(column => [column.dataset.colKey, column]));
        const widths = new Map();
        headers.forEach(header => {
            const width = header.getBoundingClientRect().width;
            if (!columnsByKey.has(header.dataset.colKey) || !Number.isFinite(width) || width <= 0) return;
            widths.set(header.dataset.colKey, width);
        });
        if (widths.size !== headers.length) return null;
        // Measure before writing: a width set on one column moves the others.
        const tableWidth = table.getBoundingClientRect().width;
        widths.forEach((width, key) => {
            columnsByKey.get(key).style.width = width + 'px';
        });
        table.style.minWidth = tableWidth + 'px';
        return { table, tableWidth, widths };
    },

    // Drops a hold, so the browser shares the table's width again. Columns
    // the user resized keep their widths.
    releaseHeldColumnWidths(existingRoot = null) {
        this.pendingTableLayout = null;
        const root = existingRoot || document.getElementById('table-content-' + this.feId);
        const table = root?.querySelector('table.ir-table');
        if (!table) return;
        table.style.minWidth = '';
        table.querySelectorAll('colgroup > col[data-col-key]').forEach(column => {
            if (!this.columnWidths[column.dataset.colKey]) column.style.width = '';
        });
    },

    // Called when the table's own width changes: widths held for the old
    // width would leave a gap in a wider table and scroll a narrower one.
    handleTableWidthChange(width) {
        const previous = this._observedTableWidth;
        this._observedTableWidth = width;
        if (previous === null || Math.abs(width - previous) < 1) return;
        this.releaseHeldColumnWidths();
    },

    applyColumnWidth(key, width, existingRoot = null) {
        const root = existingRoot || document.getElementById('table-content-' + this.feId);
        if (!root) return;
        const column = this.columnDefinition(root, key);
        if (!column) return;

        column.style.width = width + 'px';
        this.columnCells(root, key).forEach(cell => {
            cell.style.setProperty('--ir-column-width', width + 'px');
            // The cell's padding is part of the column's width, so the content
            // has that much less room.
            const contentWidth = Math.max(0, width - this.columnCellPadding(key, cell));
            cell.style.setProperty('--ir-column-content-width', contentWidth + 'px');
            cell.dataset.columnResized = 'true';
            if (cell.tagName !== 'TH') cell.dataset.columnCropped = 'true';
        });
    },

    // The horizontal padding and border of a column's header or body cells,
    // measured once per render: a drag applies a width on every pointer move.
    columnCellPadding(key, cell) {
        if (typeof getComputedStyle !== 'function') return 0;
        const cacheKey = cell.tagName + ':' + key;
        const cached = this._columnPadding[cacheKey];
        if (cached !== undefined) return cached;
        const style = getComputedStyle(cell);
        const padding = ['paddingLeft', 'paddingRight', 'borderLeftWidth', 'borderRightWidth']
            .reduce((total, property) => total + (parseFloat(style[property]) || 0), 0);
        this._columnPadding[cacheKey] = padding;
        return padding;
    },

    clearRenderedColumnWidths(root) {
        if (!root) return;
        const table = root.querySelector('table.ir-table');
        if (table) table.style.minWidth = '';
        root.querySelectorAll('colgroup > col').forEach(column => {
            column.style.width = '';
        });
        root.querySelectorAll(':is(th, td)[data-col-key]').forEach(cell => {
            cell.style.removeProperty('--ir-column-width');
            cell.style.removeProperty('--ir-column-content-width');
            delete cell.dataset.columnResized;
            if (!cell.dataset.maxTextWidth) delete cell.dataset.columnCropped;
        });
    },

    resetColumnWidth(key) {
        if (!Object.prototype.hasOwnProperty.call(this.columnWidths, key)) return;
        const { [key]: _, ...remainingWidths } = this.columnWidths;
        this.columnWidths = remainingWidths;
        const root = document.getElementById('table-content-' + this.feId);
        this.clearRenderedColumnWidths(root);
        this.updateBrowserURL();
        this.$nextTick(() => this.applyColumnWidths());
    },

    resetAllColumnWidths() {
        if (Object.keys(this.columnWidths).length === 0) return;
        this.columnWidths = {};
        const root = document.getElementById('table-content-' + this.feId);
        this.clearRenderedColumnWidths(root);
        this.updateBrowserURL();
        this.$nextTick(() => this.applyColumnWidths());
    },

    infiniteScrollStyle() {
        if (!this.isInfinite || !this.infiniteTableHeight) return {};
        return { height: `${this.infiniteTableHeight}px` };
    },

    updateInfiniteTableHeight() {
        if (!this.isInfinite || this.infiniteTableUserHeight || this.infiniteTableHeight !== null || this.infiniteTableHeightMeasurementPending) return;

        // Alpine's $nextTick waits for a timer, so the browser would paint
        // every server-rendered row before the height applied. A microtask
        // measures once Alpine has initialised the rows, before that paint.
        this.infiniteTableHeightMeasurementPending = true;
        queueMicrotask(() => this.measureInfiniteTableHeight(true));
    },

    measureInfiniteTableHeight(canWaitForLayout) {
        this.infiniteTableHeightMeasurementPending = false;
        if (this.infiniteTableHeight !== null) return;
        const wrapper = this.$refs?.tableScrollWrapper;
        if (!wrapper) return;

        // A table still hidden (x-cloak) has no rows to measure yet.
        if (canWaitForLayout && wrapper.getClientRects().length === 0) {
            this.infiniteTableHeightMeasurementPending = true;
            this.$nextTick(() => this.measureInfiniteTableHeight(false));
            return;
        }

        const header = wrapper.querySelector('thead');
        const rows = Array.from(wrapper.querySelectorAll('tbody tr[data-row-id]'));
        const emptyRow = wrapper.querySelector('.ir-table-empty-row');
        const headerHeight = header?.getBoundingClientRect().height || 40;
        // A table wider than its wrapper scrolls sideways, and the scrollbar
        // can take its height from the rows.
        const scrollbarHeight = wrapper.offsetHeight - wrapper.clientHeight;

        if (emptyRow && rows.length === 0) {
            this.infiniteTableHeight = Math.ceil(headerHeight + emptyRow.getBoundingClientRect().height + scrollbarHeight);
            return;
        }

        // Size from one page; the server renders extra pages below it so
        // the next-page trigger starts outside the prefetch range. Each row
        // is measured: they differ in height when only some have a button.
        const shownRows = rows.slice(0, Math.max(1, Math.min(this.perPage || 1, this.infiniteTableMaxInitialRows)));
        const rowsHeight = shownRows.reduce((total, row) => total + row.getBoundingClientRect().height, 0)
            || shownRows.length * 44;
        const nextHeight = headerHeight + rowsHeight + scrollbarHeight + 2;

        this.infiniteTableHeight = Math.ceil(Math.max(96, nextHeight));
    },

    startInfiniteTableResize(event) {
        if (!this.isInfinite) return;

        const wrapper = this.$refs.tableScrollWrapper;
        if (!wrapper) return;

        const startY = event.clientY;
        const startHeight = this.infiniteTableHeight || wrapper.getBoundingClientRect().height;
        const minHeight = 96;
        const maxHeight = Math.max(minHeight, Math.floor(window.innerHeight * 0.85));
        this.infiniteTableUserHeight = true;

        const onMove = (e) => {
            const nextHeight = Math.min(maxHeight, Math.max(minHeight, startHeight + (e.clientY - startY)));
            this.infiniteTableHeight = Math.round(nextHeight);
        };
        const onUp = () => {
            document.removeEventListener('pointermove', onMove);
            document.removeEventListener('pointerup', onUp);
            document.removeEventListener('pointercancel', onUp);
            this.persistStateToLocalStorage();
        };

        document.addEventListener('pointermove', onMove);
        document.addEventListener('pointerup', onUp);
        document.addEventListener('pointercancel', onUp);
    },

    // TABLE ROW //


    // Infinite Row
    initInfiniteRow(el, rowId, nextPage, infiniteUrl) {
        this.addRowId(rowId);

        if (!infiniteUrl) return;

        const observerGeneration = this.infiniteObserverGeneration;
        const observer = new IntersectionObserver((entries) => {
            entries.forEach(entry => {
                if (entry.isIntersecting) {
                    if (observerGeneration !== this.infiniteObserverGeneration) return;
                    // Scrolling up, a forward load would trim the rows the user is
                    // heading for and the upper boundary would load them straight
                    // back, again and again. At page 1 it is safe only while the
                    // window still has room.
                    if (
                        this.infiniteScrollDirection === 'previous' &&
                        (this.loadedFromPage > 1 || this.infiniteWindowFull())
                    ) return;
                    if (this.tableReloadInFlight || this.infiniteRequestInFlight || this.backgroundRefreshInFlight) {
                        this.infiniteObservationQueued = true;
                        return;
                    }
                    observer.disconnect();
                    const idx = this._infiniteObservers.indexOf(observer);
                    if (idx > -1) this._infiniteObservers.splice(idx, 1);
                    // Mark this row so syncRows won't re-observe it after append
                    el.setAttribute('data-infinite-triggered', 'true');
                    this.startLoading();
                    this.infiniteRequestInFlight = true;
                    const generation = this.nextTableRequestGeneration();
                    const params = this.getServerParams();
                    params.page = nextPage;
                    params.request_generation = generation;
                    const url = infiniteUrl + '?' + new URLSearchParams(params).toString();
                    this._managedTableSettleTarget = el;
                    htmx.ajax('GET', url, {
                        target: el,
                        source: el,
                        swap: 'afterend',
                        push: 'false',
                    })
                        .then(() => {
                            this.clearInfiniteRetry();
                            // Register the observer for the newly-appended trigger row
                            // (if any) so that subsequent pages also load correctly.
                            this.$nextTick(() => {
                                this.trimInfiniteWindow('start');
                                this.stopLoading();
                                this.infiniteRequestInFlight = false;
                                this.infiniteObservationQueued = false;
                                this.rearmInfinitePreviousBoundary();
                                this.reconcileTable();
                                if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                            });
                        })
                        .catch(() => {
                            this._managedTableSettleTarget = null;
                            this.stopLoading();
                            this.infiniteRequestInFlight = false;
                            this.scheduleInfiniteRetry(el, 'data-infinite-triggered');
                            this.resumeQueuedInfiniteObservation();
                            if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                        });
                }
            });
        }, {
            root: this.$refs.tableScrollWrapper || null,
            rootMargin: `0px 0px ${this.infinitePrefetchPx}px 0px`,
            threshold: 0,
        });

        this._infiniteObservers.push(observer);
        observer.observe(el);
    },

    initInfinitePreviousRow(el, previousPage, infiniteUrl) {
        if (!infiniteUrl || previousPage < 1) return;

        const observerGeneration = this.infiniteObserverGeneration;
        const observer = new IntersectionObserver((entries) => {
            entries.forEach(entry => {
                if (!entry.isIntersecting || observerGeneration !== this.infiniteObserverGeneration) return;
                if (this.infiniteScrollDirection !== 'previous') return;
                if (this.tableReloadInFlight || this.infiniteRequestInFlight || this.backgroundRefreshInFlight) {
                    this.infiniteObservationQueued = true;
                    return;
                }

                observer.disconnect();
                const idx = this._infiniteObservers.indexOf(observer);
                if (idx > -1) this._infiniteObservers.splice(idx, 1);
                el.setAttribute('data-infinite-previous-triggered', 'true');
                this.pendingInfinitePreviousViewport = this.captureInfiniteViewport({ preserveTop: true });
                const generation = this.nextTableRequestGeneration();
                const params = this.getServerParams();
                params.page = previousPage;
                params.request_generation = generation;
                params.infinite_direction = 'previous';
                const url = infiniteUrl + '?' + new URLSearchParams(params).toString();
                const valueSource = this.tableRoot.querySelector('[data-infinite-trigger]') || el;
                this.startLoading();
                this.infiniteRequestInFlight = true;

                this._managedTableSettleTarget = el;
                htmx.ajax('GET', url, {
                    target: el,
                    source: valueSource,
                    swap: 'beforebegin',
                    push: 'false',
                })
                    .then(() => {
                        this.clearInfiniteRetry();
                        this.$nextTick(() => {
                            const viewport = this.pendingInfinitePreviousViewport;
                            this.pendingInfinitePreviousViewport = null;
                            if (viewport) this.restoreInfiniteViewportSnapshot(viewport);
                            this.trimInfiniteWindow('end');
                            this.rearmInfiniteNextBoundary();
                            this.stopLoading();
                            this.infiniteRequestInFlight = false;
                            this.infiniteObservationQueued = false;
                            this.reconcileTable();
                            if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                        });
                    })
                    .catch(() => {
                        this._managedTableSettleTarget = null;
                        this.pendingInfinitePreviousViewport = null;
                        this.stopLoading();
                        this.infiniteRequestInFlight = false;
                        this.scheduleInfiniteRetry(el, 'data-infinite-previous-triggered');
                        this.resumeQueuedInfiniteObservation();
                        if (!this.resumeQueuedTableReload()) this.resumeQueuedBackgroundRefresh();
                    });
            });
        }, {
            root: this.$refs.tableScrollWrapper || null,
            rootMargin: `${this.infinitePrefetchPx}px 0px 0px 0px`,
            threshold: 0,
        });

        this._infiniteObservers.push(observer);
        observer.observe(el);
    },

    rearmInfiniteNextBoundary() {
        const pageWindow = this.infinitePageWindow();
        const rows = this.infiniteRows().filter(row =>
            Number.parseInt(row.dataset.infinitePage, 10) === pageWindow.through
        );
        const boundary = rows[rows.length - 1];
        if (!boundary) return;

        // A live refresh renders several pages in one response, so only its
        // final row starts as a forward sentinel. Rebuild the sentinel when a
        // newer page is trimmed while the user scrolls backwards.
        boundary.setAttribute('data-infinite-trigger', '');
        boundary.dataset.nextPage = String(pageWindow.through + 1);
        boundary.dataset.infiniteUrl = this.basePath + 'table/row';
        boundary.removeAttribute('data-infinite-triggered');
    },

    rearmInfinitePreviousBoundary() {
        const firstRow = this.infiniteRows()[0];
        if (!firstRow || this.loadedFromPage <= 1) return;
        firstRow.removeAttribute('data-infinite-previous-triggered');
    },

    // clickTableRow fires the row-click event that htmx listens on to perform
    // the row's click operation (navigation, etc.).
    clickTableRow(event) {
        if (this.suppressNextRowClick) {
            this.suppressNextRowClick = false;
            event.preventDefault();
            event.stopImmediatePropagation();
            return;
        }
        if (event.shiftKey) {
            event.preventDefault();
            event.stopImmediatePropagation();
            return;
        }

        const row = event.currentTarget;
        if (row?.hasAttribute?.('data-row-double-click')) {
            this.queueRowClick(row);
            return;
        }
        this.dispatchRowEvent(row, 'row-click', '[data-row-click-target]');
    },

    rowEventTargetsControl(event) {
        return event.target?.closest?.('button,a,input,select,textarea,label,[role="button"],[role="combobox"],.ir-table-row-actions-cell,.ir-table-row-checkbox-cell,.ir-table-row-grouped-actions-cell');
    },

    clearPendingRowSelection() {
        if (this.pendingRowSelection?.timer) clearTimeout(this.pendingRowSelection.timer);
        this.pendingRowSelection = null;
        this.rowSelectionToken++;
    },

    clearPendingRowClick() {
        if (this.pendingRowClick?.timer) clearTimeout(this.pendingRowClick.timer);
        this.pendingRowClick = null;
        this.rowClickToken++;
    },

    isCurrentTableRow(row, rowId = null) {
        if (!row) return true;
        if (row.isConnected === false) return false;
        if (!this.tableRoot?.contains) return true;
        if (!this.tableRoot.contains(row)) return false;
        return rowId === null || String(row.dataset?.rowId ?? '') === String(rowId);
    },

    dispatchRowEvent(row, eventName, targetSelector) {
        const target = row?.querySelector?.(targetSelector) ?? row;
        target?.dispatchEvent?.(new Event(eventName, { bubbles: true }));
    },

    queueRowClick(row) {
        const pending = this.pendingRowClick;
        if (pending) {
            clearTimeout(pending.timer);
            if (pending.row !== row) {
                this.dispatchRowEvent(pending.row, 'row-click', '[data-row-click-target]');
            }
        }

        const token = ++this.rowClickToken;
        const click = { row, token, timer: null };
        click.timer = setTimeout(() => {
            if (this.pendingRowClick?.token !== token) return;
            this.pendingRowClick = null;
            if (!this.isCurrentTableRow(row, row.dataset?.rowId)) return;
            this.dispatchRowEvent(row, 'row-click', '[data-row-click-target]');
        }, this.rowDoubleClickDelayMs);
        this.pendingRowClick = click;
    },

    queueRowSelection(id, row = null) {
        const rowId = String(id);
        const pending = this.pendingRowSelection;

        if (pending?.rowId === rowId) {
            this.clearPendingRowSelection();
            return;
        }

        if (pending) {
            this.clearPendingRowSelection();
            if (this.isCurrentTableRow(pending.row, pending.rowId)) this.toggleRowSelection(pending.rowId);
        }

        const token = ++this.rowSelectionToken;
        const selection = { rowId, row, token, timer: null };
        selection.timer = setTimeout(() => {
            if (this.pendingRowSelection?.token !== token) return;
            this.pendingRowSelection = null;
            if (!this.isCurrentTableRow(selection.row, rowId)) return;
            this.toggleRowSelection(rowId);
        }, this.rowDoubleClickDelayMs);
        this.pendingRowSelection = selection;
    },

    // A row with double-click behaviour must wait before committing a single-click selection.
    selectTableRow(event) {
        if (this.suppressNextRowClick) {
            this.suppressNextRowClick = false;
            event.preventDefault();
            event.stopImmediatePropagation();
            return;
        }
        if (event.shiftKey || this.rowEventTargetsControl(event)) return;

        const row = event.currentTarget;
        const rowId = row?.dataset?.rowId;
        if (!rowId) return;

        if (!row.hasAttribute?.('data-row-double-click')) {
            this.toggleRowSelection(rowId);
            return;
        }
        this.queueRowSelection(rowId, row);
    },

    doubleClickTableRow(event) {
        if (event.shiftKey || this.rowEventTargetsControl(event)) return;

        const row = event.currentTarget;
        const rowId = row?.dataset?.rowId;
        if (!rowId) return;

        this.clearPendingRowClick();
        this.clearPendingRowSelection();
        event.preventDefault();
        event.stopPropagation();
        this.dispatchRowEvent(row, 'row-double-click', '[data-row-double-click-target]');
    },

    clearFilterFromEvent(event) {
        const key = event.currentTarget.dataset.filterKey;
        if (!key) return;
        // Required filters are non-dismissable — clicking their chip does nothing.
        if (this.isFilterRequired(key)) return;
        this.clearFilter(key);
    },

    // Removes a single column sort from its active-sort chip.
    removeSortFromEvent(event) {
        const col = event.currentTarget.dataset.sortRemoveCol;
        if (col) this.removeSort(col);
    },

    clearSearch() {
        this.setSearch('');
    },

    handleSelectableRowMouseDown(event) {
        if (event.button !== 0) return;
        if (!this.dragSelectRows && !event.shiftKey) return;
        if (this.rowEventTargetsControl(event)) return;

        event.preventDefault();
        event.stopPropagation();

        const rowId = event.currentTarget.dataset.rowId;
        if (rowId) this.startDrag(rowId);
    },
    handleDragEnterEvent(event) {
        const rowId = event.currentTarget.dataset.rowId;
        if (rowId) this.handleDragEnter(rowId);
    },
    handleDragEnter(id) {
        if (!this.isDragging || this.dragSelectionVisitedRows.includes(id)) return;
        this.dragSelectionVisitedRows.push(id);
        this.setRowSelection(id, this.dragSelectionTarget);
    },
    startDrag(id) {
        this.isDragging = true;
        this.suppressNextRowClick = true;
        this.dragSelectionTarget = !this.isRowSelected(id);
        this.dragSelectionVisitedRows = [id];
        document.body.style.userSelect = 'none';
        this.setRowSelection(id, this.dragSelectionTarget);

        const stop = () => {
            document.removeEventListener('mouseup', stop);
            this.stopDrag();
        };
        document.addEventListener('mouseup', stop);
    },
    stopDrag() {
        this.isDragging = false;
        this.dragSelectionVisitedRows = [];
        document.body.style.userSelect = '';
    },


    reconcileTable() {
        this.syncRows();
        this.applyColumnWidths();
        this.updateInfiniteTableHeight();
        this.updateInfiniteScrollTopVisibility();
    },

    // scan DOM for all rows and register them (replaces per-row x-init)
    syncRows() {
        // Disconnect all stale infinite scroll observers before re-registering
        this.disconnectInfiniteObservers();
        this.refreshRowIds();
        if (this.activeRowId && !this.rowIds.includes(this.activeRowId)) {
            this.activeRowId = '';
            this.rowKeyboardNavigationActive = false;
        }
        // HTMX replaces row inputs during pagination, so restore them from the
        // canonical selection state after every table reconciliation.
        this.syncSelectionControls();

        if (this.isInfinite) {
            this.syncInfinitePageState();
            if (this.infiniteLastScrollTop === null) {
                this.infiniteLastScrollTop = this.$refs.tableScrollWrapper?.scrollTop ?? 0;
            }
        }

        // Init infinite scroll triggers - skip rows already triggered to avoid re-fetching
        this.tableRoot.querySelectorAll('[data-infinite-trigger]:not([data-infinite-triggered])').forEach(el => {
            const rowId = el.dataset.rowId;
            const nextPage = parseInt(el.dataset.nextPage) || 1;
            const infiniteUrl = el.dataset.infiniteUrl || '';
            this.initInfiniteRow(el, rowId, nextPage, infiniteUrl);
        });

        if (this.isInfinite && this.loadedFromPage > 1) {
            const firstRow = this.infiniteRows()[0];
            if (firstRow && !firstRow.hasAttribute('data-infinite-previous-triggered')) {
                this.initInfinitePreviousRow(firstRow, this.loadedFromPage - 1, this.basePath + 'table/row');
            }
        }
    },
});
