import { deserializeFieldValue, fieldValuesEqual, readFieldValuePayload, serializeFieldValue } from '../utils/field_values.js';
import { formatCount, loadDatePickerLocale, t } from '../utils/i18n.js';
import { copyToClipboard } from '../utils/clipboard.js';
import { dispatchTableFilterClear } from '../utils/table_filter_events.js';
import { isApplePlatform, shortcutTakesKey } from '../utils/shortcut.js';
import { tableStateKey } from '../utils/table_state.js';
import { checkHeldHeight, holdHeight, releaseHeight } from '../utils/held_height.js';
import { keepInPlace, releaseRoom } from '../utils/keep_in_place.js';
import { restoreInlineEdit } from '../utils/inline_edit.js';
import { sendsToSignIn } from '../utils/request_errors.js';
import { createPageHeights, rowSpaceScale, steadyRowSpace, tallestRowSpace } from '../utils/row_spaces.js';
import { motionMode } from '../utils/motion.js';

// The class, and its animation, of a row a live update added (iridium.css).
const ADDED_ROW_CLASS = 'ir-table-row-added';

// withAMPM writes each time in text, 14:30 or 14:30:15, as a picker's clock
// with AM and PM shows it: 2:30 PM.
function withAMPM(text, [am, pm]) {
    return String(text).replace(/\b([01]\d|2[0-3]):([0-5]\d(?::[0-5]\d)?)\b/g,
        (_, hour, rest) => `${hour % 12 || 12}:${rest} ${hour < 12 ? am : pm}`);
}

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

// What a control in a table's content is called across a reload: its
// data-focus-key (the pager's buttons and pages), or else its id.
function tableFocusKey(element) {
    const keyed = element.closest?.('[data-focus-key]');
    if (keyed) return keyed.dataset.focusKey;
    return element.id ? '#' + element.id : null;
}

// Where the caret was in a text control, to put it back after a reload.
function textSelection(element) {
    try {
        if (typeof element.selectionStart === 'number') return { start: element.selectionStart, end: element.selectionEnd };
    } catch { /* inputs without a caret throw */ }
    return {};
}

// The control in a table's new content that takes focus: the one with the same
// key, or, for a pager button that is gone or disabled (the number of the page
// it opened, or Next on the last page), the current page, or else another of
// the pager's buttons: a narrow pager hides its page numbers.
function tableFocusTarget(content, key) {
    if (!content) return null;
    const found = key.startsWith('#')
        ? content.querySelector('#' + CSS.escape(key.slice(1)))
        : content.querySelector(`[data-focus-key="${CSS.escape(key)}"]`);
    if (canTakeFocus(found)) return found;
    if (!key.startsWith('page-')) return null;
    const current = content.querySelector('[data-focus-key][aria-current="page"]');
    if (canTakeFocus(current)) return current;
    return [...content.querySelectorAll('[data-focus-key^="page-"]')].find(canTakeFocus) || null;
}

// The checkboxes that select rows use Space and Enter only. Any other key
// pressed on one, as after a click on it, is the table's.
function leavesKeyToTable(event) {
    return event.key !== ' ' && event.key !== 'Enter'
        && event.target?.matches?.('[data-table-select-row], [data-table-select-all]') === true;
}

// focus() does nothing to a disabled or hidden element.
function canTakeFocus(element) {
    if (!element || element.disabled) return false;
    if (typeof element.checkVisibility === 'function') return element.checkVisibility();
    return element.getClientRects().length > 0;
}

export default () => ({
    // State
    selectedRows: [],
    // totalRecords: the number of rows in the table's whole result, as last
    // rendered. selectionLimit: the most of them a bulk action takes.
    totalRecords: 0,
    selectionLimit: Infinity,
    // selectAllRequest: the "Select all" that waits for its answer, and
    // matchingRows: the rows the last one found (knownMatchingRows).
    selectAllRequest: null,
    matchingRows: null,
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
    // perPageSizes: the page sizes the table offers.
    perPageSizes: [],
    hiddenColumns: [],
    defaultHiddenColumns: [],
    allToggleableColumnKeys: [],
    // filterLabels: { [filterKey]: { [storedValue]: displayLabel } } — lets the
    // active-filters bar show the chosen label instead of the raw value.
    filterLabels: {},
    // ampmFilters: [filterKey] - time filters whose box shows AM and PM, while
    // their values have the time as 14:30. ampm names the halves of the day.
    ampmFilters: [],
    ampm: ['AM', 'PM'],
    // filterNames: { [filterKey]: label } names each active-filter chip.
    filterNames: {},
    // requiredFilters: { [filterKey]: defaultValue } — non-dismissable filters.
    // Clearing one re-applies its default rather than removing it.
    requiredFilters: {},
    // disabledFilters: the filters the server keeps to their defaults. Nothing
    // in the browser changes them: a chip would show a filter that isn't applied.
    disabledFilters: [],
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
    // sortableColumns: [colKey] — the columns a saved state may sort by.
    sortableColumns: [],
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
    // An infinite table keeps at most this many pages, and no more rows than
    // one response may hold, since a live refresh renders them all.
    infiniteWindowMaxPages: 10,
    infiniteWindowMaxRows: 500,
    infinitePrefetchPx: 320,
    // How long after the last scroll the reader counts as stopped.
    infiniteRestMs: 150,
    loadedFromPage: 1,
    loadedThroughPage: 1,
    infiniteRequestInFlight: false,
    // The rows of an infinite table's scroll area (initInfiniteRows).
    _infiniteRows: null,
    backgroundRefreshInFlight: false,
    backgroundRefreshQueued: false,
    backgroundRefreshTimer: null,
    // A refresh that failed is tried again (retryBackgroundRefresh).
    backgroundRefreshFailed: false,
    backgroundRefreshRetries: 0,
    backgroundRefreshRetryTimer: null,
    tableReloadQueued: false,
    tableReloadInFlight: false,
    tableRequestGeneration: 0,
    latestAppliedTableGeneration: 0,
    rejectedTableGenerations: {},
    lastLiveRefreshAt: 0,
    liveRefreshThrottleMs: 400,
    // The wait before a request that failed is tried again doubles each time,
    // from the first of these to the second.
    retryBaseDelayMs: 1000,
    retryMaxDelayMs: 30000,
    liveUpdatesEnabled: true,
    liveUpdatePending: false,
    liveUpdatePulse: false,
    liveUpdatePulseTimer: null,
    // The rows a live refresh asks for again, by id, and the pages an infinite
    // table had loaded when it was sent.
    pendingLiveSelectionRowIds: null,
    pendingLivePages: null,
    // The rows a live update added, by id, with when it added them. They are
    // highlighted for addedRowHighlightMs, as long as their fade in
    // iridium.css.
    addedRowHighlightMs: 1500,
    _addedRows: null,
    _addedRowsTimer: null,
    _configObserver: null,
    _windowListeners: [],
    _rootListeners: [],
    _suppressTableRefresh: false,
    // The server state the last state change asked for (see updateAndRefresh).
    _refreshedStateKey: null,
    // The state the table's content was rendered for, which a reload that
    // fails goes back to (restoreShownState), and whether the reload in flight
    // failed.
    _shownState: null,
    _tableReloadFailed: false,
    _managedTableSettleTarget: null,
    pendingTableLayout: null,
    // The control that had focus when a reload began (releaseTableFocus).
    pendingTableFocus: null,
    // How far the table was scrolled sideways before a reload's swap.
    pendingScrollLeft: 0,
    _widthObserver: null,
    _observedTableWidth: null,
    _columnPadding: {},

    init() {
        this.pinMethodsToTable();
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
                this.selectionLimit = config.selectionLimit ?? this.selectionLimit;
                this.allToggleableColumnKeys = config.allToggleableColKeys ?? [];
                this.defaultHiddenColumns = [...(config.defaultHiddenColKeys ?? [])];
                this.hiddenColumns = [...this.defaultHiddenColumns];
                this.filterLabels = config.filterLabels ?? {};
                this.ampmFilters = config.ampmFilters ?? [];
                this.filterNames = config.filterNames ?? {};
                this.requiredFilters = config.requiredFilters ?? {};
                this.disabledFilters = config.disabledFilters ?? [];
                this.defaultFilters = config.defaultFilters ?? {};
                this.hiddenActiveFilters = config.hiddenActiveFilters ?? [];
                this.showSortLabels = config.showSortLabels ?? true;
                this.multiSort = config.multiSort ?? true;
                this.livePulse = !config.hideLivePulse;
                this.columnLabels = config.columnLabels ?? {};
                this.sortableColumns = Array.isArray(config.sortableColumns)
                    ? config.sortableColumns
                    : Object.keys(this.columnLabels);
                this.filterKeys = config.filterKeys ?? [];
                this.modalFilterKeys = config.modalFilterKeys ?? [];
                this.persistLocal = config.persistLocal ?? false;
                this.defaultPerPage = this.normalisePerPage(config.defaultPerPage, 10);
                this.perPageSizes = config.perPageSizes ?? [];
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
        if (this.ampmFilters.length > 0) {
            loadDatePickerLocale().then(({ amPM }) => { this.ampm = amPM ?? this.ampm; });
        }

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
        // A state restored from storage that the server didn't render is shown
        // only once its reload is answered.
        this._shownState = restoredLocalState && this.serverStateKey() !== renderedQuery ? null : this.tableStateSnapshot();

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
        this.addWindowListener('htmx:after:request', event => this.handleSignInAnswer(event));
        // The content region is replaced by normal table refreshes. Keep these
        // listeners on the table root so they survive every content swap.
        this.addRootListener('htmx:before:request', event => this.handleTableBeforeRequest(event));
        this.addRootListener('htmx:after:request', event => this.takeMatchingRows(event));
        this.addRootListener('htmx:before:swap', event => this.handleTableBeforeSwap(event));
        this.addRootListener('htmx:after:swap', event => this.handleTableAfterSwap(event));
        this.addRootListener('htmx:response:error', event => this.handleTableResponseError(event));
        this.addRootListener('htmx:response:error', event => this.noteRefreshError(event));
        this.addRootListener('htmx:error', event => this.noteRefreshError(event));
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
        const ctx = event.detail?.ctx;
        if (this.isTableReloadTrigger(ctx?.sourceElement || event.detail?.elt)) this.startLoading();
        const request = this.infiniteRowsState()?.request;
        if (request && ctx && !request.ctx && ctx.sourceElement === request.source) {
            this.makeInfiniteRequestCancellable(request, ctx);
        }
    },

    handleTableAfterSwap(event) {
        const target = event.detail?.ctx?.target || event.detail?.target;
        if (target?.id === `table-content-${this.feId}`) {
            this.stopLoading();
            this.applyColumnWidths();
            this.pendingTableLayout = null;
            this.restoreTableFocus();
            // The reader's sort, filter, search or page brought these rows.
            this.forgetAddedRows();
        }
        if (target?.id === `table-body-${this.feId}`) {
            // Only a live refresh notes the rows it started from.
            const previousRows = this.pendingLiveSelectionRowIds;
            const previousPages = this.pendingLivePages;
            this.reconcileLiveSelection();
            if (previousRows !== null) this.highlightAddedRows(previousRows, previousPages);
        }
    },

    handleTableBeforeSwap(event) {
        const ctx = event.detail?.ctx;
        // A table swap invalidates delayed row clicks. The old row may be gone
        // before the timer fires, so it must not be allowed to change selection
        // in the new table.
        this.clearPendingRowSelection();
        this.clearPendingRowClick();

        // The reader can scroll on while rows or a live refresh are on their
        // way. Note their place again just before the swap, so the table
        // doesn't go back to where it was when it sent the request.
        const infiniteState = this.infiniteRowsState();
        if (infiniteState && this.isManagedTableTarget(ctx?.target)) {
            const request = infiniteState.request;
            if (request && ctx?.sourceElement === request.source) {
                if (!request.cancelled && this.infiniteRowsMoved(infiniteState, request, event.detail)) {
                    request.outcome = 'moved';
                }
                if (request.cancelled || request.outcome === 'moved') {
                    event.preventDefault();
                    return;
                }
            }
            this.readInfiniteTotal(infiniteState, ctx);
            this.noteInfinitePlace(infiniteState);
        }

        const rawGeneration = ctx?.response?.headers.get('X-Iridium-Table-Generation');
        const generation = Number.parseInt(rawGeneration, 10);
        if (!Number.isFinite(generation) || generation < 1) {
            this.releaseTableFocus(ctx?.target);
            this.noteSidewaysScroll(ctx?.target);
            return;
        }

        if (generation < this.tableRequestGeneration) {
            event.preventDefault();
            this.rejectedTableGenerations[generation] = true;
            return;
        }
        this.latestAppliedTableGeneration = Math.max(this.latestAppliedTableGeneration, generation);

        if (ctx?.target?.id === `table-content-${this.feId}`) {
            this.applyPendingTableLayoutToSwap(event.detail?.tasks, generation);
        }
        this.releaseTableFocus(ctx?.target);
        this.noteSidewaysScroll(ctx?.target);
    },

    // A reload replaces the table's content, and with it the pager button the
    // reader pressed: focus fell to the page's body, and removing the focused
    // element made the browser restyle the page with both tables in it. The
    // control lets go of focus before the swap, and its counterpart in the new
    // content takes it after (restoreTableFocus).
    releaseTableFocus(target) {
        if (typeof target === 'string') target = document.querySelector(target);
        if (target?.id !== `table-content-${this.feId}`) return;
        const active = document.activeElement;
        if (!active || active === document.body || !target.contains(active)) return;
        this.pendingTableFocus = { key: tableFocusKey(active), ...textSelection(active) };
        active.blur();
    },

    restoreTableFocus() {
        const pending = this.pendingTableFocus;
        this.pendingTableFocus = null;
        if (!pending?.key) return;
        const next = tableFocusTarget(document.getElementById(`table-content-${this.feId}`), pending.key);
        if (!next) return;
        next.focus({ preventScroll: true });
        if (pending.start != null) {
            try { next.setSelectionRange(pending.start, pending.end); } catch { /* not a text control */ }
        }
    },

    // A reload replaces the element that scrolls the table sideways, so a
    // reader who sorted by a column on the right was taken back to the first
    // one. The new element starts where the old one was.
    noteSidewaysScroll(target) {
        if (typeof target === 'string') target = document.querySelector(target);
        if (target?.id !== `table-content-${this.feId}`) return;
        this.pendingScrollLeft = target.querySelector('.ir-table-scroll-wrapper')?.scrollLeft || 0;
    },

    restoreSidewaysScroll() {
        const left = this.pendingScrollLeft;
        this.pendingScrollLeft = 0;
        if (!left) return;
        const wrapper = document.getElementById(`table-content-${this.feId}`)?.querySelector('.ir-table-scroll-wrapper');
        if (wrapper) wrapper.scrollLeft = left;
    },

    handleTableAfterSettle(event) {
        // Before the browser paints the new content.
        this.restoreSidewaysScroll();
        if (this.consumeManagedTableSettle(event.target)) {
            // Rows that loaded, and a live refresh, put the reader back in the
            // task that swapped them in. A tick later the browser could have
            // painted them, or moved on with the reader's scrolling, which
            // putting them back would undo.
            const state = this.infiniteRowsState();
            const request = state?.request;
            if (request && event.target === request.target) {
                this.settleInfiniteRows(state, request);
            } else if (state) {
                // A live refresh brought every row again.
                state.moved = false;
                this.reconcileTable();
                this.trimInfiniteWindow(state);
                this.placeInfiniteRows({ exact: !this.infiniteInteracting(state) });
            }
            return;
        }
        this.syncRuntimeConfigFromDOM();
        this.$nextTick(() => this.reconcileTable());
    },

    handleTableResponseError(event) {
        const source = event.detail?.ctx?.sourceElement || event.detail?.elt;
        if (!this.isTableReloadTrigger(source)) return;
        if (source?.id === `table-content-${this.feId}`) this._tableReloadFailed = true;
        this.stopLoading();
        this.pendingTableLayout = null;
        this.finishBackgroundRefresh();
    },

    // An answer that asks to sign in is no error to htmx, but nothing was loaded
    // or saved. When the page stays, for its unsaved edits (noteAnswer in
    // notifications.js), the table goes back to what it shows, as after an error.
    handleSignInAnswer(event) {
        if (!event.defaultPrevented || !sendsToSignIn(event.detail?.ctx)) return;
        if (!this.tableRoot?.contains?.(event.target)) return;
        this.handleTableResponseError(event);
        restoreInlineEdit(event);
    },

    tableStateSnapshot() {
        const { search, page, perPage, filters, sorts, hiddenColumns, columnOrder } = this;
        return JSON.parse(JSON.stringify({ search, page, perPage, filters, sorts, hiddenColumns, columnOrder }));
    },

    // A reload the server refused, or that failed, leaves the content as it
    // was, so the table's state goes back to the state the content was
    // rendered for: the address then says what is shown, and the same change
    // can be made again. Text the reader is typing in the search box stays
    // theirs; only the failed state is forgotten, so their next change is sent.
    restoreShownState() {
        const shown = this._shownState;
        const searchInput = this.tableSearchInput();
        if (!shown || (searchInput && document.activeElement === searchInput)) {
            this._refreshedStateKey = null;
            return;
        }
        this._suppressTableRefresh = true;
        const state = JSON.parse(JSON.stringify(shown));
        this.search = state.search;
        this.page = state.page;
        this.perPage = state.perPage;
        this.filters = state.filters;
        this.sorts = state.sorts;
        this.hiddenColumns = state.hiddenColumns;
        this.columnOrder = state.columnOrder;
        this._refreshedStateKey = this.serverStateKey();
        this.updateBrowserURL();
        this.$nextTick(() => { this._suppressTableRefresh = false; });
    },

    // Whether the table's own request swaps this element. A refresh names it by
    // a selector, an infinite table's rows by the element they load into.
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
        releaseRoom(this.tableRoot);
        this.selectAllRequest = null;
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
        this.forgetRefreshFailures();
        if (this.loadingTimer) window.clearTimeout(this.loadingTimer);
        if (this.liveUpdatePulseTimer) window.clearTimeout(this.liveUpdatePulseTimer);
        this.forgetAddedRows();
        this.clearPendingRowSelection();
        this.clearPendingRowClick();
        this._configObserver?.disconnect();
        this._configObserver = null;
        this._widthObserver?.disconnect();
        this._widthObserver = null;
        this._managedTableSettleTarget = null;
        this.pendingTableLayout = null;
        this.pendingLiveSelectionRowIds = null;
        this.teardownInfiniteRows();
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
            // The defaults the filters and the hidden columns were chosen
            // against, so a restore can tell the user's choices from the
            // table's defaults.
            defaultFilters: this.defaultFilters,
            defaultHiddenColumns: this.defaultHiddenColumns,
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
            // The server shows its default in place of a size the table doesn't
            // offer, such as one saved before the app dropped it.
            const perPage = this.normalisePerPage(state.perPage, this.defaultPerPage);
            this.perPage = this.perPageSizes.includes(perPage) ? perPage : this.defaultPerPage;
            // Empty-string / empty-array filter values are "no filter" and are
            // never restored (a prior session's stray blank text filter would
            // otherwise re-surface as a blank chip on every load).
            const cleanFilters = value => cleanMap(value, allowedFilters, item =>
                (typeof item === 'string' && item !== '')
                || (Array.isArray(item) && item.length > 0 && item.every(part => typeof part === 'string' && part !== '')));
            const filters = cleanFilters(state.filters);
            // A filter the user left as the table set it follows the table's
            // default now, which init gives it: "today" is another day by then.
            // In a state saved without its defaults, so does every filter that
            // has one.
            const savedFilterDefaults = state.defaultFilters ? cleanFilters(state.defaultFilters) : null;
            Object.entries(filters).forEach(([key, value]) => {
                const untouched = savedFilterDefaults
                    ? fieldValuesEqual(value, savedFilterDefaults[key])
                    : Object.hasOwn(this.defaultFilters, key);
                if (untouched) delete filters[key];
            });
            // The server applies only the values a select or tab filter
            // offers (filterLabels lists them), so a value saved before the
            // app dropped it would show a chip over rows it doesn't filter.
            Object.entries(filters).forEach(([key, value]) => {
                const offered = this.filterLabels[key];
                if (!offered) return;
                const kept = (Array.isArray(value) ? value : [value]).filter(item => Object.hasOwn(offered, item));
                if (kept.length === 0) delete filters[key];
                else filters[key] = Array.isArray(value) ? kept : kept[0];
            });
            // The server keeps a disabled filter to its own value, so the one
            // the page was rendered with stays.
            this.disabledFilters.forEach(key => {
                if (Object.hasOwn(this.filters, key)) filters[key] = this.filters[key];
                else delete filters[key];
            });
            this.filters = filters;
            // The server sorts only by sortable columns, so a saved sort on any
            // other (one that was sortable once, say) would show a chip for a
            // sort that isn't applied.
            this.sorts = cleanMap(state.sorts, new Set(this.sortableColumns), value => value === 'asc' || value === 'desc');
            this.enforceSortMode();
            // A column the user showed or hid against the defaults of the time
            // keeps that choice. Any other follows the table's default now, so
            // a column added since, or one whose default changed, shows as the
            // app sets it. A state saved without its defaults keeps the columns
            // it hid and hides those the table hides by default.
            const savedHidden = new Set(cleanColumns(state.hiddenColumns));
            const savedDefaults = Array.isArray(state.defaultHiddenColumns)
                ? new Set(cleanColumns(state.defaultHiddenColumns))
                : null;
            this.hiddenColumns = this.allToggleableColumnKeys.filter(key => {
                const hiddenByDefault = this.defaultHiddenColumns.includes(key);
                if (!savedDefaults) return savedHidden.has(key) || hiddenByDefault;
                return savedHidden.has(key) === savedDefaults.has(key) ? hiddenByDefault : savedHidden.has(key);
            });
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

    // A component inside the table, such as a select filter, calls the table's
    // methods from its own expressions, where `this` puts that component's
    // state in front of the table's: a select's search box stood in for the
    // table's search. The methods run on the table's own state instead.
    pinMethodsToTable() {
        const own = this.$el?._x_dataStack?.[0];
        if (!own) return;
        const table = this;
        for (const key of Object.keys(own)) {
            if (key === 'init' || key === 'destroy') continue;
            const method = Object.getOwnPropertyDescriptor(own, key)?.value;
            if (typeof method === 'function') own[key] = (...args) => method.apply(table, args);
        }
    },

    updateAndRefresh() {
        // A change can reach here twice: from the code that made it, and from
        // the watcher on the state it changed, which Alpine runs a few
        // microtasks later. A select's change comes from a nextTick callback,
        // so the hold mutateAndRefresh puts on the watchers was lifted by then.
        // The second call finds nothing new to fetch.
        const stateKey = this.serverStateKey();
        if (stateKey === this._refreshedStateKey) return;
        this._refreshedStateKey = stateKey;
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
        this.backgroundRefreshInFlight = false;
        this.backgroundRefreshQueued = false;
        this.tableReloadQueued = false;
        this.tableReloadInFlight = false;
        if (this.backgroundRefreshTimer) window.clearTimeout(this.backgroundRefreshTimer);
        this.backgroundRefreshTimer = null;
        this.forgetRefreshFailures();
        // A table that is no longer infinite has no rows to keep; one that
        // became infinite starts its own with its scroll area.
        if (!nextInfinite) this.teardownInfiniteRows();
        this.loadedFromPage = 1;
        this.loadedThroughPage = 1;
        this.infiniteRequestInFlight = false;
        this._managedTableSettleTarget = null;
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

        // Keep the columns the user chose so a reload or a shared link shows
        // them. An empty list is a choice too (a column hidden by default was
        // shown), which the server reads as every column shown; columns as the
        // table sets them by default are left out, so its defaults apply.
        if (!this.isColumnVisibilityDefault())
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
        // Sent when the columns differ from the table's defaults, even empty
        // (every column shown), so the server keeps the user's choice rather
        // than the defaults. Columns as the table sets them by default are left
        // out, so a state the server stores follows the table's defaults later.
        if (!this.isColumnVisibilityDefault()) p.hidden_cols = this.hiddenColumns.join(',');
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
            // The reload replaces the rows, so rows still on their way are
            // no longer needed.
            this.cancelInfiniteRequest(this.infiniteRowsState());
            return;
        }
        if (!preserveViewport) this.tableReloadInFlight = true;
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
            const requested = liveRefresh ? null : this.tableStateSnapshot();
            if (!liveRefresh) this._tableReloadFailed = false;
            if (liveRefresh) {
                this.pendingTableLayout = null;
                this.pendingLiveSelectionRowIds = this.renderedRowIds();
                this.freezeLiveColumnLayout();
                values.live_refresh = 'true';
                if (this.isInfinite) {
                    const pages = this.infiniteRefreshPages();
                    values.loaded_from_page = pages.from;
                    values.loaded_through_page = pages.through;
                }
            } else {
                const layout = this.captureTableLayout();
                this.pendingTableLayout = layout ? { ...layout, generation } : null;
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
                // An answer that wasn't swapped in, such as an error, has no
                // settle to wait for.
                const settled = this._managedTableSettleTarget !== target;
                if (!settled) this._managedTableSettleTarget = null;
                const rejected = this.consumeRejectedTableGeneration(generation);
                if (rejected) {
                    if (liveRefresh) this.pendingLiveSelectionRowIds = null;
                    if (liveRefresh) this.finishBackgroundRefresh();
                    if (!liveRefresh) {
                        this.tableReloadInFlight = false;
                        this.resumeAfterTableReload();
                    }
                    return;
                }
                const failed = !liveRefresh && this._tableReloadFailed;
                this.$nextTick(() => {
                    this.reconcileTable();
                    if (!liveRefresh) {
                        checkHeldHeight(this.tableRoot);
                        this.tableReloadInFlight = false;
                        if (!failed) {
                            this._shownState = requested;
                            this.forgetRefreshFailures();
                        } else if (!this.tableReloadQueued) this.restoreShownState();
                        this.resumeAfterTableReload();
                    }
                });
                if (liveRefresh && this.pendingLiveSelectionRowIds !== null) {
                    this.pendingLiveSelectionRowIds = null;
                }
                if (liveRefresh && settled) {
                    this.forgetRefreshFailures();
                    this.flashLiveUpdateIndicator();
                }
                if (liveRefresh) this.finishBackgroundRefresh();
            }).catch(() => {
                this._managedTableSettleTarget = null;
                this.stopLoading();
                if (this.pendingTableLayout?.generation === generation) this.pendingTableLayout = null;
                if (liveRefresh) this.pendingLiveSelectionRowIds = null;
                this.finishBackgroundRefresh();
                if (!liveRefresh) {
                    checkHeldHeight(this.tableRoot);
                    this.tableReloadInFlight = false;
                    if (!this.tableReloadQueued) this.restoreShownState();
                    this.resumeAfterTableReload();
                }
                if (liveRefresh || this.isInfinite) this.$nextTick(() => this.reconcileTable());
            });
        });
    },

    refreshInBackground() {
        // While the rows have moved, the reader waits for the ones they scroll
        // into, so this refresh waits for nothing.
        const moved = Boolean(this.infiniteRowsState()?.moved);
        if (!this.liveUpdatesEnabled && !moved) {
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
        if (this.liveRefreshWaitsForReader()) {
            this.backgroundRefreshQueued = true;
            return;
        }

        // Less than none has passed once the computer's clock was set back.
        const elapsed = Date.now() - this.lastLiveRefreshAt;
        const wait = moved || elapsed < 0 ? 0 : Math.max(0, this.liveRefreshThrottleMs - elapsed);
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
        this.backgroundRefreshFailed = false;
        this.lastLiveRefreshAt = Date.now();
        this.triggerTableUpdate({ preserveViewport: true });
    },

    // An error that may pass, such as a server that is restarting, a lost
    // connection or too many requests. The reader hears of the first one only.
    noteRefreshError(event) {
        const ctx = event.detail?.ctx;
        if (!this.backgroundRefreshInFlight || ctx?.target?.id !== `table-body-${this.feId}`) return;
        const status = ctx.response?.status ?? 0;
        this.backgroundRefreshFailed = status === 0 || status === 408 || status === 429 || status >= 500;
        if (this.backgroundRefreshRetries > 0) event.stopPropagation();
    },

    // Until a refresh that failed has gone through, the rows on screen are
    // old. It is tried again after a wait, or as soon as another update asks
    // for one.
    retryBackgroundRefresh() {
        this.backgroundRefreshRetries++;
        if (this.backgroundRefreshRetryTimer) window.clearTimeout(this.backgroundRefreshRetryTimer);
        this.backgroundRefreshRetryTimer = window.setTimeout(() => {
            this.backgroundRefreshRetryTimer = null;
            this.refreshInBackground();
        }, this.retryDelay(this.backgroundRefreshRetries));
    },

    forgetRefreshFailures() {
        if (this.backgroundRefreshRetryTimer) window.clearTimeout(this.backgroundRefreshRetryTimer);
        this.backgroundRefreshRetryTimer = null;
        this.backgroundRefreshRetries = 0;
        this.backgroundRefreshFailed = false;
    },

    // The wait before a request that failed this many times is tried again.
    retryDelay(failures) {
        return Math.min(this.retryMaxDelayMs, this.retryBaseDelayMs * (2 ** (failures - 1)));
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
        this.leaveOutOfSelectAll([...invalidated]);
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

    // detail.table names the one table meant; without it, every table on the
    // page refreshes.
    handleRefreshTable(event) {
        if (event?.detail?.table && event.detail.table !== this.feId) return;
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

    // Added rows //
    //
    // A live update highlights the rows it adds for a moment, so the reader
    // sees why the rows below them moved. The class's animation fades a row
    // from a tint to its own background, so its size never changes
    // (iridium.css). Rows the reader brings by scrolling, sorting, filtering,
    // searching or paging are not added. Nor is a row that comes in below
    // every row shown before: it moved none of them, and it may only have
    // moved up from the next page, as when a row above it is deleted. Nor are
    // the rows of a page an infinite table hadn't loaded.
    //
    // The morph gives every row the class the server rendered, and can give
    // an element another row. After each live update, the rows still fading
    // get the class again, each from where its fade had got to.

    highlightAddedRows(previousRowIds, previousPages = null) {
        // The highlight is a fade, so with motion turned down or off there
        // is none.
        if (motionMode() !== 'full') {
            this.forgetAddedRows();
            return;
        }
        const now = performance.now();
        const shown = new Set(previousRowIds);
        const added = new Map();
        const rows = this.renderedRowElements();
        let movedRows = false;
        for (let index = rows.length - 1; index >= 0; index--) {
            const id = rows[index].dataset?.rowId;
            const wasShown = shown.has(id);
            movedRows ||= wasShown;
            if (!wasShown && !movedRows) continue;
            const page = Number.parseInt(rows[index].dataset?.infinitePage, 10);
            if (previousPages && (page < previousPages.from || page > previousPages.through)) continue;
            const since = wasShown ? this._addedRows?.get(id) : now;
            if (since !== undefined && now - since < this.addedRowHighlightMs) added.set(id, since);
        }

        if (this._addedRowsTimer) window.clearTimeout(this._addedRowsTimer);
        this._addedRowsTimer = null;
        this._addedRows = added.size > 0 ? added : null;
        const fading = rows.filter(row => added.has(row.dataset?.rowId));
        this.removeAddedRowClass(rows);
        if (fading.length === 0) return;

        // A class taken off and put back in one go would leave the element's
        // animation where it was, so the browser notes it gone first.
        fading.forEach(row => row.getAnimations?.());
        fading.forEach(row => row.classList?.add(ADDED_ROW_CLASS));
        fading.forEach(row => {
            const elapsed = now - added.get(row.dataset.rowId);
            row.getAnimations?.().forEach(animation => {
                if (animation.animationName === ADDED_ROW_CLASS) animation.currentTime = elapsed;
            });
        });
        const ends = Math.max(...added.values()) + this.addedRowHighlightMs;
        this._addedRowsTimer = window.setTimeout(() => this.forgetAddedRows(), ends - now);
    },

    forgetAddedRows() {
        if (this._addedRowsTimer) window.clearTimeout(this._addedRowsTimer);
        this._addedRowsTimer = null;
        if (!this._addedRows) return;
        this._addedRows = null;
        this.removeAddedRowClass(this.renderedRowElements());
    },

    // Removing a class the row doesn't have would still write its class
    // attribute, which every mutation observer hears about.
    removeAddedRowClass(rows) {
        rows.forEach(row => {
            if (row.classList?.contains(ADDED_ROW_CLASS)) row.classList.remove(ADDED_ROW_CLASS);
        });
    },

    finishBackgroundRefresh() {
        if (!this.backgroundRefreshInFlight) return;
        this.backgroundRefreshInFlight = false;
        if (this.backgroundRefreshFailed) this.retryBackgroundRefresh();
        if (this.resumeQueuedTableReload()) return;
        // Another refresh waits for a reader who is scrolling: the rows they
        // need go first.
        if (!this.backgroundRefreshQueued || this.liveRefreshWaitsForReader()) {
            this.loadInfiniteRows();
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

    // What waited for a reload goes once it is over: another reload, or else
    // a live refresh and the rows an infinite table shows beyond those that
    // came with the reload.
    resumeAfterTableReload() {
        if (this.resumeQueuedTableReload()) return;
        this.resumeQueuedBackgroundRefresh();
        this.loadInfiniteRows();
    },

    // Infinite Scroll //
    //
    // An infinite table keeps a window of pages loaded. A space above the
    // loaded rows and one below stand in for the rest, so the scrollbar covers
    // every row of the result: a page the reader has seen keeps its measured
    // height, and one not seen yet is as tall as its rows at the average
    // measured height (utils/row_spaces.js). Rows next to the window load as
    // the reader nears them. After a jump, such as a drag of the scrollbar,
    // the rows where the reader stops load in one request. Whatever loads,
    // is dropped or is refreshed, the row the reader is looking at stays put.

    // The state of the current scroll area. It is frozen, so Alpine keeps the
    // elements, observers and timers in it as they are.
    infiniteRowsState() {
        return this._infiniteRows?.state ?? null;
    },

    // Starts the rows of a scroll area: on the first render, and again on
    // each reload, which replaces the scroll area.
    initInfiniteRows(wrapper) {
        this.teardownInfiniteRows();
        if (!wrapper) return;

        const state = {
            wrapper,
            heights: createPageHeights(),
            // Where the reader is: { kind: 'top' }, { kind: 'end' }, or
            // { kind: 'row', rows, page, fraction }: the rows in view with
            // their distance from its top, and the place in the result there.
            place: null,
            // 'top' or 'end' while Home or End scrolls there smoothly, and
            // the scroll position it heads for.
            heading: null,
            headingTarget: null,
            lastScrollTop: wrapper.scrollTop,
            scrolledAt: 0,
            mouseDown: false,
            touching: false,
            restTimer: null,
            settleTimer: null,
            settleFrom: null,
            request: null,
            retryTimer: null,
            retries: 0,
            failed: null,
            // Rows were added or removed above those the reader scrolls into,
            // so these can't be added to the loaded rows: a refresh brings all
            // of them.
            moved: false,
            width: null,
            observer: null,
            cleanup: [],
            placed: false,
            // The space heights last set, and the length of the spaces and
            // rows together, which stays the same while the reader scrolls.
            above: 0,
            below: 0,
            length: null,
        };
        this._infiniteRows = Object.freeze({ state });
        this.setInfiniteTotal(state, this.renderedInfiniteTotal(wrapper));

        const listen = (target, name, handler) => {
            target.addEventListener(name, handler, { passive: true });
            state.cleanup.push(() => target.removeEventListener(name, handler, { passive: true }));
        };
        const pressMouse = event => {
            if (event.pointerType === 'touch') return;
            state.mouseDown = true;
            state.heading = null;
        };
        const releaseMouse = event => {
            if (event.pointerType === 'touch' || !state.mouseDown) return;
            if (event.type === 'pointermove' && event.buttons !== 0) return;
            state.mouseDown = false;
            this.scheduleInfiniteRest(state);
        };
        const touch = event => {
            const touching = (event.touches?.length ?? 0) > 0;
            if (touching) state.heading = null;
            const released = state.touching && !touching;
            state.touching = touching;
            if (released) this.scheduleInfiniteRest(state);
        };
        listen(wrapper, 'pointerdown', pressMouse);
        listen(window, 'pointerup', releaseMouse);
        listen(window, 'pointercancel', releaseMouse);
        // A drag of the scrollbar can end without a pointerup.
        listen(window, 'pointermove', releaseMouse);
        listen(wrapper, 'touchstart', touch);
        listen(window, 'touchend', touch);
        listen(window, 'touchcancel', touch);
        listen(wrapper, 'wheel', () => { state.heading = null; });

        // The first callback comes before the first paint, once the scroll
        // area has its size; later ones follow a new size, or rows that grew
        // or shrank after they arrived.
        if (typeof ResizeObserver !== 'undefined') {
            state.observer = new ResizeObserver(() => this.handleInfiniteResize(state));
            state.observer.observe(wrapper, { box: 'border-box' });
            const { body } = this.infiniteRowParts(state);
            if (body) state.observer.observe(body);
        }

        // A link to a later page opens at its first row.
        const rows = this.infiniteRowElements(state);
        const firstPage = Number.parseInt(rows[0]?.dataset.infinitePage, 10);
        state.place = firstPage > 1
            ? { kind: 'row', rows: [{ row: rows[0], id: rows[0].dataset.rowId, offset: 0, prevId: null, nextId: rows[1]?.dataset.rowId ?? null }], page: firstPage, fraction: 0 }
            : { kind: 'top' };
    },

    teardownInfiniteRows() {
        const state = this.infiniteRowsState();
        if (!state) return;
        this._infiniteRows = null;
        state.cleanup.forEach(remove => remove());
        state.cleanup = [];
        state.observer?.disconnect();
        state.observer = null;
        [state.restTimer, state.settleTimer, state.retryTimer].forEach(timer => {
            if (timer) window.clearTimeout(timer);
        });
        this.cancelInfiniteRequest(state);
    },

    renderedInfiniteTotal(wrapper) {
        const total = Number.parseInt(wrapper?.closest?.('[data-total-records]')?.dataset.totalRecords, 10);
        return Number.isFinite(total) && total > 0 ? total : 0;
    },

    // The number of rows in the result, which every response that loads rows
    // carries: it can change between requests.
    setInfiniteTotal(state, total) {
        state.heights.configure({ total, perPage: this.perPage });
        const content = state.wrapper.closest?.('[data-total-records]');
        if (content && content.dataset.totalRecords !== String(total)) content.dataset.totalRecords = String(total);
        const table = state.wrapper.querySelector?.('table.ir-table');
        if (table && table.getAttribute('aria-rowcount') !== String(total + 1)) {
            table.setAttribute('aria-rowcount', String(total + 1));
        }
    },

    readInfiniteTotal(state, ctx) {
        const total = Number.parseInt(ctx?.response?.headers?.get?.('X-Iridium-Table-Total'), 10);
        if (Number.isFinite(total) && total >= 0) this.setInfiniteTotal(state, total);
    },

    infiniteRowParts(state) {
        const table = state.wrapper.querySelector?.('table.ir-table');
        return {
            table,
            header: table?.querySelector('thead') ?? null,
            above: table?.querySelector('tbody[data-row-space="above"]') ?? null,
            body: table?.querySelector('tbody.ir-table-body') ?? null,
            below: table?.querySelector('tbody[data-row-space="below"]') ?? null,
        };
    },

    infiniteRowElements(state) {
        const { body } = this.infiniteRowParts(state);
        if (!body) return [];
        return Array.from(body.children).filter(row =>
            row.hasAttribute?.('data-row-id') && row.hasAttribute('data-infinite-page'));
    },

    // The loaded rows by page, in order: [{ page, first, last, count }].
    infinitePageGroups(rows) {
        const groups = [];
        rows.forEach(row => {
            const page = Number.parseInt(row.dataset.infinitePage, 10);
            if (!Number.isFinite(page) || page < 1) return;
            const group = groups[groups.length - 1];
            if (group?.page === page) {
                group.last = row;
                group.count++;
            } else {
                groups.push({ page, first: row, last: row, count: 1 });
            }
        });
        return groups;
    },

    infiniteRows() {
        const state = this.infiniteRowsState();
        if (state) return this.infiniteRowElements(state);
        if (!this.tableRoot) return [];
        return Array.from(this.tableRoot.querySelectorAll('tbody tr[data-row-id][data-infinite-page]'));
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

    // The part of the scroll area the rows show in, below the sticky header,
    // in client coordinates.
    infiniteView(state) {
        const { wrapper } = state;
        const rect = wrapper.getBoundingClientRect();
        const header = this.infiniteRowParts(state).header?.getBoundingClientRect().height || 0;
        const top = rect.top + (wrapper.clientTop || 0) + header;
        const bottom = rect.top + (wrapper.clientTop || 0) + wrapper.clientHeight;
        return { top, bottom: Math.max(top, bottom), header };
    },

    infiniteSpaceHeight(space) {
        if (!space || space.hidden) return 0;
        return space.getBoundingClientRect().height;
    },

    setInfiniteSpace(space, height) {
        const visible = height >= 0.5;
        if (space.hidden === visible) space.hidden = !visible;
        const row = space.firstElementChild;
        if (row) row.style.height = visible ? height + 'px' : '';
    },

    infiniteInteracting(state) {
        return state.mouseDown || state.touching || performance.now() - state.scrolledAt < this.infiniteRestMs;
    },

    // A live refresh asks for every loaded page again, and the table asks for
    // one thing at a time, so while the reader scrolls it would hold back the
    // rows they scroll into. It waits for the rest after their last scroll, or
    // after they let go of the mouse or the screen, which sends it. When the
    // rows have moved, it is what brings the rows they scroll into.
    liveRefreshWaitsForReader() {
        if (!this.isInfinite) return false;
        const state = this.infiniteRowsState();
        return Boolean(state && !state.moved && (state.restTimer || state.mouseDown || state.touching));
    },

    // Whether the scroll area is laid out. Without a size, as in a tab that
    // isn't open, nothing says which rows the reader needs.
    infiniteRowsLaidOut({ wrapper }) {
        return wrapper.isConnected && wrapper.getClientRects().length > 0;
    },

    // The offset in the whole result of a point on screen: a share of the
    // pages a space stands for, or a place in a loaded page.
    infiniteOffsetAt(state, clientY) {
        const { heights } = state;
        const { above, body, below } = this.infiniteRowParts(state);
        const last = heights.lastPage();
        const end = heights.top(last + 1);
        const pages = this.infinitePageGroups(this.infiniteRowElements(state));
        const share = (value, size) => (size > 0 ? Math.min(1, Math.max(0, value / size)) : 0);
        if (!body) return 0;
        const bodyRect = body.getBoundingClientRect();
        if (pages.length === 0) {
            return share(clientY - bodyRect.bottom, this.infiniteSpaceHeight(below)) * end;
        }
        const from = pages[0].page;
        const through = pages[pages.length - 1].page;
        if (clientY < bodyRect.top) {
            const height = this.infiniteSpaceHeight(above);
            return share(clientY - (bodyRect.top - height), height) * heights.top(from);
        }
        if (clientY >= bodyRect.bottom) {
            const start = heights.top(through + 1);
            return start + share(clientY - bodyRect.bottom, this.infiniteSpaceHeight(below)) * (end - start);
        }
        for (let i = 0; i < pages.length; i++) {
            const top = pages[i].first.getBoundingClientRect().top;
            const bottom = pages[i + 1] ? pages[i + 1].first.getBoundingClientRect().top : bodyRect.bottom;
            if (clientY < bottom || i === pages.length - 1) {
                return heights.top(pages[i].page) + share(clientY - top, bottom - top) * heights.height(pages[i].page);
            }
        }
        return 0;
    },

    // The point on screen of an offset in the whole result: the inverse of
    // infiniteOffsetAt.
    infiniteClientY(state, offset) {
        const { heights } = state;
        const { above, body, below } = this.infiniteRowParts(state);
        if (!body) return 0;
        const bodyRect = body.getBoundingClientRect();
        const end = heights.top(heights.lastPage() + 1);
        const pages = this.infinitePageGroups(this.infiniteRowElements(state));
        const share = (value, size) => (size > 0 ? Math.min(1, Math.max(0, value / size)) : 0);
        if (pages.length === 0) return bodyRect.bottom + share(offset, end) * this.infiniteSpaceHeight(below);
        const start = heights.top(pages[0].page);
        if (offset < start) {
            const height = this.infiniteSpaceHeight(above);
            return bodyRect.top - height + share(offset, start) * height;
        }
        const after = heights.top(pages[pages.length - 1].page + 1);
        if (offset >= after) {
            return bodyRect.bottom + share(offset - after, end - after) * this.infiniteSpaceHeight(below);
        }
        const point = heights.at(offset);
        return this.infinitePagePoint(pages, point) ?? bodyRect.top;
    },

    // Where a place in a loaded page is on screen, or null when the page
    // isn't loaded.
    infinitePagePoint(pages, place) {
        const index = pages.findIndex(group => group.page === place.page);
        if (index < 0) return null;
        const top = pages[index].first.getBoundingClientRect().top;
        const bottom = pages[index + 1]
            ? pages[index + 1].first.getBoundingClientRect().top
            : pages[index].last.getBoundingClientRect().bottom;
        return top + (place.fraction || 0) * Math.max(0, bottom - top);
    },

    // Notes where the reader is, so the table can keep them there when rows
    // load, are dropped or are refreshed. While the table isn't on screen, the
    // place noted last stands.
    noteInfinitePlace(state) {
        if (!this.infiniteRowsLaidOut(state)) return;
        const { wrapper } = state;
        const scrollTop = wrapper.scrollTop;
        if (scrollTop <= 1) {
            state.place = { kind: 'top' };
            return;
        }
        const rows = this.infiniteRowElements(state);
        const pages = this.infinitePageGroups(rows);
        const lastLoaded = pages.length > 0 && pages[pages.length - 1].page >= state.heights.lastPage();
        if (!lastLoaded && scrollTop >= wrapper.scrollHeight - wrapper.clientHeight - 1) {
            state.place = { kind: 'end' };
            return;
        }

        // The first row in view and the three after it: a live refresh can
        // remove a row, or move it elsewhere. With no row in view, the
        // nearest rows stand in.
        const view = this.infiniteView(state);
        let low = 0;
        let high = rows.length;
        while (low < high) {
            const middle = (low + high) >> 1;
            if (rows[middle].getBoundingClientRect().bottom > view.top) high = middle;
            else low = middle + 1;
        }
        const picks = low < rows.length
            ? [low, low + 1, low + 2, low + 3]
            : [rows.length - 1, rows.length - 2, rows.length - 3, rows.length - 4];
        const candidates = picks
            .filter(index => index >= 0 && index < rows.length)
            .map(index => ({
                row: rows[index],
                id: rows[index].dataset.rowId,
                offset: rows[index].getBoundingClientRect().top - view.top,
                prevId: rows[index - 1]?.dataset.rowId ?? null,
                nextId: rows[index + 1]?.dataset.rowId ?? null,
            }));
        const point = state.heights.at(this.infiniteOffsetAt(state, view.top));
        state.place = { kind: 'row', rows: candidates, page: point.page, fraction: point.fraction };
    },

    // The first noted row that is still there, in the same order among its
    // old neighbours: a row a live refresh moved elsewhere would take the
    // reader with it.
    findInfiniteAnchor(place, rows) {
        const indexes = new Map();
        rows.forEach((row, index) => {
            if (!indexes.has(row.dataset.rowId)) indexes.set(row.dataset.rowId, index);
        });
        for (const candidate of place.rows ?? []) {
            let index = candidate.row?.dataset?.rowId === candidate.id ? rows.indexOf(candidate.row) : -1;
            if (index < 0) index = indexes.get(candidate.id) ?? -1;
            if (index < 0) continue;
            const previous = candidate.prevId === null ? undefined : indexes.get(candidate.prevId);
            const next = candidate.nextId === null ? undefined : indexes.get(candidate.nextId);
            if (previous !== undefined && previous >= index) continue;
            if (next !== undefined && next <= index) continue;
            return { row: rows[index], offset: candidate.offset };
        }
        return null;
    },

    measureInfinitePages(state, pages) {
        pages.forEach((group, index) => {
            const top = group.first.getBoundingClientRect().top;
            const next = pages[index + 1];
            const bottom = next ? next.first.getBoundingClientRect().top : group.last.getBoundingClientRect().bottom;
            state.heights.measure(group.page, bottom - top, group.count);
        });
    },

    // Sizes the spaces for the pages they stand in for and puts the reader
    // back where they were. While the reader scrolls, the spaces only take
    // up what the rows gave or took, so the scrollbar keeps its length and
    // the view needn't move; a space that strays too far from its size gets
    // it back. Once the reader stops, the spaces get their exact sizes.
    placeInfiniteRows({ exact = true } = {}) {
        const state = this.infiniteRowsState();
        if (!state) return;
        const { wrapper, heights } = state;
        const { above, body, below } = this.infiniteRowParts(state);
        if (!above || !body || !below || !this.infiniteRowsLaidOut(state)) return;

        const rows = this.infiniteRowElements(state);
        const pages = this.infinitePageGroups(rows);
        this.measureInfinitePages(state, pages);
        const last = heights.lastPage();
        const from = pages[0]?.page ?? 0;
        const through = pages[pages.length - 1]?.page ?? 0;
        const aboveFull = from ? heights.between(1, from - 1) : 0;
        const belowFull = from ? heights.between(through + 1, last) : heights.between(1, last);
        const view = this.infiniteView(state);
        const rowsHeight = body.getBoundingClientRect().height;
        const scale = rowSpaceScale(aboveFull + belowFull, rowsHeight + view.header, tallestRowSpace(window.devicePixelRatio || 1));
        const targetAbove = aboveFull * scale;
        const targetBelow = belowFull * scale;
        const aboveNow = this.infiniteSpaceHeight(above);
        const belowNow = this.infiniteSpaceHeight(below);

        const place = state.place ?? { kind: 'top' };
        const anchor = place.kind === 'row' ? this.findInfiniteAnchor(place, rows) : null;
        const pointBefore = place.kind === 'row' && !anchor ? this.infinitePagePoint(pages, place) : null;
        let nextAbove = targetAbove;
        let nextBelow = targetBelow;
        let strayed = true;
        if (!exact && state.placed && state.length !== null) {
            // How far the rows moved the place the reader looks at.
            let moved = 0;
            if (anchor) moved = anchor.row.getBoundingClientRect().top - view.top - anchor.offset;
            else if (pointBefore !== null) moved = pointBefore - view.top;
            let wantedAbove = aboveNow - moved;
            if (place.kind === 'end') {
                nextBelow = steadyRowSpace(belowNow, targetBelow);
                wantedAbove = state.length - rowsHeight - nextBelow;
                nextAbove = steadyRowSpace(wantedAbove, targetAbove);
            } else {
                nextAbove = steadyRowSpace(wantedAbove, targetAbove);
                nextBelow = steadyRowSpace(state.length - nextAbove - rowsHeight, targetBelow);
            }
            strayed = Math.abs(nextAbove - wantedAbove) >= 0.5;
        }
        this.setInfiniteSpace(above, nextAbove);
        this.setInfiniteSpace(below, nextBelow);
        wrapper.style.setProperty('--ir-table-row-height', heights.rowHeight() + 'px');

        let delta = 0;
        if (place.kind === 'top') {
            delta = -wrapper.scrollTop;
        } else if (place.kind === 'end') {
            delta = wrapper.scrollHeight - wrapper.clientHeight - wrapper.scrollTop;
        } else if (anchor) {
            delta = anchor.row.getBoundingClientRect().top - view.top - anchor.offset;
        } else if (pointBefore !== null) {
            delta = this.infinitePagePoint(pages, place) - view.top;
        } else if (strayed) {
            delta = this.infiniteClientY(state, heights.offset(place.page, place.fraction)) - view.top;
        }
        // Any write ends a smooth scroll, so the table only moves when the
        // rows did. It moves by a distance: Safari, which scrolls apart from
        // the page, then keeps what the reader scrolled meanwhile.
        const moved = Math.abs(delta) >= 0.5;
        if (moved) wrapper.scrollBy({ top: delta, left: 0, behavior: 'instant' });

        state.above = nextAbove;
        state.below = nextBelow;
        state.length = nextAbove + rowsHeight + nextBelow;
        state.placed = true;
        state.lastScrollTop = wrapper.scrollTop;
        if (state.heading) this.continueInfiniteHeading(state, moved);
        this.noteInfinitePlace(state);
        this.syncInfinitePageState();
    },

    // Keeps Home's or End's smooth scroll going after the table moved the
    // view, which stopped it, or after the last row moved.
    continueInfiniteHeading(state, moved) {
        const { wrapper } = state;
        const target = state.heading === 'top' ? 0 : wrapper.scrollHeight - wrapper.clientHeight;
        if (!moved && target === state.headingTarget) return;
        state.headingTarget = target;
        wrapper.scrollTo({ top: target, left: wrapper.scrollLeft, behavior: 'smooth' });
    },

    handleInfiniteResize(state) {
        if (this.infiniteRowsState() !== state) return;
        const { wrapper } = state;
        if (!this.infiniteRowsLaidOut(state)) return;
        // A narrower or wider table wraps its rows differently.
        const width = wrapper.getBoundingClientRect().width;
        if (state.width !== null && Math.abs(width - state.width) >= 1) state.heights.forget();
        state.width = width;
        this.placeInfiniteRows({ exact: !state.placed || !this.infiniteInteracting(state) });
        this.loadInfiniteRows();
    },

    handleInfiniteScroll(event) {
        const state = this.infiniteRowsState();
        if (!state || (event?.currentTarget && event.currentTarget !== state.wrapper)) return;
        const { wrapper } = state;
        const scrollTop = wrapper.scrollTop;
        if (state.heading === 'top' && (scrollTop <= 1 || scrollTop > state.lastScrollTop + 1)) state.heading = null;
        if (state.heading === 'end' && (
            scrollTop >= wrapper.scrollHeight - wrapper.clientHeight - 1 || scrollTop < state.lastScrollTop - 1
        )) state.heading = null;
        state.lastScrollTop = scrollTop;
        state.scrolledAt = performance.now();
        this.noteInfinitePlace(state);
        this.scheduleInfiniteRest(state);
        this.loadInfiniteRows();
    },

    scheduleInfiniteRest(state) {
        if (state.restTimer) window.clearTimeout(state.restTimer);
        state.restTimer = window.setTimeout(() => {
            state.restTimer = null;
            // Every scroll puts this off again, so the reader has stopped. One
            // who still holds the mouse or the screen gets another rest when
            // they let go.
            if (this.infiniteRowsState() !== state || state.mouseDown || state.touching) return;
            // Safari moves the view before it sends the scroll event. The table
            // would take the difference for rows that moved, and scroll back.
            if (state.wrapper.scrollTop !== state.lastScrollTop) {
                this.handleInfiniteScroll();
                return;
            }
            this.placeInfiniteRows({ exact: true });
            this.loadInfiniteRows();
            // A live refresh that waited for the reader goes after their rows.
            this.resumeQueuedBackgroundRefresh();
        }, this.infiniteRestMs);
    },

    // The pages a stretch of the result needs, with some to spare on each
    // side so rows are there before the reader reaches them.
    infiniteNeed(state, range) {
        const margin = this.infinitePrefetchPx;
        const from = state.heights.at(range.top - margin).page;
        const through = Math.max(from, state.heights.at(range.bottom + margin).page);
        return { from, through };
    },

    // The stretch of the result in view.
    infiniteViewRange(state) {
        const view = this.infiniteView(state);
        return { top: this.infiniteOffsetAt(state, view.top), bottom: this.infiniteOffsetAt(state, view.bottom) };
    },

    // The stretch of the result the reader was last noted at; while rows are
    // being swapped, what is on screen says nothing of it.
    infinitePlaceRange(state) {
        const view = this.infiniteView(state);
        const height = view.bottom - view.top;
        const { heights, place } = state;
        const end = heights.top(heights.lastPage() + 1);
        if (!place || place.kind === 'top') return { top: 0, bottom: height };
        if (place.kind === 'end') return { top: Math.max(0, end - height), bottom: end };
        const top = heights.offset(place.page, place.fraction);
        return { top, bottom: top + height };
    },

    // The most pages kept: as many as one response may hold, but never fewer
    // than the reader needs in view.
    infiniteWindowSize(need) {
        const pages = Math.min(
            this.infiniteWindowMaxPages,
            Math.max(2, Math.floor(this.infiniteWindowMaxRows / Math.max(1, this.perPage))),
        );
        return Math.max(pages, need.through - need.from + 1);
    },

    // Leaves the pages farthest from the reader out of a range, beyond the
    // window's size.
    withinInfiniteWindow(need, { from, through }) {
        const size = this.infiniteWindowSize(need);
        while (through - from + 1 > size) {
            const spareAbove = need.from - from;
            const spareBelow = through - need.through;
            if (spareAbove <= 0 && spareBelow <= 0) break;
            if (spareAbove >= spareBelow) from++;
            else through--;
        }
        return { from, through };
    },

    // Drops the pages farthest from the reader beyond the window's size.
    trimInfiniteWindow(state) {
        const loaded = this.infinitePageWindow();
        if (loaded.pages.length === 0) return false;
        const need = this.infiniteNeed(state, this.infinitePlaceRange(state));
        const kept = this.withinInfiniteWindow(need, loaded);
        if (kept.from === loaded.from && kept.through === loaded.through) return false;
        this.infiniteRowElements(state).forEach(row => {
            const page = Number.parseInt(row.dataset.infinitePage, 10);
            if (page < kept.from || page > kept.through) row.remove();
        });
        return true;
    },

    // The pages a live refresh asks for: the loaded ones again, and those the
    // reader needs next to them. It notes what it replaces: the reader's
    // place, the rows of those pages and the pages that were loaded. A row
    // the refresh leaves out keeps its selection, like one the window drops.
    infiniteRefreshPages() {
        const loaded = this.infinitePageWindow();
        this.pendingLivePages = loaded;
        const state = this.infiniteRowsState();
        if (!state || !this.infiniteRowsLaidOut(state)) return loaded;
        this.noteInfinitePlace(state);
        const need = this.infiniteNeed(state, this.infiniteViewRange(state));
        const pages = this.withinInfiniteWindow(need, {
            from: Math.min(loaded.from, need.from),
            through: Math.max(loaded.through, need.through),
        });
        if (pages.from > loaded.from || pages.through < loaded.through) {
            this.pendingLiveSelectionRowIds = this.infiniteRowElements(state)
                .filter(row => {
                    const page = Number.parseInt(row.dataset.infinitePage, 10);
                    return page >= pages.from && page <= pages.through;
                })
                .map(row => row.dataset.rowId);
        }
        return pages;
    },

    // Loads the rows the reader needs: next to the loaded ones at once, and
    // elsewhere once the scrolling slows down, so a drag across the result
    // doesn't load every page on its way.
    loadInfiniteRows({ now = false } = {}) {
        const state = this.infiniteRowsState();
        if (!state || !this.isInfinite || !state.placed || !this.infiniteRowsLaidOut(state)) return;
        if (this.tableReloadInFlight || this.tableReloadQueued || this.backgroundRefreshInFlight) return;
        const { heights } = state;
        // A new page size reloads the table.
        if (heights.total() <= 0 || heights.perPage() !== this.perPage) return;

        const need = this.infiniteNeed(state, this.infiniteViewRange(state));
        const request = state.request;
        if (request) {
            if (request.through < need.from - 1 || request.from > need.through + 1) this.cancelInfiniteRequest(state);
            return;
        }

        const pages = this.infinitePageGroups(this.infiniteRowElements(state));
        const loaded = pages.length > 0 ? { from: pages[0].page, through: pages[pages.length - 1].page } : null;
        if (loaded && need.from >= loaded.from && need.through <= loaded.through) {
            this.stopInfiniteSettling(state);
            return;
        }

        const size = this.infiniteWindowSize(need);
        let range;
        if (loaded && need.through >= loaded.from - 1 && need.from <= loaded.through + 1) {
            // The refresh that brings them failed, and waits to be tried again.
            if (state.moved) return;
            const wantsAbove = need.from < loaded.from;
            const wantsBelow = need.through > loaded.through;
            const view = this.infiniteView(state);
            const viewInAbove = view.top < pages[0].first.getBoundingClientRect().top;
            if (wantsAbove && (!wantsBelow || viewInAbove)) {
                const through = loaded.from - 1;
                range = { from: Math.max(need.from, through - size + 1), through, kind: 'above' };
            } else {
                const from = loaded.through + 1;
                range = { from, through: Math.min(need.through, from + size - 1), kind: 'below' };
            }
        } else {
            if (!now && !this.infiniteScrollingSlowed(state)) return;
            range = { from: need.from, through: Math.min(need.through, need.from + size - 1), kind: 'jump' };
        }
        // A request that failed waits before it is tried again.
        if (state.retryTimer && state.failed && range.from <= state.failed.through && range.through >= state.failed.from) return;
        this.stopInfiniteSettling(state);
        this.requestInfiniteRows(state, range);
    },

    // Whether the view moved less than half its height in the last 100ms.
    // Until it does, the table checks again every 100ms.
    infiniteScrollingSlowed(state) {
        const { wrapper } = state;
        const at = performance.now();
        const from = state.settleFrom;
        if (from && at - from.at >= 100) {
            if (Math.abs(wrapper.scrollTop - from.top) < wrapper.clientHeight / 2) return true;
            state.settleFrom = { top: wrapper.scrollTop, at };
        } else if (!from) {
            state.settleFrom = { top: wrapper.scrollTop, at };
        }
        if (!state.settleTimer) {
            state.settleTimer = window.setTimeout(() => {
                state.settleTimer = null;
                if (this.infiniteRowsState() === state) this.loadInfiniteRows();
            }, 100);
        }
        return false;
    },

    stopInfiniteSettling(state) {
        if (state.settleTimer) window.clearTimeout(state.settleTimer);
        state.settleTimer = null;
        state.settleFrom = null;
    },

    // Asks for a range of pages: next to the loaded ones, it adds them above
    // or below; elsewhere it replaces the loaded rows.
    requestInfiniteRows(state, range) {
        const { above, body, below } = this.infiniteRowParts(state);
        const source = range.kind === 'above' ? above : below;
        if (!body || !source) return;

        const values = this.getServerParams();
        delete values.page;
        values.loaded_from_page = range.from;
        values.loaded_through_page = range.through;
        // The loaded row the new ones have to join.
        const rows = this.infiniteRowElements(state);
        const beside = range.kind === 'above' ? rows[0] : rows[rows.length - 1];
        if (range.kind !== 'jump' && beside?.dataset.rowId) {
            values[range.kind === 'above' ? 'row_after' : 'row_before'] = beside.dataset.rowId;
        }
        const generation = this.nextTableRequestGeneration();
        values.request_generation = generation;

        const request = { ...range, generation, source, target: body, cancelled: false, swapped: false, outcome: null, abort: null, ctx: null };
        state.request = request;
        this.infiniteRequestInFlight = true;
        this.startLoading();
        // Rows with other content mustn't move the columns.
        this.freezeLiveColumnLayout();
        this._managedTableSettleTarget = body;
        const swap = range.kind === 'above' ? 'afterbegin' : range.kind === 'below' ? 'beforeend' : 'innerHTML';
        const finish = () => this.finishInfiniteRequest(state, request);
        htmx.ajax('get', this.basePath + 'table/row', {
            source,
            target: body,
            swap,
            values,
            push: 'false',
        }).then(finish, finish);
    },

    // A request the reader scrolled away from is cancelled. Its fetch is
    // aborted and answers 204, which htmx swaps nothing for, so it reports
    // no error.
    makeInfiniteRequestCancellable(request, ctx) {
        request.ctx = ctx;
        const fetch = ctx.fetch;
        ctx.fetch = async (url, init = {}) => {
            const controller = new AbortController();
            request.abort = () => controller.abort();
            // A timeout aborts through htmx's own signal, and still reports.
            const forward = () => controller.abort();
            init.signal?.addEventListener?.('abort', forward, { once: true });
            if (request.cancelled || init.signal?.aborted) controller.abort();
            try {
                const response = await fetch(url, { ...init, signal: controller.signal });
                const text = await response.text();
                if (request.cancelled) return new Response(null, { status: 204 });
                const empty = [204, 205, 304].includes(response.status);
                return new Response(empty ? null : text, {
                    status: response.status,
                    statusText: response.statusText,
                    headers: response.headers,
                });
            } catch (error) {
                if (request.cancelled) return new Response(null, { status: 204 });
                throw error;
            } finally {
                init.signal?.removeEventListener?.('abort', forward);
            }
        };
    },

    cancelInfiniteRequest(state) {
        const request = state?.request;
        if (!request || request.cancelled) return;
        request.cancelled = true;
        request.abort?.();
    },

    // Whether the rows an answer brings no longer join the loaded ones: rows
    // added or removed above since those came have moved the rest along, or a
    // loaded row has itself moved down among the new ones.
    infiniteRowsMoved(state, request, { ctx, tasks }) {
        if (ctx?.response?.headers?.get?.('X-Iridium-Table-Moved') === 'true') return true;
        if (request.kind === 'jump' || !Array.isArray(tasks)) return false;
        const loaded = new Set(this.infiniteRowElements(state).map(row => row.dataset.rowId).filter(Boolean));
        return tasks.some(task => Array.from(task?.fragment?.querySelectorAll?.('tr[data-row-id]') ?? [])
            .some(row => loaded.has(row.dataset.rowId)));
    },

    // Runs in the task that swapped the rows in, before the browser paints
    // them.
    settleInfiniteRows(state, request) {
        request.swapped = true;
        // Rows elsewhere replace every loaded one.
        if (request.kind === 'jump') state.moved = false;
        const rows = this.infiniteRowElements(state);
        const arrived = rows.filter(row => {
            const page = Number.parseInt(row.dataset.infinitePage, 10);
            return page >= request.from && page <= request.through;
        });
        if (arrived.length > 0) {
            request.outcome = 'rows';
        } else if (request.kind === 'above') {
            request.outcome = 'none';
        } else {
            // No rows where the total promised some: the result ends sooner.
            request.outcome = 'end';
            const before = rows.filter(row => Number.parseInt(row.dataset.infinitePage, 10) === request.from - 1).length;
            const total = before > 0 ? (request.from - 2) * this.perPage + before : (request.from - 1) * this.perPage;
            this.setInfiniteTotal(state, Math.max(0, Math.min(state.heights.total(), total)));
        }
        this.reconcileTable();
        this.trimInfiniteWindow(state);
        this.placeInfiniteRows({ exact: !this.infiniteInteracting(state) });
    },

    finishInfiniteRequest(state, request) {
        if (state.request === request) state.request = null;
        if (this._managedTableSettleTarget === request.target) this._managedTableSettleTarget = null;
        const current = this.infiniteRowsState();
        this.infiniteRequestInFlight = Boolean(current?.request);
        if (!this.infiniteRequestInFlight) this.stopLoading();
        const rejected = this.consumeRejectedTableGeneration(request.generation);
        const wanted = current === state && !request.cancelled && !rejected;
        const moved = wanted && request.outcome === 'moved';
        if (moved) state.moved = true;
        if (wanted && ['rows', 'end', 'moved'].includes(request.outcome)) {
            state.retries = 0;
            state.failed = null;
        } else if (wanted) {
            this.retryInfiniteRows(state, request);
        }

        if (this.resumeQueuedTableReload()) return;
        // A live refresh waiting for the rows goes next, unless the reader is
        // scrolling: then it waits until they stop. One for rows that have
        // moved goes at once.
        if (moved || (this.backgroundRefreshQueued && !this.backgroundRefreshTimer)) {
            this.backgroundRefreshQueued = false;
            this.refreshInBackground();
            if (this.backgroundRefreshInFlight) return;
        }
        this.loadInfiniteRows();
    },

    // Tries a failed request again after a wait (retryDelay). Rows elsewhere
    // load without waiting.
    retryInfiniteRows(state, request) {
        state.retries++;
        state.failed = { from: request.from, through: request.through };
        if (state.retryTimer) window.clearTimeout(state.retryTimer);
        state.retryTimer = window.setTimeout(() => {
            state.retryTimer = null;
            state.failed = null;
            if (this.infiniteRowsState() === state) this.loadInfiniteRows({ now: true });
        }, this.retryDelay(state.retries));
    },

    // Home and End go straight to the first or the last row: smoothly when
    // its rows are loaded, and at once, loading them, when they aren't.
    scrollInfiniteTableToEdge(edge) {
        const state = this.infiniteRowsState();
        if (!state) return false;
        const { wrapper, heights } = state;
        const pages = this.infinitePageGroups(this.infiniteRowElements(state));
        const toTop = edge === 'top';
        const loaded = toTop
            ? pages[0]?.page === 1
            : pages.length > 0 && pages[pages.length - 1].page >= heights.lastPage();
        if (toTop && loaded && wrapper.scrollTop <= 0) return false;

        const top = toTop ? 0 : wrapper.scrollHeight - wrapper.clientHeight;
        state.heading = loaded ? edge : null;
        state.headingTarget = loaded ? top : null;
        wrapper.scrollTo({ top, left: wrapper.scrollLeft, behavior: loaded ? 'smooth' : 'instant' });
        if (!loaded) {
            this.noteInfinitePlace(state);
            this.loadInfiniteRows({ now: true });
        }
        return true;
    },

    // The first row wholly in view, or the last for ArrowUp, where keyboard
    // navigation starts.
    infiniteRowInView(rows, direction) {
        const state = this.infiniteRowsState();
        if (!state) return -1;
        const view = this.infiniteView(state);
        const inView = rows.map((row, index) => ({ index, rect: row.getBoundingClientRect() }))
            .filter(({ rect }) => rect.bottom > view.top && rect.top < view.bottom);
        if (inView.length === 0) return -1;
        const whole = inView.filter(({ rect }) => rect.top >= view.top - 0.5 && rect.bottom <= view.bottom + 0.5);
        const choices = whole.length > 0 ? whole : inView;
        return direction > 0 ? choices[0].index : choices[choices.length - 1].index;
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
    // The search the server applies: it drops the spaces around it, so one of
    // only spaces is no search and gets no chip.
    activeSearch() { return String(this.search ?? '').trim(); },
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
        if (!leavesKeyToTable(event) && target?.closest?.('input, textarea, select, [contenteditable="true"]')) return;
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
        const state = this.infiniteRowsState();
        const wrapper = state?.wrapper ?? this.$refs.tableScrollWrapper;
        if (!wrapper) return false;

        if (event.key === 'Home') return this.scrollInfiniteTableToEdge('top');
        if (event.key === 'End') return this.scrollInfiniteTableToEdge('end');
        if (state) state.heading = null;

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
        if (!leavesKeyToTable(event)
            && target?.closest?.('input, textarea, select, button, a, [contenteditable="true"], [role="button"], [role="combobox"]')) {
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
        // Not for a press: the pointer would be let go over another row, and
        // the click lost.
        if (keyboard) row.scrollIntoView?.({ block: 'nearest' });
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
        const tickedRow = leavesKeyToTable(event) ? event.target.closest('tr[data-row-id]') : null;
        const currentIndex = rows.findIndex(row => (tickedRow ? row === tickedRow : this.isKeyboardActiveRow(row)));

        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            const direction = event.key === 'ArrowDown' ? 1 : -1;
            // An infinite table starts at the rows in view: its first loaded
            // row can be far above them.
            const startIndex = this.isInfinite
                ? this.infiniteRowInView(rows, direction)
                : (direction > 0 ? 0 : rows.length - 1);
            if (currentIndex < 0 && startIndex < 0) return;
            const nextIndex = currentIndex < 0
                ? startIndex
                : Math.min(rows.length - 1, Math.max(0, currentIndex + direction));
            const state = this.infiniteRowsState();
            if (state) state.heading = null;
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
        // A field that broadcasts, or an app's script, can name a disabled
        // filter; the user can't change one either.
        if (this.disabledFilters.includes(col)) return;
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
        const selected = this.normaliseRowIds(ids);
        if (this.selectAllRequest) {
            const kept = new Set(selected);
            this.leaveOutOfSelectAll(this.selectedRows.filter(id => !kept.has(id)));
        }
        // Alpine opens and closes the bars above the rows in a microtask, and
        // the page is put right in the next one, before the browser paints.
        const putBack = keepInPlace(this.tableRoot?.querySelector?.('.ir-table-content-wrapper'), this.tableRoot);
        const focused = globalThis.document?.activeElement;
        this.selectedRows = selected;
        this.syncSelectionControls();
        queueMicrotask(() => {
            putBack();
            if (!this.hasSelectedRows) this.handleSelectionBarsClosed(focused);
        });
    },
    // The bars closed. A button in them can't keep focus, so the checkbox that
    // selects the rows on screen takes it.
    handleSelectionBarsClosed(focused) {
        releaseRoom(this.tableRoot);
        if (!focused?.closest?.('.ir-table-selection-bar, .ir-table-bulk-actions')) return;
        if (focused.closest('[data-table-root]') !== this.tableRoot) return;
        this.tableRoot.querySelector('[data-table-select-all]')?.focus({ preventScroll: true });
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
        this.selectAllRequest = null;
        this.clearAllSelections();
        this.updateBrowserURL();
    },
    resetBulkActionSelections() {
        this.clearAllSelectionsFromTable();
    },
    handleBulkActionRequestFinished(event) {
        if (!this.isSuccessfulHtmxRequest(event) || sendsToSignIn(event.detail.ctx)) return;
        const bulkActions = event.detail?.ctx?.sourceElement?.closest?.('.ir-table-bulk-actions');
        if (!bulkActions || bulkActions.closest?.('[data-table-root]') !== this.tableRoot) return;
        this.resetBulkActionSelections();
    },
    get hasSelectedRows() { return this.selectedRows.length > 0; },
    get selectedRowCount() { return this.selectedRows.length; },
    // The CSP build can't reach globals such as Object from a view.
    get hasNoColumnWidths() { return Object.keys(this.columnWidths).length === 0; },
    selectedRowCountLabel() {
        return t('ui.table.selected_count', formatCount(this.selectedRowCount));
    },
    // What a screen reader hears as rows are selected.
    selectionStatus() {
        return this.hasSelectedRows ? this.selectedRowCountLabel() : '';
    },
    // The message of a bulk action's confirmation that has none of its own.
    selectedRowsConfirmation() {
        if (this.selectedRowCount === 1) return t('ui.confirm.selected_rows_one');
        return t('ui.confirm.selected_rows', formatCount(this.selectedRowCount));
    },

    // Select all //
    //
    // Selects every row that matches the table's search and filters, whichever
    // page it is on. The server answers with their IDs, which join the rows
    // selected before, so they stay selected when the filters change and a
    // bulk action runs on exactly them.

    selectAllMatchingRows() {
        if (!this.canSelectAllMatchingRows()) return;
        // The request's own event tells its answer from an earlier one's.
        const event = new CustomEvent('iridium:select-all');
        this.selectAllRequest = { event, key: this.matchingRowsKey(), leftOut: new Set() };
        const finish = () => {
            if (this.selectAllRequest?.event === event) this.selectAllRequest = null;
        };
        htmx.ajax('get', this.basePath + 'table/selection', {
            source: this.tableRoot,
            event,
            swap: 'none',
            values: this.getServerParams(),
            push: 'false',
        }).then(finish, finish);
    },

    // Takes the answer from htmx, which has nothing to swap. Any other, such
    // as an error or a redirect to sign in, is left to it.
    takeMatchingRows(event) {
        const ctx = event.detail?.ctx;
        const response = ctx?.response;
        if (ctx?.sourceElement !== this.tableRoot || response?.status !== 200) return;
        if (!response.headers.get('Content-Type')?.startsWith('application/json')) return;
        event.preventDefault();
        const request = this.selectAllRequest;
        if (!request || ctx.sourceEvent !== request.event) return;

        const ids = this.normaliseRowIds(JSON.parse(ctx.text).ids);
        this.matchingRows = { key: request.key, total: this.totalRecords, ids };
        const added = ids.filter(id => !request.leftOut.has(id));
        const selected = this.normaliseRowIds([...this.selectedRows, ...added]);
        if (selected.length > this.selectionLimit) this.notifySelectionLimit();
        else this.replaceSelectedRows(selected);
    },

    // Rows deselected, or deleted, after "Select all" was pressed: its answer
    // can still have them.
    leaveOutOfSelectAll(ids) {
        ids.forEach(id => this.selectAllRequest?.leftOut.add(id));
    },

    // What decides which rows match: the filters, and the search, which looks
    // in the columns that are shown.
    matchingRowsKey({ search, filters, hiddenColumns } = this) {
        const applied = Object.entries(filters).filter(([, value]) => value)
            .map(([key, value]) => [key, serializeFieldValue(value)]).sort();
        return JSON.stringify([search, applied, hiddenColumns]);
    },

    // The rows the last "Select all" found, while they are still the ones that
    // match: for the same search and filters, and with no other total since.
    knownMatchingRows() {
        const known = this.matchingRows;
        if (!known || known.key !== this.matchingRowsKey()) return null;
        return [known.total, known.ids.length].includes(this.totalRecords) ? known.ids : null;
    },
    matchingRowCount() {
        return this.knownMatchingRows()?.length ?? this.totalRecords;
    },
    selectAllMatchingLabel() {
        return t('ui.table.select_all_matching', formatCount(this.matchingRowCount()));
    },

    allMatchingRowsSelected() {
        const selected = new Set(this.selectedRows);
        const isSelected = id => selected.has(id);
        if (!this.rowIds.every(isSelected)) return false;
        return this.knownMatchingRows()?.every(isSelected) ?? this.rowIds.length >= this.totalRecords;
    },
    canSelectAllMatchingRows() {
        if (this.selectAllRequest || this.matchesExceedSelectionLimit()) return false;
        // Until a new search or filter is answered, the count is the old one's.
        if (!this._shownState || this.matchingRowsKey(this._shownState) !== this.matchingRowsKey()) return false;
        return !this.allMatchingRowsSelected();
    },

    matchesExceedSelectionLimit() {
        return this.matchingRowCount() > this.selectionLimit;
    },
    // The element that says so, which describes the greyed button.
    selectionLimitID() {
        return this.matchesExceedSelectionLimit() ? `selection-limit-${this.feId}` : false;
    },
    notifySelectionLimit() {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                id: 'ir-selection-limit',
                type: 'warning',
                message: t('ui.table.select_all_limit', formatCount(this.selectionLimit)),
            },
        }));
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
    // The server matches a typed value without the spaces around it, so one of
    // only spaces filters nothing and gets no chip. It stays in state: the box
    // keeps what was typed.
    isUnsetFilterValue(value) {
        return this.isEmptyFilterValue(value) || (typeof value === 'string' && value.trim() === '');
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
            .filter(k => !this.isUnsetFilterValue(this.filters[k]));
    },
    hasActiveFilters() {
        return this.visibleFilterKeys().length > 0
            || !!this.activeSearch()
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
        const text = item => labels?.[item] ?? (this.ampmFilters.includes(key) ? withAMPM(item, this.ampm) : item);
        return Array.isArray(value) ? value.map(text).join(', ') : text(value);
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
            .filter(([, value]) => !this.isUnsetFilterValue(value))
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
        // Ctrl+click is a Mac's right click. The menu it opens can keep the
        // button's release from the page, and the drag would never end.
        if (event.button !== 0 || (event.ctrlKey && isApplePlatform())) return;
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
            // The click of this press comes at once, and only to a row it was
            // both pressed and let go on. A later click isn't its.
            setTimeout(() => { this.suppressNextRowClick = false; });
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
    },

    // The number of rows in the whole result. A live update renders a paged
    // table's footer again, and its count, but not the content around it.
    renderedTotalRecords() {
        const rendered = [...(this.tableRoot?.querySelectorAll?.('[data-total-records]') ?? [])].at(-1);
        return Number.parseInt(rendered?.dataset.totalRecords, 10) || 0;
    },

    // scan DOM for all rows and register them (replaces per-row x-init)
    syncRows() {
        this.refreshRowIds();
        this.totalRecords = this.renderedTotalRecords();
        if (this.activeRowId && !this.rowIds.includes(this.activeRowId)) {
            this.activeRowId = '';
            this.rowKeyboardNavigationActive = false;
        }
        // HTMX replaces row inputs during pagination, so restore them from the
        // canonical selection state after every table reconciliation.
        this.syncSelectionControls();

        if (this.isInfinite) this.syncInfinitePageState();
    },
});
