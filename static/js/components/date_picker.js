import { announcePopoverOpen, createPopoverPointerDistanceCloser, isDifferentPopover } from '../utils/popovers.js';
import { createFieldValuePayload } from '../utils/field_values.js';
import { loadDatePickerLocale } from '../utils/i18n.js';
import { TABLE_FILTER_CLEAR, isTableFilterClearFor } from '../utils/table_filter_events.js';

// A date as the server writes it: a wall clock, with no zone.
const SERVER_DATE = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d+)?$/;

// A limit or an allowed day as the server writes it: 2026-06-10, or with its
// wall clock, 2026-06-10 09:30 or 2026-06-10 09:30:15.
const SERVER_LIMIT = /^(\d{4})-(\d{2})-(\d{2})(?: (\d{2}):(\d{2})(?::(\d{2}))?)?$/;

// pickerLimits gives flatpickr a picker's limits and allowed days as dates.
// It reads a limit given as text in the picker's display format, and the
// server writes them in its own: shown d/m/Y, 2026-06-10 was read as 20 June,
// and a picker limited to 10 to 20 June offered no day at all.
export function pickerLimits(config) {
    const read = value => {
        const match = typeof value === 'string' ? SERVER_LIMIT.exec(value) : null;
        if (!match) return value;
        const [year, month, day, hours = 0, minutes = 0, seconds = 0] = match.slice(1).map(part => part === undefined ? undefined : Number(part));
        return new Date(year, month - 1, day, hours, minutes, seconds);
    };
    const rule = value => value && typeof value === 'object' && !(value instanceof Date)
        ? { ...value, from: read(value.from), to: read(value.to) }
        : read(value);
    const limits = { ...config };
    for (const key of ['minDate', 'maxDate']) {
        if (key in limits) limits[key] = read(limits[key]);
    }
    for (const key of ['enable', 'disable']) {
        if (Array.isArray(limits[key])) limits[key] = limits[key].map(rule);
    }
    return limits;
}

// The numbers in some text, in order: 15/06/2026 10:30 has 15, 6, 2026, 10, 30.
const numbersIn = text => (String(text).match(/\d+/g) || []).map(Number);

// typedAsShown reports whether text typed into a picker says the date it was
// read as, which shows as `shown`. flatpickr reads typed text leniently: a
// day or month that doesn't exist rolls over (06/15/2026, shown day first,
// was 6 March 2027), and text that fits only the start of the format is read
// from that start (2026-06-15 shown day first was 20 June). Each number typed
// must be the date's own, in its place; one the text leaves out (the year, a
// time) or goes on past is not compared.
export function typedAsShown(typed, shown) {
    const read = numbersIn(shown);
    return numbersIn(typed).every((number, index) => index >= read.length || read[index] === number);
}

// typedIn24Hours writes a time typed with AM or PM after it on the 24-hour
// clock, so one format reads both: 2:30 pm and 2pm are 14:30 and 14:00. Text
// with neither stays as it is. It is null for a time no clock shows (14:30 AM)
// and for an AM or PM anywhere else, which would be dropped.
export function typedIn24Hours(text, [am, pm] = ['AM', 'PM']) {
    const literal = name => name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const half = `(?:(?<am>a\\.?m\\.?|${literal(am)})|(?<pm>p\\.?m\\.?|${literal(pm)}))(?![a-z])`;
    const time = '(?<hours>\\d{1,2})(?:[:.](?<minutes>\\d{2}))?(?:[:.](?<seconds>\\d{2}))?';
    const match = new RegExp(`(?<before>^|\\s)${time}\\s*${half}`, 'i').exec(text);
    if (!match) {
        const dropped = new RegExp(`\\d\\s*${half}`, 'i').test(text) || text.includes(am) || text.includes(pm);
        return dropped ? null : text;
    }
    const { before, am: morning, hours, minutes = '00', seconds } = match.groups;
    if (Number(hours) > (morning ? 12 : 23)) return null;
    const hour = Number(hours) > 12 ? Number(hours) : Number(hours) % 12 + (morning ? 0 : 12);
    const clock = [String(hour).padStart(2, '0'), minutes, seconds].filter(part => part !== undefined).join(':');
    return text.slice(0, match.index) + before + clock + text.slice(match.index + match[0].length);
}

// flatpickr is loaded the first time a page has a date picker, not with every
// page. It stays on window.flatpickr, where an app may already have put its
// own copy.
let flatpickrLoading = null;
export function loadFlatpickr(load = () => import('flatpickr').then(module => module.default)) {
    if (globalThis.window?.flatpickr) return Promise.resolve(globalThis.window.flatpickr);
    flatpickrLoading ??= load().then(flatpickr => {
        if (globalThis.window) globalThis.window.flatpickr = flatpickr;
        return flatpickr;
    }, error => {
        // A failed fetch is tried again by the next date picker.
        flatpickrLoading = null;
        throw error;
    });
    return flatpickrLoading;
}

export function resolveDatePickerReadyDates(selectedDates, fallbackDates, visibleTimeDate = null) {
    if (Array.isArray(selectedDates) && selectedDates.length > 0) return selectedDates;
    if (fallbackDates !== null && fallbackDates !== undefined) {
        const fallback = Array.isArray(fallbackDates) ? fallbackDates : [fallbackDates];
        if (fallback.length > 0) return fallback;
    }
    if (visibleTimeDate instanceof Date && !Number.isNaN(visibleTimeDate.getTime())) {
        return [visibleTimeDate];
    }
    return [];
}

export const date_picker = () => ({
    fp: null,
    isMultiple: false,
    isMultipleOrRange: false,
    isRange: false,
    readOnly: false,
    inputElement: null,
    popoverId: '',
    openRequestId: 0,
    _popoverCloseAllHandler: null,
    _labelHandler: null,
    _pointerDistanceCloser: null,
    _config: {},
    _defaultDate: null,
    _given: [],
    _destroyed: false,
    // Whether the box holds a date, which shows its clear button.
    hasDates: false,
    // The dates the server knows: those it gave and those it was told of.
    _known: '',
    _cleared: false,
    _externalClearHandler: null,
    _typedHandler: null,

    // applyServerState reconciles this component with the server-rendered
    // picker config after a morph. It updates the selected dates and hidden
    // inputs in place without firing a change event or re-triggering the live
    // request (so server-driven clears don't bounce back). A picker the user
    // changed since the request was sent is `edited`: it takes the new
    // settings and keeps its dates.
    applyServerState(rawConfig, rawDefault, rawReadOnly, { edited = false } = {}) {
        let config;
        try {
            config = typeof rawConfig === 'string' ? JSON.parse(rawConfig) : rawConfig;
        } catch {
            return false;
        }
        if (!config || typeof config !== 'object') return false;

        const reconfigured = JSON.stringify(config) !== JSON.stringify(this._config);
        this._config = config;
        this.readMode();
        this.readOnly = rawReadOnly !== undefined;

        if (!edited) {
            try {
                this._defaultDate = typeof rawDefault === 'string'
                    ? JSON.parse(rawDefault)
                    : rawDefault;
            } catch {
                this._defaultDate = rawDefault;
            }
            this.rememberGiven();
        }
        this.closeIfDisabled();
        const dates = edited ? [...(this.fp?.selectedDates || [])] : this.serverDates();

        // flatpickr reads its settings once.
        if (this.fp && (reconfigured || this.lostParts())) this.rebuild(dates);
        else if (!edited && this.fp && !this.shows(dates)) this.select(dates);
        this.markInput();
        if (!edited) {
            this.updateHiddenInputs(dates);
            this._known = this.datesText(dates);
        }
        this.syncOwnInput();
        this.syncReadOnlyLock();

        return true;
    },

    readMode() {
        this.isMultiple = this._config.mode === 'multiple';
        this.isRange = this._config.mode === 'range';
        this.isMultipleOrRange = this.isMultiple || this.isRange;
    },

    // A calendar left open on a picker the response disabled would still take
    // a choice, which the form doesn't send.
    closeIfDisabled() {
        if (this.inputElement?.disabled) this.closePicker();
    },

    // lostParts reports whether a morph removed something flatpickr keeps
    // beside the input: its altInput, or a calendar that is inline or static.
    lostParts() {
        const { mobileInput, altInput, calendarContainer } = this.fp;
        return [mobileInput, altInput, calendarContainer].some(part => part?.isConnected === false);
    },

    // A morph takes off what flatpickr put on the input, and without its
    // readonly anything could be typed into the box.
    markInput() {
        if (!this.fp || this._config.allowInput) return;
        this.inputElement?.classList?.add('flatpickr-input');
        this.inputElement?.setAttribute?.('readonly', 'readonly');
    },

    // rebuild sets flatpickr up again with the current settings, showing
    // dates. A calendar the user has open stays open at its month.
    rebuild(dates) {
        const { isOpen, currentYear, currentMonth, config } = this.fp;
        this.build(window.flatpickr, config.locale, dates);
        if (!isOpen && !this._config.inline) return;
        this.fp.jumpToDate(new Date(currentYear, currentMonth, 1));
        this.fp.open();
    },

    // shows reports whether the picker has these dates already. Setting them
    // again would take an open calendar back to its month and clear a date
    // that is being typed.
    shows(dates) {
        return this.datesText(this.fp.selectedDates || []) === this.datesText(dates);
    },

    // datesText is what the picker shows of some dates, to compare them by.
    datesText(dates) {
        return dates.map(date => this.shownPart(this.dateText(date))).join();
    },

    // select shows the server's dates. flatpickr refuses one outside the
    // limits, as it should when it is typed, but a stored one is still the
    // field's value and an empty box would hide it.
    select(dates) {
        const settings = this.fp.config || {};
        const { allowInvalidPreload } = settings;
        settings.allowInvalidPreload = true;
        this.fp.setDate?.(dates, false);
        settings.allowInvalidPreload = allowInvalidPreload;
    },

    async init() {
        // Read config from data attributes (CSP-safe, no function args)
        const rawConfig = this.$el.dataset.pickerConfig;
        const rawDefault = this.$el.dataset.pickerDefault;
        // Flatpickr marks every input it manages readonly and removes the
        // attribute on destroy, so read-only state comes from the root instead.
        this.readOnly = this.$el.dataset.pickerReadonly !== undefined;
        if (rawConfig) {
            try { this._config = JSON.parse(rawConfig); } catch { this._config = {}; }
        }
        if (rawDefault) {
            try { this._defaultDate = JSON.parse(rawDefault); } catch { this._defaultDate = rawDefault; }
        }

        await this.setup();
        if (this._destroyed) return;
        this.setupPopoverListeners();
        this.listenForExternalClear()
    },

    async setup() {
        this.readMode();
        this.rememberGiven();
        this.handleInitialValue(this._defaultDate);

        const inputEl = this.$refs.input;
        if (!inputEl) return;
        this.inputElement = inputEl;

        const [locale, flatpickr] = await Promise.all([this._config.locale || loadDatePickerLocale(), loadFlatpickr()]);
        if (this._destroyed) return;

        // A live update can have changed the settings while flatpickr loaded.
        const defaultDate = this._defaultDate;
        this.build(flatpickr, locale, this.transformDefaultDate(defaultDate), (selectedDates) => {
            const defaultDates = this.transformDefaultDate(defaultDate);
            const hasServerDefault = Array.isArray(defaultDate)
                ? defaultDate.some(value => String(value ?? '').trim() !== '')
                : String(defaultDate ?? '').trim() !== '';
            const visibleTimeDate = hasServerDefault && this.isTimeOnlyPicker()
                ? this.dateFromTimeControls()
                : null;
            const dates = resolveDatePickerReadyDates(selectedDates, defaultDates, visibleTimeDate);
            this.updateHiddenInputs(dates);
            this._known = this.datesText(dates);
        });

        this.watchTableFilterClear(inputEl);
    },

    build(flatpickr, locale, dates, onReady = () => {}) {
        this.fp?.destroy();
        this.fp = null;
        this.fp = flatpickr(this.inputElement, {
            ...pickerLimits(this._config),
            locale: this._config.locale || locale,
            defaultDate: dates,
            closeOnSelect: !this.isMultipleOrRange,
            clickOpens: false,
            // Flatpickr reports a step of its clock to onChange a moment
            // later, which can be after it closed.
            onValueUpdate: () => {
                this._cleared = false;
            },
            onChange: (selectedDates) => {
                if (this.readOnly) {
                    this.restoreServerSelection(selectedDates);
                    return;
                }
                this._cleared = selectedDates.length === 0;
                this.forgetChanged(selectedDates);
                this.updateHiddenInputs(selectedDates);
                if (!this.isChoosing(selectedDates)) this.finalize(selectedDates);
            },
            onReady,
            onClose: (selectedDates) => {
                this._pointerDistanceCloser?.stop();
                if (this.readOnly) {
                    // Browsing a read-only calendar is not an edit: there is
                    // nothing to commit, broadcast or mark as touched.
                    this.notifyNestedPopoverClosed();
                    return;
                }
                this.finalize(selectedDates);
                this.triggerTouched();
                this.notifyNestedPopoverClosed();
            }
        });

        const given = [].concat(dates ?? []);
        if (this.fp.selectedDates?.length < given.length) this.select(given);
        this.noteDates();
        this.fp.altInput?.addEventListener('click', () => this.openPicker());
        this.fp.altInput?.addEventListener('keydown', event => this.handleInputKeydown(event));
        this.syncOwnInput();
        this.syncReadOnlyLock();
    },

    // isChoosing reports whether a change is one step of a choice that closing
    // the calendar completes. A date typed into the box is read when the box
    // loses the focus, after the calendar closed. An inline calendar never
    // closes: its range is complete with its second day.
    isChoosing(selectedDates) {
        if (this._config.inline) return this.isRange && selectedDates.length === 1;
        return Boolean(this.fp?.isOpen);
    },

    // finalize tells the form, or the table, about a choice the server doesn't
    // know yet.
    finalize(selectedDates) {
        if (this.inputElement?.disabled) return;
        const dates = this.finalizeSelectedDates(selectedDates);
        this.updateHiddenInputs(dates);
        const chosen = this.datesText(dates);
        if (chosen === this._known) return;
        this._known = chosen;
        this.dispatchChange(dates);
        this.triggerHtmx();
    },

    watchTableFilterClear(inputEl) {
        const tableRoot = this.$el?.closest?.('[data-table-root]');
        if (!tableRoot || !inputEl?.dataset?.name) return;

        // Form pickers do not inherit a table filter map. Watching the nearest
        // Alpine root treated that absence as an external clear and discarded
        // otherwise valid picker values during hydration.
        this.$watch(() => {
            const tableState = tableRoot._x_dataStack?.[0] || tableRoot.__x?.$data;
            return tableState?.filters?.[inputEl.dataset.name];
        }, (val) => {
            if ((val === undefined || val === '' || val === null) && this.fp?.selectedDates?.length > 0) {
                this.fp.clear(false);
                this.updateHiddenInputs([]);
                this._known = '';
            }
        });
    },

    // ownInput is the input flatpickr puts beside ours, which it hides, for
    // altInput and for a phone's own date picker.
    ownInput() {
        return this.fp?.mobileInput || this.fp?.altInput;
    },

    // syncOwnInput gives that input the field's name and error, which only
    // ours has.
    syncOwnInput() {
        const own = this.ownInput();
        if (!own || !this.inputElement) return;
        this.syncMobileInputIconSpacing();
        for (const { name } of [...own.attributes]) {
            if (name.startsWith('aria-')) own.removeAttribute(name);
        }
        for (const { name, value } of this.inputElement.attributes) {
            if (name.startsWith('aria-')) own.setAttribute(name, value);
        }
        const label = [...this.$el.querySelectorAll('label')].find(label => label.htmlFor === this.inputElement.id);
        if (label && !own.hasAttribute('aria-label')) own.setAttribute('aria-labelledby', label.id);
    },

    syncMobileInputIconSpacing() {
        const own = this.ownInput();
        if (!own || !this.inputElement) return;

        for (const side of ['iconLeft', 'iconRight', 'iconRightDouble']) {
            if (this.inputElement.dataset[side] !== undefined) own.dataset[side] = '';
            else delete own.dataset[side];
        }
    },

    // openFromLabel opens the picker when its label is clicked. The browser
    // does it by itself unless our input is hidden.
    openFromLabel(event) {
        const label = event.target?.closest?.('label');
        if (event.defaultPrevented || !label || label.htmlFor !== this.inputElement?.id) return;
        if (this.ownInput()) this.openPicker();
    },

    // A read-only picker still opens so its calendar can be browsed, month and
    // year navigation included, but its days and time controls are inert:
    // flatpickr would otherwise change a value the server does not accept.
    syncReadOnlyLock() {
        [this.fp?.innerContainer, this.fp?.timeContainer].forEach(container => {
            container?.toggleAttribute('inert', this.readOnly);
        });
        const own = this.ownInput();
        if (!own) return;
        own.readOnly = this.readOnly || (own === this.fp.altInput && !this._config.allowInput);
        own.disabled = Boolean(this.inputElement?.disabled);
    },

    // serverDates is the selection the server rendered, as picker dates.
    serverDates() {
        const dates = this.transformDefaultDate(this._defaultDate);
        return (Array.isArray(dates) ? dates : [dates]).filter(date => date instanceof Date);
    },

    // Clicks cannot reach an inert calendar, but flatpickr still commits some
    // keyboard input (Up and Down in the calendar run its time update). Put a
    // read-only picker back on the server's value if that changed it.
    restoreServerSelection(selectedDates) {
        const serverDates = this.serverDates();
        const unchanged = selectedDates.length === serverDates.length &&
            selectedDates.every((date, index) => date.getTime() === serverDates[index].getTime());
        if (!unchanged && this.fp) this.select(serverDates);
    },

    openPicker() {
        if (this.inputElement?.disabled || !this.fp) return;
        if (!this.fp.isOpen) this._cleared = false;
        announcePopoverOpen({ id: this.popoverId, type: 'date-picker', origin: this.$el });
        window.dispatchEvent(new CustomEvent('modalfilter', { detail: { id: this.popoverId } }));
        const requestId = ++this.openRequestId;
        this.$nextTick(() => {
            if (requestId !== this.openRequestId) return;
            if (this.fp && !this.fp.isOpen) {
                this.showAllowedMonth();
                this.fp.open();
            }
            this._pointerDistanceCloser?.start();
        });
    },

    // The calendar opens at the selected date, where no day can be picked if
    // that date lies outside the limits: show the nearest month with one.
    showAllowedMonth() {
        const { minDate, maxDate } = this.fp.config || {};
        const [selected] = this.fp.selectedDates || [];
        if (!selected) return;
        if (minDate && selected < minDate) this.fp.jumpToDate(minDate);
        else if (maxDate && selected > maxDate) this.fp.jumpToDate(maxDate);
    },

    // closePicker also cancels an open still waiting for its tick: Tab pressed
    // right after a click found nothing to close, and the calendar then opened
    // under the next field.
    closePicker() {
        this.openRequestId++;
        this._pointerDistanceCloser?.stop();
        if (!this.fp?.isOpen) return;
        this.fp.close();
    },

    noteDates() {
        this.hasDates = this.fp?.selectedDates?.length > 0;
    },

    // clear empties the field, for its clear button and for Backspace or
    // Delete on a box that takes no typing.
    clear() {
        if (!this.fp || this.readOnly || this.inputElement?.disabled) return;
        this.fp.clear();
        this.closePicker();
        this.triggerTouched();
        // The focus would open a phone's own picker again.
        if (!this.fp.isMobile) (this.ownInput() || this.inputElement).focus();
    },

    notifyNestedPopoverClosed() {
        window.dispatchEvent(new CustomEvent('modalfilter-close', { detail: { id: this.popoverId } }));
    },

    // Flatpickr clears the picker when Backspace or Delete reaches its input.
    // The root listens in the capture phase, so a read-only picker stops those
    // keys before flatpickr's own listener sees them.
    guardReadOnlyKeydown(event) {
        if (!this.readOnly || event.target !== (this.ownInput() || this.$refs.input)) return;
        if (event.key !== 'Backspace' && event.key !== 'Delete') return;
        event.preventDefault();
        event.stopPropagation();
    },

    handleInputKeydown(event) {
        if (event.key === 'Tab') {
            this.closePicker();
            return;
        }
        if (event.key === 'Escape') {
            event.preventDefault();
            this.closePicker();
            return;
        }
        if (event.key === 'Enter' || event.key === 'ArrowDown') {
            event.preventDefault();
            // On Enter flatpickr reads a typed date and closes.
            if (event.key === 'Enter' && this._config.allowInput) return;
            this.openPicker();
            return;
        }
        // In a box that takes typing these keys edit the text. With its
        // calendar open flatpickr clears a picker on them itself.
        if (event.key !== 'Backspace' && event.key !== 'Delete') return;
        if (!this.fp || this.fp.isOpen || this._config.allowInput) return;
        // Backspace in a box that can't be edited goes back a page in some
        // browsers.
        event.preventDefault();
        if (this.$refs.clear && this.hasDates) this.clear();
    },

    // keepUnreadDates runs before flatpickr reads what was typed, when the box
    // is left or Enter is pressed (both listen on the box; this on the root,
    // in the capture phase). flatpickr empties the box, and clears the field,
    // for text it can't read or a date the field doesn't offer, and reads some
    // text as another date (typedAsShown). Such text puts back the dates the
    // box showed. An empty box still clears the field.
    keepUnreadDates(event) {
        const fp = this.fp;
        const box = fp?._input;
        if (!box || event.target !== box || !this._config.allowInput || this.readOnly || fp.isMobile) return;
        if (event.type === 'keydown' && event.key !== 'Enter') return;
        // A click in the calendar takes the focus there; flatpickr waits too.
        if (event.type === 'blur' && fp.calendarContainer?.contains(event.relatedTarget)) return;
        const text = box.value.trim();
        if (text === '') return;
        const read = this.readTyped(text);
        if (read !== null) {
            if (read !== text) box.value = read;
            return;
        }
        if (event.type === 'keydown') {
            event.preventDefault();
            event.stopPropagation();
            this.closePicker();
        }
        this.select(fp.selectedDates);
    },

    // readTyped returns text typed into the box for flatpickr to read, or null
    // when that wouldn't be dates the field offers, each as it was typed. A
    // time is read on either clock, whichever the box shows: flatpickr takes
    // 14:30 in a box that shows 2:30 PM, but drops the pm of 2:30 pm in one
    // that shows 14:30, so that is written as the box would show it.
    readTyped(text) {
        const fp = this.fp;
        const format = fp._input === fp.altInput ? fp.config.altFormat : fp.config.dateFormat;
        const clockFormat = format.replace(/[hG]/g, 'H').replace(/\s*K\s*/, ' ').trim();
        const hasTime = clockFormat.includes('H');
        const separator = this.isRange ? fp.l10n.rangeSeparator : fp.config.conjunction;
        const parts = this.isMultipleOrRange ? text.split(separator) : [text];
        const read = parts.map(part => {
            const typed = hasTime ? typedIn24Hours(part.trim(), fp.l10n.amPM) : part.trim();
            const date = typed && fp.parseDate(typed, clockFormat);
            if (!(date instanceof Date) || !fp.isEnabled(date, false)) return null;
            if (!typedAsShown(typed, fp.formatDate(date, clockFormat))) return null;
            return typed === part.trim() ? part : fp.formatDate(date, format);
        });
        return read.includes(null) ? null : read.join(separator);
    },

    setupPopoverListeners() {
        this.popoverId = `date-picker:${Math.random().toString(36).slice(2)}`;
        this._pointerDistanceCloser = createPopoverPointerDistanceCloser({
            getAnchor: () => this.ownInput() || this.inputElement,
            getPopover: () => this.fp?.calendarContainer,
            isOpen: () => Boolean(this.fp?.isOpen),
            close: () => this.closePicker(),
        });
        this._popoverCloseAllHandler = (event) => {
            if (isDifferentPopover(event, this.popoverId)) {
                this.closePicker();
            }
        };

        window.addEventListener('iridium:popover-close-all', this._popoverCloseAllHandler);
        this._labelHandler = event => this.openFromLabel(event);
        this.$el.addEventListener('click', this._labelHandler);
        this._typedHandler = event => this.keepUnreadDates(event);
        this.$el.addEventListener('blur', this._typedHandler, true);
        this.$el.addEventListener('keydown', this._typedHandler, true);
    },

    destroy() {
        this._destroyed = true;
        if (this._popoverCloseAllHandler) {
            window.removeEventListener('iridium:popover-close-all', this._popoverCloseAllHandler);
        }
        if (this._externalClearHandler) {
            window.removeEventListener(TABLE_FILTER_CLEAR, this._externalClearHandler);
        }
        if (this._labelHandler) this.$el?.removeEventListener('click', this._labelHandler);
        if (this._typedHandler) {
            this.$el?.removeEventListener('blur', this._typedHandler, true);
            this.$el?.removeEventListener('keydown', this._typedHandler, true);
        }
        this._pointerDistanceCloser?.stop();
        this.fp?.destroy();
        this.fp = null;
    },


    listenForExternalClear() {
        this._externalClearHandler = (e) => {
            const input = this.$refs.input;
            // Only a table's own filter pickers follow its clears; a form date
            // field with the same name keeps the user's value.
            if (input?.dataset.tableFilterBroadcast !== 'true') return;
            if (isTableFilterClearFor(e, this.$el, input.dataset.name) && this.fp) {
                this.fp.clear(false);
                this.updateHiddenInputs([]);
                this._known = '';
            }
        };
        window.addEventListener(TABLE_FILTER_CLEAR, this._externalClearHandler);
    },

    finalizeSelectedDates(selectedDates) {
        if (this.isRange && selectedDates?.length === 1) {
            // A range closed after its first day is a range of that day.
            // Both ends are committed, which also stops flatpickr clearing
            // a half-picked range when an outside click closes it.
            const range = [selectedDates[0], selectedDates[0]];
            this.fp?.setDate(range, false);
            return range;
        }
        if (!this.isTimeOnlyPicker() || !this.timeIsInControls()) return selectedDates || [];

        const date = this.dateFromTimeControls(selectedDates?.[0]);
        if (!date) return selectedDates || [];

        // Flatpickr shows default time controls before it has a selected date.
        // Commit that visible time on close without emitting Flatpickr's change event.
        this.fp?.setDate(date, false);
        return [date];
    },

    // The time controls don't hold a time that was cleared, one typed into the
    // box, or one chosen in a phone's own picker.
    timeIsInControls() {
        return !this._cleared && !this._config.allowInput && !this.fp?.isMobile;
    },

    isTimeOnlyPicker() {
        return this._config.noCalendar === true && this._config.enableTime === true;
    },

    dateFromTimeControls(baseDate = null) {
        const source = baseDate instanceof Date && !isNaN(baseDate.getTime()) ? baseDate : new Date();
        const date = new Date(
            source.getFullYear(),
            source.getMonth(),
            source.getDate(),
            0,
            0,
            0,
            0,
        );

        const hourElement = this.fp?.hourElement;
        const minuteElement = this.fp?.minuteElement;
        const secondElement = this.fp?.secondElement;
        const amPmElement = this.fp?.amPM;

        let hour = this.parseTimePart(hourElement?.value, this._config.defaultHour ?? 12);
        const minute = this.parseTimePart(minuteElement?.value, this._config.defaultMinute ?? 0);
        const second = this._config.enableSeconds
            ? this.parseTimePart(secondElement?.value, this._config.defaultSeconds ?? 0)
            : 0;

        if (!this._config.time_24hr && amPmElement) {
            // The clock names its halves in the picker's language.
            const [morning, afternoon] = this.fp.l10n?.amPM || ['AM', 'PM'];
            const half = amPmElement.textContent;
            if (half === afternoon && hour < 12) hour += 12;
            if (half === morning && hour === 12) hour = 0;
        }

        date.setHours(hour, minute, second, 0);
        return isNaN(date.getTime()) ? null : date;
    },

    parseTimePart(value, fallback) {
        const parsed = parseInt(value, 10);
        if (!Number.isNaN(parsed)) return parsed;
        return parseInt(fallback, 10) || 0;
    },

    dispatchChange(selectedDates) {
        const inputEl = this.$refs.input;
        // valueFormat is set when the box shows a 12-hour clock.
        const { valueFormat, dateFormat = 'Y-m-d' } = this._config;
        const text = date => this.fp?.formatDate
            ? this.fp.formatDate(date, valueFormat || dateFormat)
            : date.toISOString();
        const value = selectedDates.length === 0 ? ''
            : valueFormat ? text(selectedDates[0]) : inputEl.value;
        // Several dates, or a range's two, go out as a list: the input joins
        // a range with the locale's word for "to", which the server can't
        // split reliably.
        const broadcastValue = this.isMultipleOrRange ? selectedDates.map(text) : value;
        const detail = {
            ...createFieldValuePayload(inputEl.dataset.name, broadcastValue, this.isMultipleOrRange),
            dates: selectedDates,
        };

        if (inputEl.dataset.tableFilterBroadcast === 'true') {
            inputEl.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
                bubbles: true,
                composed: true,
                detail: {
                    ...detail,
                    tableScoped: true,
                }
            }));
        }

        if (inputEl.dataset.broadcast === 'true') {
            window.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
                detail: {
                    ...detail,
                    global: true,
                }
            }));
        }
    },

    transformDefaultDate(defaultDate) {
        if (!defaultDate) return null;

        const dates = Array.isArray(defaultDate)
            ? defaultDate
            : [defaultDate];

        const transformed = dates
            .map(d => this.parsePickerDate(d))
            .filter(d => d !== null);

        return this.isMultipleOrRange ? transformed : transformed[0];
    },

    parsePickerDate(value) {
        if (value instanceof Date) {
            return this.normalizeDateForPicker(value);
        }
        if (typeof value !== 'string') {
            return value;
        }

        const trimmed = value.trim();
        if (trimmed === '') return null;

        const iridiumMatch = trimmed.match(SERVER_DATE);
        if (iridiumMatch) {
            const date = new Date(
                parseInt(iridiumMatch[1], 10),
                parseInt(iridiumMatch[2], 10) - 1,
                parseInt(iridiumMatch[3], 10),
                parseInt(iridiumMatch[4], 10),
                parseInt(iridiumMatch[5], 10),
                parseInt(iridiumMatch[6], 10),
                0,
            );
            return this.normalizeDateForPicker(date);
        }

        const dateOnlyMatch = trimmed.match(/^(\d{4})-(\d{2})-(\d{2})$/);
        if (dateOnlyMatch) {
            const date = new Date(
                parseInt(dateOnlyMatch[1], 10),
                parseInt(dateOnlyMatch[2], 10) - 1,
                parseInt(dateOnlyMatch[3], 10),
                0,
                0,
                0,
                0,
            );
            return this.normalizeDateForPicker(date);
        }

        const timeOnlyMatch = trimmed.match(/^(\d{2}):(\d{2})(?::(\d{2}))?$/);
        if (timeOnlyMatch) {
            const now = new Date();
            const date = new Date(
                now.getFullYear(),
                now.getMonth(),
                now.getDate(),
                parseInt(timeOnlyMatch[1], 10),
                parseInt(timeOnlyMatch[2], 10),
                parseInt(timeOnlyMatch[3] || '0', 10),
                0,
            );
            return this.normalizeDateForPicker(date);
        }

        const date = new Date(trimmed);
        return isNaN(date.getTime()) ? null : this.normalizeDateForPicker(date);
    },

    normalizeDateForPicker(date) {
        if (!(date instanceof Date) || isNaN(date.getTime())) return null;

        if (this.isTimeOnlyPicker()) {
            const now = new Date();
            return new Date(
                now.getFullYear(),
                now.getMonth(),
                now.getDate(),
                date.getHours(),
                date.getMinutes(),
                date.getSeconds(),
                0,
            );
        }

        if (!this._config.enableTime) {
            return new Date(
                date.getFullYear(),
                date.getMonth(),
                date.getDate(),
                0,
                0,
                0,
                0,
            );
        }

        return date;
    },

    triggerHtmx() {
        this.$nextTick(() => {
            const event = new CustomEvent('iridium:date-picker-finalized', {
                bubbles: true,
                cancelable: true,
                detail: { finalized: true }
            });
            this.inputElement.dispatchEvent(event);
        });
    },

    // triggerTouched adds this input to the form's list of touched inputs
    triggerTouched() {
        const event = new CustomEvent('touched', {
            bubbles: true,
            cancelable: true,
            detail: {name: this.inputElement.dataset.name },
        });
        this.inputElement.dispatchEvent(event);
    },

    handleInitialValue(defaultDate) {
        if (!defaultDate) return;

        const dates = Array.isArray(defaultDate)
            ? defaultDate
            : defaultDate.split(',').filter(d => d.trim() !== '');

        const parsedDates = dates
            .map(d => this.parsePickerDate(d))
            .filter(d => d !== null);

        this.updateHiddenInputs(parsedDates);
    },

    // rememberGiven keeps the server's own text of each date it rendered. The
    // picker can't hold all of it: a Date has no hour that the browser's clocks
    // skip in spring, and flatpickr drops the seconds it doesn't show. A date
    // the user leaves alone is sent back as it came, so it stays as stored.
    rememberGiven() {
        const values = Array.isArray(this._defaultDate) ? this._defaultDate : String(this._defaultDate ?? '').split(',');
        this._given = values
            .map(value => String(value ?? '').trim())
            .filter(text => SERVER_DATE.test(text))
            .map(text => ({ text, shown: this.shownPart(this.dateText(this.parsePickerDate(text))) }));
    },

    // forgetChanged drops the given dates the user has changed: from then on
    // the picker's own reading counts, even if it returns to the first one.
    forgetChanged(selectedDates) {
        const shown = selectedDates.map(date => this.shownPart(this.dateText(date)));
        this._given = this._given.filter(given => shown.includes(given.shown));
    },

    // shownPart cuts a date's text to what the picker shows and can change:
    // without its seconds, unless they are shown.
    shownPart(text) {
        return text.slice(0, this._config.enableSeconds ? 19 : 16);
    },

    // dateText writes a picker's date as the server does.
    dateText(date) {
        const day = `${this.padYear(date.getFullYear())}-${this.pad(date.getMonth() + 1)}-${this.pad(date.getDate())}`;
        const clock = `${this.pad(date.getHours())}:${this.pad(date.getMinutes())}:${this.pad(date.getSeconds())}.000`;
        // A time-only value is on year 1, a date-only one at midnight.
        if (this._config.noCalendar) return `0001-01-01T${clock}`;
        if (!this._config.enableTime) return `${day}T00:00:00.000`;
        return `${day}T${clock}`;
    },

    updateHiddenInputs(selectedDates) {
        this.noteDates();
        const container = this.$el;
        if (!container || !this.$refs.input) return;

        const existing = container.querySelectorAll(`input[type=hidden][name="${this.$refs.input.dataset.name}"]`);
        // A disabled or read-only picker cannot change its value. Keep the
        // server-rendered inputs: rebuilding them would drop `disabled` and
        // normalise the value (a date-only picker forces midnight), which the
        // server rejects as an edit to a non-editable field.
        if ((this.$refs.input.disabled || this.readOnly) && existing.length) return;
        existing.forEach(el => el.remove());

        if (!selectedDates || selectedDates.length === 0) {
            this.addHiddenInput('');
            return;
        }

        const given = [...this._given];
        selectedDates.forEach(date => {
            const text = this.dateText(date);
            const untouched = given.findIndex(({ shown }) => shown === this.shownPart(text));
            this.addHiddenInput(untouched === -1 ? text : given.splice(untouched, 1)[0].text);
        });
    },

    pad: (n) => n.toString().padStart(2, '0'),
    padYear: (n) => n.toString().padStart(4, '0'),

    addHiddenInput(value) {
        const input = document.createElement('input');
        input.type = 'hidden';
        input.name = this.$refs.input.dataset.name;
        if (this.isMultipleOrRange) input.dataset.iridiumMultiple = '';
        input.value = value;
        input.disabled = Boolean(this.$refs.input.disabled);
        this.$el.appendChild(input);
    },

});
