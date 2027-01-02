import { announcePopoverOpen, createPopoverPointerDistanceCloser, isDifferentPopover } from '../utils/popovers.js';
import { afterPress } from '../utils/after_press.js';
import { createFieldValuePayload, fieldValuesEqual, normalizeFieldValues } from '../utils/field_values.js';
import { loadDatePickerLocale } from '../utils/i18n.js';
import { RESYNC_EVENT, tellComponents } from '../utils/live_components.js';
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
    return config.noCalendar ? { ...limits, ...clockStart(config) } : limits;
}

// clockStart is the time a clock without a calendar starts at: its default, or
// the limit that lies past it. flatpickr would show the default, and change it
// to the limit as the clock closes.
function clockStart({ defaultHour = 12, defaultMinute = 0, minTime, maxTime }) {
    const minutes = (limit, none) => {
        const [, hour, minute] = /^(\d{1,2}):(\d{2})/.exec(limit) || [];
        return hour === undefined ? none : Number(hour) * 60 + Number(minute);
    };
    const start = Math.max(minutes(minTime, 0), Math.min(minutes(maxTime, 24 * 60), defaultHour * 60 + defaultMinute));
    return { defaultHour: Math.floor(start / 60), defaultMinute: start % 60 };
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

// typedInFull reports whether text typed into a picker says the day and the
// month its format shows. flatpickr takes the first of January for what is
// left out: 16 was 16 January, and 15 Decmber 2026 was 15 January. `months`
// are the names of the month the text was read as. The year can be left out
// at the end, and so can the time. "today" is flatpickr's own word.
export function typedInFull(typed, format, months) {
    if (typed === 'today') return true;
    const shown = format.replace(/\\./g, '');
    const numbers = shown.match(/[GHJSUWYdhijmnsuwy]/g) || [];
    const needed = Math.max(1, ...numbers.map((token, index) => 'Jdjmn'.includes(token) ? index + 1 : 1));
    if (numbersIn(typed).length < needed) return false;
    const text = typed.toLowerCase();
    return !/[FM]/.test(shown) || months.some(month => text.includes(month.toLowerCase()));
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
    // The limits of flatpickr's clock (see holdClock).
    _clockLimits: {},
    _defaultDate: null,
    _given: [],
    _destroyed: false,
    // Whether the box holds a date, or text that isn't one, which shows its
    // clear button.
    hasDates: false,
    // Text typed into the box that isn't a date the field takes, which is sent
    // as it is for the server to refuse, and what is wrong with it, or null.
    _unread: '',
    _problem: null,
    // The value the server knows (valueText): what it gave, or was told of.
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
        const keepTyping = this.typing();
        const hadUnread = this._unread !== '';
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
        const dates = edited || this._unread ? [...(this.fp?.selectedDates || [])] : this.serverDates();

        // flatpickr reads its settings once.
        if (this.fp && (reconfigured || this.lostParts())) this.rebuild(dates);
        else if (!edited && this.fp && !this._unread && (hadUnread || !this.shows(dates))) this.select(dates);
        this.markInput();
        if (!edited) {
            this.updateHiddenInputs(dates);
            this._known = this.valueText(dates);
        }
        this.showUnread();
        if (this._config.allowInput && !this.readOnly && !this.inputElement?.disabled) keepTyping?.();
        this.syncOwnInput();
        this.syncReadOnlyLock();

        return true;
    },

    // isTableFilter reports whether the picker is one of a table's filters,
    // which sends its dates to the table rather than to a form.
    isTableFilter() {
        return this.$refs?.input?.dataset?.tableFilterBroadcast === 'true';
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

    // valueText is the field's value to compare by: text the field can't take,
    // when the box holds some, or else the dates.
    valueText(dates) {
        return this._unread || this.datesText(dates);
    },

    // select shows dates the field holds, or was given by typing them.
    // flatpickr would drop one outside the limits, but a stored one is still
    // the field's value and an empty box would hide it. It also drops a typed
    // date with a time on one of the allowed days.
    select(dates, triggerChange = false) {
        this.holdClock(dates.length === 0);
        const settings = this.fp.config || {};
        const { allowInvalidPreload } = settings;
        settings.allowInvalidPreload = true;
        this.fp.setDate?.(dates, triggerChange);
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
            this._known = this.valueText(dates);
        });
        this.showUnread();

        this.followTable();
    },

    build(flatpickr, locale, dates, onReady = () => {}) {
        this.fp?.destroy();
        this.fp = null;
        this.fp = flatpickr(this.inputElement, {
            // flatpickr takes the day its script loaded for today.
            now: new Date(),
            ...pickerLimits(this._config),
            locale: this._config.locale || locale,
            defaultDate: dates,
            closeOnSelect: !this.isMultipleOrRange,
            clickOpens: false,
            // The box shows a time entered in the clock at once, and the form
            // has to hold it from then on: flatpickr reports it to onChange a
            // moment later, which can be after it closed, or after a quick
            // press on Save.
            onValueUpdate: (selectedDates) => {
                this._cleared = false;
                if (!this.readOnly) this.takeChoice(selectedDates);
            },
            onChange: (selectedDates) => {
                if (this.readOnly) {
                    this.restoreServerSelection(selectedDates);
                    return;
                }
                this._cleared = selectedDates.length === 0;
                if (this._cleared) this.holdClock(true);
                this.takeChoice(selectedDates);
                if (!this.isChoosing(selectedDates)) this.finalize(selectedDates);
            },
            onReady,
            onClose: (selectedDates) => {
                // As in closePicker, for the times flatpickr closes the
                // calendar itself.
                this.openRequestId++;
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

        // As the box is left, on Enter and on a press outside the calendar,
        // flatpickr hands setDate what the box holds, typed or not. readBox
        // reads what was typed; read again, 15 June shown without its year
        // would move to this year.
        const { fp } = this;
        const { setDate } = fp;
        fp.setDate = (dates, ...rest) => {
            if (this._config.allowInput && dates === fp._input?.value) return;
            setDate?.call(fp, dates, ...rest);
        };

        const { minDateHasTime, maxDateHasTime, config } = fp;
        this._clockLimits = { minDateHasTime, maxDateHasTime, minTime: config?.minTime, maxTime: config?.maxTime };
        for (const type of ['input', 'increment', 'click', 'keydown']) {
            fp.timeContainer?.addEventListener(type, event => {
                if (this.setsClock(event)) this.holdClock(false);
            }, true);
        }
        // flatpickr selects a pressed number of its clock, for typing to
        // replace it. One that was selected already got the cursor instead as
        // the press ended, and 14 typed into 09 made 0149.
        fp.timeContainer?.addEventListener('mouseup', event => event.preventDefault());

        const given = [].concat(dates ?? []);
        this.holdClock(given.length === 0);
        if (this.fp.selectedDates?.length < given.length) this.select(given);
        this.noteDates();
        // flatpickr gives a phone's own input the tabindex 1, which puts it
        // before everything else on the page.
        this.fp.mobileInput?.removeAttribute('tabindex');
        this.fp.altInput?.addEventListener('click', () => this.openPicker());
        this.fp.altInput?.addEventListener('keydown', event => this.handleInputKeydown(event));
        this.syncOwnInput();
        this.syncReadOnlyLock();
    },

    // holdClock has flatpickr keep its clock within the field's limits, or lets
    // it show any time. Kept within them, a time someone entered changed to the
    // limit without a word: under "no later than now", to when the form was
    // opened. So only a clock nobody has set is held, which then starts on a
    // time the field takes. The save checks any other against the limits as
    // they are by then.
    holdClock(held) {
        const { fp, _clockLimits: limits } = this;
        fp.minDateHasTime = held && Boolean(limits.minDateHasTime);
        fp.maxDateHasTime = held && Boolean(limits.maxDateHasTime);
        if (!limits.minTime && !limits.maxTime) return;
        fp.config.minTime = held ? limits.minTime : undefined;
        fp.config.maxTime = held ? limits.maxTime : undefined;
    },

    // setsClock reports whether an event in the clock enters a time: typing,
    // its arrows, the arrow keys, or its AM and PM.
    setsClock({ type, key, target }) {
        const half = target === this.fp.amPM;
        if (type === 'click') return half;
        if (type === 'keydown') return key === 'ArrowUp' || key === 'ArrowDown' || (half && key.length === 1);
        return true;
    },

    // takeChoice puts the dates the user chose in the form.
    takeChoice(selectedDates) {
        this.forgetUnread();
        this.forgetChanged(selectedDates);
        this.updateHiddenInputs(selectedDates);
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
        const dates = this._unread ? selectedDates : this.finalizeSelectedDates(selectedDates);
        this.updateHiddenInputs(dates);
        const value = this.valueText(dates);
        if (value === this._known) return;
        this._known = value;
        // A table goes on with the dates it was told of last.
        if (!this._unread) this.dispatchChange(dates);
        this.triggerHtmx();
    },

    // followTable has a filter's picker show what its table is filtered by,
    // which changes without the picker too: a table kept from an earlier visit,
    // a field elsewhere on the page that sets the filter, a clear.
    followTable() {
        const tableRoot = this.isTableFilter() && this.$el.closest('[data-table-root]');
        if (!tableRoot) return;
        const { name } = this.$refs.input.dataset;
        const current = () => {
            const tableState = tableRoot._x_dataStack?.[0] || tableRoot.__x?.$data;
            return tableState?.filters?.[name];
        };
        this.$watch(current, (value, previous) => {
            if (!fieldValuesEqual(value, previous)) this.showTableValue(value);
        });
        this.showTableValue(current());
    },

    // showTableValue has the picker show a value of its table, without telling
    // the table. One the picker wouldn't have written, such as an older link's,
    // stays as the server showed it.
    showTableValue(value) {
        const { fp } = this;
        if (!fp) return;
        const format = this.valueFormat();
        const texts = normalizeFieldValues(value);
        const dates = texts.map(text => this.normalizeDateForPicker(fp.parseDate(text, format)));
        if (dates.some((date, index) => !date || fp.formatDate(date, format) !== texts[index])) return;
        // One date is a range of that day.
        if (this.isRange && dates.length === 1) dates.push(dates[0]);
        if (this.shows(dates)) return;
        this.forgetUnread();
        this.select(dates);
        this.updateHiddenInputs(dates);
        this._known = this.valueText(dates);
    },

    // valueFormat is the format a table, or a field that listens, is told dates
    // in. The config has its own when the box shows a 12-hour clock.
    valueFormat() {
        return this._config.valueFormat || this._config.dateFormat || 'Y-m-d';
    },

    // empty clears the picker without telling the table, which asked for it.
    empty() {
        this.forgetUnread();
        this.holdClock(true);
        this.fp.clear(false);
        this.updateHiddenInputs([]);
        this._known = '';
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
                this.turnToToday();
                this.showAllowedMonth();
                this.fp.open();
            }
            this._pointerDistanceCloser?.start();
        });
    },

    // turnToToday brings a calendar made on an earlier day to this one, which it
    // would show as tomorrow. A limit such as "no later than today" is from
    // that day too, so its form is asked for again, as when its tab is shown
    // again.
    turnToToday() {
        const today = new Date();
        const { now = today } = this.fp;
        if (this._config.now !== undefined || now.toDateString() === today.toDateString()) return;
        this.fp.now = today;
        this.fp.jumpToDate();
        const form = this.$el.closest('form[data-syncable]');
        if (form) tellComponents({ type: RESYNC_EVENT }, [form]);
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
        this.hasDates = this.fp?.selectedDates?.length > 0 || this._unread !== '';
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

    // readBox reads what was typed into the box. flatpickr would take some text
    // as another date, and empty the box of the rest, and of a date the field
    // doesn't offer. Such text stays in the box until it is corrected, and is
    // the field's value, which the server refuses.
    readBox(event) {
        if (!this.endsTyping(event)) return;
        const { fp } = this;
        const typed = fp._input.value.trim();
        if (typed === this.boxText(fp.selectedDates)) {
            // Nothing was typed, or the text the box held before.
            if (!this._unread) return;
            this.forgetUnread();
            this.finalize(fp.selectedDates);
            return;
        }
        const { dates, problem } = this.readTyped(typed);
        if (problem === null) {
            this.select(dates, true);
            return;
        }
        this._unread = typed;
        this._problem = problem;
        afterPress(() => this.showProblem());
        if (event.type === 'keydown') {
            // Enter neither sends the form nor leaves the box.
            event.preventDefault();
            event.stopPropagation();
        }
        // Closing a calendar itself, flatpickr would write its clock's time
        // into the box.
        this.closePicker();
        this.finalize(fp.selectedDates);
    },

    // endsTyping reports whether an event is the end of typing into the box:
    // Enter, the box losing the focus, or a press outside an open calendar. A
    // press in the calendar takes the focus there; the box is read when that
    // is left.
    endsTyping({ type, key, target, relatedTarget }) {
        const { fp } = this;
        const box = fp?._input;
        if (!box || !this._config.allowInput || this.readOnly || fp.isMobile) return false;
        const calendar = fp.calendarContainer;
        if (type === 'keydown') return target === box && key === 'Enter';
        if (type === 'blur') return target === box && !calendar?.contains(relatedTarget);
        return fp.isOpen && !this._config.inline && target !== box && !calendar?.contains(target);
    },

    // readTyped reads text typed into the box as the dates it says, or gives
    // the problem with it: each part has to say in full the date it is read as
    // (typedAsShown, typedInFull), and the field has to offer that date. A time
    // is read on either clock, whichever the box shows: flatpickr takes 14:30
    // in a box that shows 2:30 PM, but drops the pm of 2:30 pm in one that
    // shows 14:30.
    readTyped(typed) {
        if (typed === '') return { dates: [], problem: null };
        const { fp } = this;
        const format = this.boxFormat().replace(/[hG]/g, 'H').replace(/\s*K\s*/, ' ').trim();
        const hasTime = format.includes('H');
        let problem = null;
        const dates = this.typedParts(typed).map((part, index) => {
            const said = hasTime ? typedIn24Hours(part, fp.l10n.amPM) : part;
            const date = said && fp.parseDate(said, format);
            const shown = date instanceof Date ? fp.formatDate(date, format) : '';
            const isDate = shown !== '' && typedAsShown(said, shown) &&
                typedInFull(said, format, ['F', 'M'].map(token => fp.formatDate(date, token))) &&
                // Of several dates none may hold another, nor a range a third.
                !(this.isMultipleOrRange && numbersIn(said).length > numbersIn(shown).length) && !(this.isRange && index > 1);
            problem ??= isDate ? this.refusalOf(date) : this.message('like', this.boxText(this.exampleDates()));
            return date;
        });
        return { dates, problem };
    },

    // typedParts splits typed text into its dates where the box joins them. A
    // display format can hold what joins them too: "June 15, 2026, June 18,
    // 2026" is two dates.
    typedParts(typed) {
        if (!this.isMultipleOrRange) return [typed];
        const separator = this.separator();
        const size = this.boxText([new Date()]).split(separator).length;
        const pieces = typed.split(separator);
        return pieces
            .map((_, index) => pieces.slice(index, index + size).join(separator).trim())
            .filter((_, index) => index % size === 0);
    },

    // refusalOf says why the field doesn't offer a date that was typed, or is
    // null when it does. A limit without a time takes its whole day, and a
    // picker of times has its limits on the clock, whatever the day.
    refusalOf(date) {
        const { config } = this.fp;
        const { minDateHasTime, maxDateHasTime, minTime, maxTime } = this._clockLimits;
        const clock = this.isTimeOnlyPicker();
        const compare = (limit, hasTime) => {
            const at = value => clock ? value.getHours() * 3600 + value.getMinutes() * 60 + value.getSeconds()
                : hasTime ? value.getTime() : new Date(value).setHours(0, 0, 0, 0);
            return limit ? at(date) - at(limit) : 0;
        };
        const min = clock ? minTime : config.minDate;
        const max = clock ? maxTime : config.maxDate;
        if (compare(min, minDateHasTime) < 0) return this.message('min', this.boxText([min]));
        if (compare(max, maxDateHasTime) > 0) return this.message('max', this.boxText([max]));
        return clock || this.fp.isEnabled(date) ? null : this.message('unavailable');
    },

    // message is one of the server's messages about typed text, with a date in
    // its place. A view of the app's own may give none: the server's answer
    // then says it.
    message(name, date = '') {
        const messages = JSON.parse(this.$el.dataset.pickerMessages || '{}');
        return (messages[name] || '').replace('%s', () => date);
    },

    // exampleDates are dates to show as an example. A 15th can't be taken for
    // a month.
    exampleDates() {
        const year = new Date().getFullYear();
        return [15, 18].slice(0, this.isMultipleOrRange ? 2 : 1).map(day => new Date(year, 11, day, 14, 30));
    },

    boxFormat() {
        const { config, _input: box, altInput } = this.fp;
        return box === altInput ? config.altFormat : config.dateFormat;
    },

    separator() {
        return this.isRange ? this.fp.l10n.rangeSeparator : this.fp.config.conjunction;
    },

    // boxText is what the box shows for some dates. flatpickr writes a range
    // of one day once.
    boxText(dates) {
        const shown = dates.map(date => this.fp.formatDate(date, this.boxFormat()));
        const once = this.isRange && !this._config.enableTime;
        return shown.filter((text, index) => !once || shown.indexOf(text) === index).join(this.separator());
    },

    // typing returns a function that puts the text being typed into the box
    // back, its cursor where it was, or null when nobody is typing.
    typing() {
        const box = this.fp?._input;
        if (!this._config.allowInput || !box || box !== globalThis.document?.activeElement) return null;
        const { value, selectionStart, selectionEnd } = box;
        if (value === this.boxText(this.fp.selectedDates)) return null;
        return () => {
            const { _input: shown } = this.fp;
            if (shown.value === value) return;
            shown.value = value;
            shown.setSelectionRange(selectionStart, selectionEnd);
        };
    },

    // showUnread puts text the field can't take back in the box, which the
    // picker shows its dates in once it is set up or changed, and says why.
    // The field's limits may have changed: text they allow now is taken.
    showUnread() {
        const text = this._unread;
        if (!this.fp || (!text && this._problem === null)) return;
        const { dates, problem } = text ? this.readTyped(text) : { problem: null };
        this._problem = problem;
        if (text && problem === null) {
            // As a choice of the user's, which a form keeps over the text the
            // server's answer still holds.
            this._unread = '';
            this.select(dates, true);
        } else if (text) {
            this.fp._input.value = text;
        }
        this.showProblem(text !== '');
    },

    forgetUnread() {
        if (!this._unread) return;
        this._unread = '';
        this._problem = null;
        afterPress(() => this.showProblem());
    },

    // showProblem says under the field what is wrong with the box's text, as
    // the server shows its messages, or takes that away. It stands in for the
    // server's own message about the text, which is there when an answer has
    // just `refused` it.
    showProblem(refused = false) {
        const { $el: root, inputElement: box, _problem: problem } = this;
        let message = root.querySelector('.ir-validation-message');
        const aboutText = message && (refused || message.dataset.pickerProblem !== undefined);
        if (problem === '' || (problem === null && !aboutText)) return;

        const id = `${box.id}-error`;
        const described = (box.getAttribute('aria-describedby') || '').split(/\s+/).filter(other => other && other !== id);
        if (problem === null) {
            message.remove();
            box.removeAttribute('aria-invalid');
        } else {
            if (!message) {
                message = document.createElement('div');
                message.className = 'ir-validation-message';
                root.querySelector('.ir-field-wrapper').after(message);
            }
            const text = document.createElement('p');
            text.id = id;
            text.className = 'ir-validation-message-primary';
            text.textContent = problem;
            message.replaceChildren(text);
            message.dataset.pickerProblem = '';
            box.setAttribute('aria-invalid', 'true');
            described.push(id);
        }
        if (described.length > 0) box.setAttribute('aria-describedby', described.join(' '));
        else box.removeAttribute('aria-describedby');
        this.syncOwnInput();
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
                if (this.fp?.isOpen) event.preventDefault();
                this.closePicker();
            }
        };

        window.addEventListener('iridium:popover-close-all', this._popoverCloseAllHandler);
        this._labelHandler = event => this.openFromLabel(event);
        this.$el.addEventListener('click', this._labelHandler);
        // In the capture phase, before flatpickr's listeners on the box and on
        // the document.
        this._typedHandler = event => this.readBox(event);
        for (const type of ['blur', 'keydown']) this.$el.addEventListener(type, this._typedHandler, true);
        window.addEventListener('pointerdown', this._typedHandler, true);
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
            for (const type of ['blur', 'keydown']) this.$el?.removeEventListener(type, this._typedHandler, true);
            window.removeEventListener('pointerdown', this._typedHandler, true);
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
            if (!this.isTableFilter()) return;
            if (isTableFilterClearFor(e, this.$el, input.dataset.name) && this.fp) this.empty();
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
        const text = date => this.fp?.formatDate
            ? this.fp.formatDate(date, this.valueFormat())
            : date.toISOString();
        const value = selectedDates.length === 0 ? ''
            : this._config.valueFormat ? text(selectedDates[0]) : inputEl.value;
        // Several dates, or a range's two, go out as a list: the input joins
        // a range with the locale's word for "to", which the server can't
        // split reliably.
        const broadcastValue = this.isMultipleOrRange ? selectedDates.map(text) : value;
        const detail = {
            ...createFieldValuePayload(inputEl.dataset.name, broadcastValue, this.isMultipleOrRange),
            dates: selectedDates,
        };

        if (this.isTableFilter()) {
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
    //
    // What it renders for a box that takes typing can also be text it refused.
    // A table isn't told of such text, so a filter's box keeps its own.
    rememberGiven() {
        if (!this.isTableFilter()) {
            this._unread = this.refusedText();
            if (this._unread) this._defaultDate = null;
        }
        const values = Array.isArray(this._defaultDate) ? this._defaultDate : String(this._defaultDate ?? '').split(',');
        this._given = values
            .map(value => String(value ?? '').trim())
            .filter(text => SERVER_DATE.test(text))
            .map(text => ({ text, shown: this.shownPart(this.dateText(this.parsePickerDate(text))) }));
    },

    // refusedText is text the server gave back instead of dates, or "".
    refusedText() {
        if (!this._config.allowInput) return '';
        const texts = [].concat(this._defaultDate ?? []).map(text => String(text ?? '').trim()).filter(text => text !== '');
        return texts.every(text => SERVER_DATE.test(text)) ? '' : texts.join(', ');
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

        if (this._unread) {
            this.addHiddenInput(this._unread);
            return;
        }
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
