import { announcePopoverOpen, createPopoverPointerDistanceCloser, isDifferentPopover } from '../utils/popovers.js';
import { deserializeFieldValue, fieldValuesEqual } from '../utils/field_values.js';
import { motionIsDisabled } from '../utils/motion.js';
import { isLiveRequestPending, liveRequestSource } from '../utils/live_request.js';
import { TABLE_FILTER_CLEAR, isTableFilterClearFor } from '../utils/table_filter_events.js';

const SELECT_LEAVE_DURATION = 100;

export const select = () => ({
    id: '',
    _labelClickHandler: null,
    _label: null,
    keys: [],
    values: [],
    optionKeys: [],
    optionValues: [],
    disabledKeys: [],
    multiple: false,
    readOnly: false,
    name: '',
    searchingRemote: false,
    nullableSingle: true,
    maxCount: 0,
    tableFilter: false,
    disabled: false,
    search: '',
    open: false,
    rendered: false,
    openRequestId: 0,
    _remoteTimer: null,
    typeahead: '',
    _typeaheadTimer: null,
    _externalClearHandler: null,
    _pointerDistanceCloser: null,
    _renderTimer: null,
    _suppressNextLiveSearch: false,

    // applyServerConfig reconciles this component with the server-rendered
    // config after a morph. It updates keys/values and the option set in place,
    // and (when suppressLiveSearch is set) avoids re-triggering the live request
    // for server-driven changes.
    applyServerConfig(rawConfig, { suppressLiveSearch = false } = {}) {
        let config;
        try {
            config = typeof rawConfig === 'string' ? JSON.parse(rawConfig) : rawConfig;
        } catch {
            return false;
        }
        if (!config || typeof config !== 'object') return false;

        const rawKeys = Array.isArray(config.keys) ? config.keys : [];
        const rawValues = Array.isArray(config.values) ? config.values : [];
        const nextKeys = [];
        const nextValues = [];
        const seenKeys = new Set();
        rawKeys.forEach((rawKey, index) => {
            const key = String(rawKey ?? '');
            if (!key || seenKeys.has(key)) return;
            seenKeys.add(key);
            nextKeys.push(key);
            nextValues.push(String(rawValues[index] ?? ''));
        });
        const keysChanged = !fieldValuesEqual(this.keys, nextKeys);
        if (suppressLiveSearch && keysChanged) {
            this._suppressNextLiveSearch = true;
        }
        if (keysChanged) this.keys = nextKeys;

        this.id = config.id || '';
        this.values = nextValues;
        this.optionKeys = Array.isArray(config.optionKeys) ? config.optionKeys : [];
        this.optionValues = Array.isArray(config.optionValues) ? config.optionValues : [];
        this.disabledKeys = Array.isArray(config.disabledKeys) ? config.disabledKeys : [];
        this.multiple = config.multiple || false;
        this.readOnly = config.readOnly || false;
        this.name = config.name || '';
        this.searchingRemote = config.searchingRemote || false;
        this.nullableSingle = config.nullableSingle !== undefined ? config.nullableSingle : true;
        this.maxCount = Number.isInteger(config.maxCount) ? config.maxCount : 0;
        this.tableFilter = config.tableFilter || false;
        this.disabled = config.disabled || false;
        this.syncHiddenInputs();

        return true;
    },

    // syncHiddenInputs projects keys into the repeated hidden inputs that sit
    // after the primary input. The server renders the same inputs, so a morph
    // and the form state snapshot both see the full selection.
    syncHiddenInputs() {
        const primary = this.$refs?.hiddenInput;
        const parent = primary?.parentNode;
        if (!parent) return;

        primary.value = this.keys[0] || '';

        const extraKeys = this.multiple ? this.keys.slice(1) : [];
        const existing = Array.from(parent.children || [])
            .filter(el => el.hasAttribute?.('data-select-extra-input'));
        let anchor = primary;
        extraKeys.forEach((key, index) => {
            let input = existing[index];
            if (!input) {
                input = document.createElement('input');
                input.hidden = true;
                input.setAttribute('data-iridium-multiple', '');
                input.setAttribute('data-select-extra-input', '');
            }
            input.name = primary.name;
            input.id = `${primary.id}-${key}`;
            input.setAttribute('value', key);
            input.value = key;
            if (anchor.nextSibling !== input) anchor.after(input);
            anchor = input;
        });
        existing.slice(extraKeys.length).forEach(input => input.remove());
    },

    init() {
        const raw = this.$el.dataset.selectConfig;
        if (raw) this.applyServerConfig(raw);

        if (this.tableFilter) {
            this.hydrateTableFilterSelection(this.filters?.[this.name]);
            this.watchTableFilterSelection();
        }

        this._pointerDistanceCloser = createPopoverPointerDistanceCloser({
            getAnchor: () => this.$refs.trigger,
            getPopover: () => this.$refs.popover,
            isOpen: () => this.open,
            close: () => this.closeDropdown(),
        });


        this.$watch('keys', () => {
            this.syncHiddenInputs();
            if (this._suppressNextLiveSearch) {
                this._suppressNextLiveSearch = false;
                return;
            }
            this.$nextTick(() => {
                this.triggerLiveSearch();
            });
        });
        this.listenForExternalClear()
        this.listenForLabelClick();
    },
    // The label can't point at the trigger with for (it isn't a labelable
    // element), so a click on it focuses the trigger here.
    listenForLabelClick() {
        const label = this.id ? globalThis.document?.getElementById?.(`${this.id}-label`) : null;
        if (!label) return;
        this._label = label;
        this._labelClickHandler = event => {
            if (event.target?.closest?.('a, button, [tabindex]')) return;
            this.$refs.trigger?.focus();
        };
        label.addEventListener('click', this._labelClickHandler);
    },
    hydrateTableFilterSelection(value) {
        value = deserializeFieldValue(value, this.multiple);
        const keys = Array.isArray(value)
            ? value.map(String).filter(Boolean)
            : value === null || value === undefined || value === ''
                ? []
                : [String(value)];
        const nextKeys = [...new Set(keys)];
        if (fieldValuesEqual(this.keys, nextKeys)) return;

        this.keys = nextKeys;
        this.values = this.keys.map(key => {
            const index = this.optionKeys.indexOf(key);
            return index === -1 ? key : this.optionValues[index];
        });
    },
    watchTableFilterSelection() {
        // Table state can change outside this control, such as when a form
        // field broadcasts a matching filter value.
        this.$watch('filters', filters => {
            this.hydrateTableFilterSelection(filters?.[this.name]);
        });
    },
    popoverId() {
        return `select:${this.id}`;
    },

    liveInteractionLocked() {
        const source = liveRequestSource(this.$el) || this.$refs?.hiddenInput;
        return isLiveRequestPending(source);
    },

    selectOption(key, value, options = {}) {
        if (this.disabled || this.readOnly || this.liveInteractionLocked() || this.optionDisabled(key)) return;
        if (this.optionSelected(key)) {
            if (!this.multiple && !this.nullableSingle) return;
            this.removeOption(key)
            return
        }

        if (this.multiple) {
            if (this.maxCount > 0 && this.keys.length >= this.maxCount) return;
            if (!this.keys.includes(key)) {
                this.keys.push(key);
                this.values.push(value);
                this.$nextTick?.(() => this.revealNewestBadge());
            }
        } else {
            this.keys = [key];
            this.values = [value];
            this.closeDropdown();
            if (options.restoreFocus) {
                this.$nextTick(() => this.$refs.trigger?.focus());
            }
        }
    },
    // A single-line select keeps its badges on one row that scrolls sideways.
    // The option just chosen joins the end of the row, so scroll it into view.
    revealNewestBadge() {
        const row = this.$refs.selectContent;
        if (!row?.closest?.('[data-select-single-line]')) return;
        const overflow = row.scrollWidth - row.clientWidth;
        if (overflow <= 0) return;
        // A right-to-left row scrolls towards negative offsets.
        const left = getComputedStyle(row).direction === 'rtl' ? -overflow : overflow;
        row.scrollTo({ left, behavior: motionIsDisabled() ? 'auto' : 'smooth' });
    },
    optionSelected(key) {
        return this.keys.includes(key);
    },
    optionDisabled(key) {
        return this.disabledKeys.includes(key);
    },
    optionHidden(key, value) {
        return !value ||
            !(value.toLowerCase().includes(this.search.toLowerCase()) || this.search == '') ;
    },
    get allHidden() {
        if (this.searchingRemote) return false;
        return this.optionKeys.every((k, i) => this.optionHidden(k, this.optionValues[i]));
    },
    removeOption(key) {
        if (this.disabled || this.readOnly || this.liveInteractionLocked()) return;
        const index = this.keys.indexOf(key);
        if (index > -1) {
            this.keys.splice(index, 1);
            this.values.splice(index, 1);
        }
    },
    removeAllOptions() {
        if (this.disabled || this.readOnly || this.liveInteractionLocked()) return;
        if (this.keys.length === 0 && this.values.length === 0) return;
        this.keys = [];
        this.values = [];
    },
    triggerLiveSearch() {
        if (this.$refs.hiddenInput && !this.liveInteractionLocked()) {
            htmx.trigger(this.$refs.hiddenInput, 'change');
        }
    },
    listenForExternalClear() {
        this._externalClearHandler = (e) => {
            if (this.tableFilter && isTableFilterClearFor(e, this.$el, this.name)) {
                this.removeAllOptions();
            }
        };
        window.addEventListener(TABLE_FILTER_CLEAR, this._externalClearHandler);
    },
    bindPagination() {
        this.$watch('keys', (value) => {
            this.$dispatch('table-pagination:change', { perPage: value[0] });
        });
    },
    scheduleRemoteSearch(event) {
        clearTimeout(this._remoteTimer);
        this._remoteTimer = setTimeout(() => {
            const eventName = 'iridium-search-' + this.id;
            const relay = document.getElementById(`${this.id}-search-relay`);
            if (relay && globalThis.htmx?.trigger) {
                // Dispatch through HTMX so custom triggers continue to work
                // across the htmx 4 event boundary and still receive the
                // request headers configured by the application.
                globalThis.htmx.trigger(relay, eventName);
                return;
            }
            document.dispatchEvent(new CustomEvent(eventName));
        }, 300);
    },

    toggleOpen() {
        if (this.disabled || this.readOnly || this.liveInteractionLocked()) return;
        this.open ? this.closeDropdown() : this.openDropdown();
    },
    openDropdown() {
        if (this.disabled || this.readOnly || this.liveInteractionLocked()) return;
        if (this.open) return;
        const requestId = ++this.openRequestId;
        announcePopoverOpen({ id: this.popoverId(), type: 'select', origin: this.$el });
        this.clearRenderTimer();
        this.rendered = true;
        window.dispatchEvent(new CustomEvent('modalfilter', { detail: { id: this.id } }));
        this.$nextTick(() => {
            if (requestId === this.openRequestId && this.rendered) this.open = true;
        });
        this.$nextTick(() => this._pointerDistanceCloser?.start());
    },
    closeDropdown() {
        const wasOpen = this.open;
        if (!wasOpen && !this.rendered) return;
        this.openRequestId++;
        this.open = false;
        this.typeahead = '';
        this._pointerDistanceCloser?.stop();
        if (wasOpen) this.notifySelectClosed();
        this.scheduleRenderRemoval();
    },

    scheduleRenderRemoval() {
        if (!this.rendered) return;
        this.clearRenderTimer();
        this._renderTimer = setTimeout(() => {
            if (!this.open) this.rendered = false;
            this._renderTimer = null;
        }, motionIsDisabled() ? 0 : SELECT_LEAVE_DURATION);
    },

    clearRenderTimer() {
        if (this._renderTimer === null) return;
        clearTimeout(this._renderTimer);
        this._renderTimer = null;
    },

    notifySelectClosed() {
        window.dispatchEvent(new CustomEvent('modalfilter-close', { detail: { id: this.id } }));
    },

    destroy() {
        window.clearTimeout(this._typeaheadTimer);
        clearTimeout(this._remoteTimer);
        this.clearRenderTimer();
        if (this._externalClearHandler) {
            window.removeEventListener(TABLE_FILTER_CLEAR, this._externalClearHandler);
            this._externalClearHandler = null;
        }
        if (this.open) this.notifySelectClosed();
        this._pointerDistanceCloser?.stop();
        if (this._label && this._labelClickHandler) {
            this._label.removeEventListener('click', this._labelClickHandler);
        }
        this._label = null;
        this._labelClickHandler = null;
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.open) return;
        if (isDifferentPopover(event, this.popoverId())) {
            this.closeDropdown();
        }
    },

    handleTriggerKeydown(event) {
        if (event.key === 'Tab') {
            this.closeDropdown();
            return;
        }
        if (event.key === 'Escape') {
            event.preventDefault();
            this.closeDropdown();
            return;
        }
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            event.preventDefault();
            this.openDropdown();
            this.focusOption(event.key === 'ArrowDown' ? 1 : -1);
            return;
        }
        if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            this.openDropdown();
            this.focusSelectedOrFirstOption();
            return;
        }
        if (this.isPrintableKey(event)) {
            event.preventDefault();
            this.openDropdown();
            if (this.hasSearchInput()) {
                this.search = `${this.search}${event.key}`;
                this.$nextTick(() => {
                    if (this.$refs.searchInput) {
                        this.$refs.searchInput.value = this.search;
                        this.$refs.searchInput.focus();
                    }
                    if (this.searchingRemote) this.scheduleRemoteSearch();
                });
            } else {
                this.matchOptionByTypeahead(event.key);
            }
        }
    },

    handlePopoverKeydown(event) {
        if (event.key === 'Tab') {
            event.preventDefault();
            this.closeDropdown();
            this.focusFromTrigger(event.shiftKey ? -1 : 1);
            return;
        }
        if (event.key === 'Escape') {
            event.preventDefault();
            this.closeDropdown();
            this.$refs.trigger?.focus();
            return;
        }
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            event.preventDefault();
            this.focusOption(event.key === 'ArrowDown' ? 1 : -1);
            return;
        }
        if ((event.key === 'Enter' || event.key === ' ') && event.target?.getAttribute?.('role') === 'option') {
            event.preventDefault();
            this.selectOptionFromEvent(event, { restoreFocus: true });
        }
    },

    handleSearchKeydown(event) {
        if (event.key === 'Enter') {
            event.preventDefault();
            this.focusSelectedOrFirstOption();
            return;
        }
        this.handlePopoverKeydown(event);
    },

    isPrintableKey(event) {
        return event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey;
    },

    hasSearchInput() {
        return !!this.$refs.searchInput;
    },

    focusFromTrigger(direction) {
        const trigger = this.$refs.trigger;
        if (!trigger) return;

        const selector = [
            'a[href]',
            'button:not([disabled])',
            'input:not([disabled]):not([type="hidden"])',
            'select:not([disabled])',
            'textarea:not([disabled])',
            '[tabindex]:not([tabindex="-1"])',
        ].join(',');
        const popover = document.getElementById(`${this.id}-popover`);
        const focusable = Array.from(document.querySelectorAll(selector))
            .filter(el => el.offsetParent !== null && !el.closest('[aria-hidden="true"]'))
            .filter(el => !popover?.contains(el));
        const index = focusable.indexOf(trigger);
        if (index === -1) return;

        const next = focusable[index + direction];
        if (next) next.focus();
    },

    visibleOptionElements() {
        const listbox = document.getElementById(`${this.id}-listbox`);
        if (!listbox) return [];
        return Array.from(listbox.querySelectorAll('[role="option"]'))
            .filter(el => el.offsetParent !== null
                && el.getAttribute('aria-hidden') !== 'true'
                && el.getAttribute('aria-disabled') !== 'true');
    },

    focusSelectedOrFirstOption() {
        const options = this.visibleOptionElements();
        if (options.length === 0) return;
        const selected = options.find(el => this.optionSelected(el.dataset.optionKey));
        (selected || options[0]).focus();
    },

    focusOption(direction) {
        this.$nextTick(() => {
            const options = this.visibleOptionElements();
            if (options.length === 0) return;
            const current = document.activeElement?.getAttribute?.('role') === 'option'
                ? options.indexOf(document.activeElement)
                : -1;
            const fallback = direction > 0 ? 0 : options.length - 1;
            const next = current === -1
                ? fallback
                : (current + direction + options.length) % options.length;
            options[next].focus();
        });
    },

    matchOptionByTypeahead(key) {
        window.clearTimeout(this._typeaheadTimer);
        this.typeahead = `${this.typeahead}${key}`.toLowerCase();
        this._typeaheadTimer = window.setTimeout(() => { this.typeahead = ''; }, 700);
        this.$nextTick(() => {
            const match = this.visibleOptionElements().find(el =>
                (el.dataset.optionValue || '').toLowerCase().startsWith(this.typeahead)
            );
            match?.focus();
        });
    },

    selectOptionFromEvent(event, options = {}) {
        const el = event.currentTarget?.getAttribute?.('role') === 'option'
            ? event.currentTarget
            : event.target?.closest?.('[role="option"]');
        if (!el) return;

        const key = el.dataset.optionKey;
        const value = el.dataset.optionValue;
        if (key !== undefined) this.selectOption(key, value, options);
    },

    isOptionHidden(el) {
        const key = el.dataset.optionKey;
        const value = el.dataset.optionValue;
        return this.optionHidden(key, value);
    },

    isOptionSelected(el) {
        const key = el.dataset.optionKey;
        return this.optionSelected(key);
    },
})
