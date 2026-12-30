import { onHtmxEvent } from '../utils/htmx_events.js';
import { appendFormConfirmation } from './form.js';

// The server remains the authority for form state. This coordinator only
// protects the handoff between the live DOM and an HTMX request: it keeps the
// last server-accepted snapshot, queues intent while a request is in flight,
// and restores edits that a response replaced or could not render.
//
// The sealed token is deliberately opaque to the browser. Keeping the full
// accepted draft in the server checkpoint lets hidden layouts preserve user
// input without exposing model defaults or turning the client into a second
// validation and persistence layer.
export const STATE_FIELD_NAME = '_iridium_state';
export const META_FIELD_NAME = '_iridium_meta';
export const REQUEST_ID_HEADER_NAME = 'X-Iridium-Request-ID';
export const SUBMISSION_META_PROTOCOL_VERSION = 1;

const internalNames = new Set([
    STATE_FIELD_NAME,
    META_FIELD_NAME,
    '_touched',
    '_iridium_confirmation',
]);

function structuralBookkeepingControl(control) {
    return Boolean(control?.dataset?.iridiumStructuralTrigger);
}

function controlsFor(form) {
    if (form?.elements) return Array.from(form.elements);
    return Array.from(form?.querySelectorAll?.('input[name], select[name], textarea[name]') || []);
}

function valueControl(control) {
    if (!control?.name || internalNames.has(control.name) || structuralBookkeepingControl(control)) return false;
    const tag = String(control.tagName || '').toLowerCase();
    const type = String(control.type || '').toLowerCase();
    return ['input', 'select', 'textarea'].includes(tag) &&
        !['button', 'submit', 'reset', 'image', 'file'].includes(type);
}

// The options of a disabled radio field are disabled by their fieldset, not
// by an attribute of their own.
function disabledControl(control) {
    return Boolean(control.disabled || control.matches?.(':disabled'));
}

function usableControl(control) {
    return valueControl(control) && !disabledControl(control);
}

// A control whose value the server refuses to change. The inputs that hold a
// widget's value have no attribute that says so: their field carries the mark.
const lockedField = '.ir-field-wrapper[data-disabled], .ir-field-wrapper[data-readonly], [data-picker-readonly]';

function lockedControl(control) {
    return disabledControl(control) || Boolean(control.readOnly || control.closest?.(lockedField));
}

function controlPath(control) {
    return control?.dataset?.name || control?.name || '';
}

function repeatedValueControl(control) {
    return control?.dataset?.iridiumMultiple === 'true' ||
        control?.dataset?.iridiumMultiple === '' ||
        control?.hasAttribute?.('data-iridium-multiple') ||
        // A group whose inputs a widget writes itself (an uploader's).
        Boolean(control?.closest?.('[data-iridium-multiple-values]'));
}

function repeaterStateKey(form, control) {
    const card = control?.closest?.('[data-repeater-card]');
    const itemID = card?.dataset?.repeaterItemId;
    if (!itemID) return '';

    const repeater = card.closest?.('[data-field-repeater]');
    const path = controlPath(control);
    const indexedPath = path.match(/^([^[]+)\[\d+\](.*)$/);
    const root = indexedPath?.[1] || repeater?.dataset?.repeaterName || path;
    const suffix = indexedPath?.[2] || '';
    return `${root}::${itemID}::${suffix}`;
}

// Numeric repeater indexes are a rendering detail. The accepted snapshot and
// the pending draft need an identity that survives reorder and removal.
export function controlStateKey(form, control) {
    return repeaterStateKey(form, control) || controlPath(control);
}

function sameValues(left = [], right = []) {
    return left.length === right.length && left.every((value, index) => value === right[index]);
}

function checkboxGroup(form, name) {
    return controlsFor(form).filter(control =>
        usableControl(control) &&
        String(control.type || '').toLowerCase() === 'checkbox' &&
        control.name === name,
    );
}

function controlValues(form, control) {
    const tag = String(control.tagName || '').toLowerCase();
    const type = String(control.type || '').toLowerCase();

    if (type === 'radio') return control.checked ? [String(control.value ?? '')] : [];
    if (type === 'checkbox') {
        const group = checkboxGroup(form, control.name);
        if (group.length === 1) return [control.checked ? String(control.value || 'true') : 'false'];
        return group.filter(item => item.checked).map(item => String(item.value || 'true'));
    }
    if (tag === 'select' && control.multiple) {
        return Array.from(control.selectedOptions || []).map(option => String(option.value ?? ''));
    }
    if (repeatedValueControl(control)) {
        const value = String(control.value ?? '');
        return value ? [value] : [];
    }
    return [String(control.value ?? '')];
}

export function snapshotFormState(form) {
    const snapshot = new Map();
    controlsFor(form).forEach(control => {
        if (!usableControl(control)) return;
        // The server never keeps or renders this control's value (a
        // password), so its value belongs to the browser: left out of every
        // snapshot, a response can't write the server's empty value over
        // what the user typed. The control is still sent with each request.
        if (control.dataset?.iridiumUnretained !== undefined) return;
        const key = controlStateKey(form, control);
        const values = controlValues(form, control);
        if (snapshot.has(key)) {
            const previous = snapshot.get(key);
            if (String(control.type || '').toLowerCase() === 'radio') {
                if (values.length) snapshot.set(key, values);
            } else if (String(control.type || '').toLowerCase() === 'checkbox') {
                const merged = [...new Set([...previous, ...values])];
                snapshot.set(key, merged);
            } else {
                snapshot.set(key, [...previous, ...values]);
            }
            return;
        }
        snapshot.set(key, values);
    });
    return snapshot;
}

// The form as the server rendered it. An upload field's files become controls
// only once the field has started, which is after the form's first snapshot.
function renderedSnapshot(form) {
    const snapshot = snapshotFormState(form);
    for (const field of form.querySelectorAll?.('[data-current-files][data-locked="false"]') || []) {
        snapshot.set(controlStateKey(form, field), JSON.parse(field.dataset.currentFiles).filter(Boolean));
    }
    return snapshot;
}

function snapshotEntries(snapshot) {
    if (snapshot instanceof Map) return snapshot.entries();
    return Object.entries(snapshot || {});
}

export function snapshotsEqual(left, right) {
    const leftEntries = Array.from(snapshotEntries(left));
    const rightEntries = new Map(snapshotEntries(right));
    if (leftEntries.length !== rightEntries.size) return false;
    return leftEntries.every(([name, values]) => sameValues(values, rightEntries.get(name) || []));
}

function newRequestID() {
    if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID();
    return `ir-${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
}

function setRequestHeader(headers, name, value) {
    if (!headers || !value) return;
    if (typeof headers.set === 'function') headers.set(name, value);
    else headers[name] = value;
}

export function buildFormMeta(form, touched = [], commands = []) {
    const pathsByKey = new Map();
    controlsFor(form).forEach(control => {
        if (!usableControl(control)) return;
        const key = controlStateKey(form, control);
        if (!pathsByKey.has(key)) pathsByKey.set(key, controlPath(control));
        if (!pathsByKey.has(controlPath(control))) pathsByKey.set(controlPath(control), controlPath(control));
    });
    const touchedPaths = Array.from(new Set(Array.from(touched || []).filter(Boolean)))
        .map(path => pathsByKey.get(String(path)))
        .filter(Boolean);
    return {
        version: SUBMISSION_META_PROTOCOL_VERSION,
        touched: touchedPaths,
        commands: commands.map(command => ({
            type: String(command.type || ''),
            path: String(command.path || ''),
            ...(command.item_id ? { item_id: String(command.item_id) } : {}),
            ...(command.order ? { order: Array.from(command.order, item => String(item)) } : {}),
        })),
    };
}

function appendCompleteControl(formData, control) {
    if (!control?.name || disabledControl(control) || structuralBookkeepingControl(control)) return;
    const name = String(control.name);
    const tag = String(control.tagName || '').toLowerCase();
    const type = String(control.type || '').toLowerCase();
    if (!['input', 'select', 'textarea'].includes(tag)) return;
    if (internalNames.has(name) || ['button', 'submit', 'reset', 'image'].includes(type)) return;
    // The server holds no value for a password, so one typed before the field
    // became read-only would look like a change to it.
    if (control.dataset?.iridiumUnretained !== undefined && lockedControl(control)) return;

    if (type === 'file') {
        Array.from(control.files || []).forEach(file => formData.append(name, file, file.name));
        return;
    }
    if (type === 'radio' && !control.checked) return;
    if (type === 'checkbox' && !control.checked) return;
    if (tag === 'select' && control.multiple) {
        Array.from(control.selectedOptions || []).forEach(option => {
            formData.append(name, String(option.value ?? ''));
        });
        return;
    }

    const value = String(control.value ?? '');
    // An empty repeated control adds no value, unless it stands for a clear
    // the field must send (an omitted upload field keeps its files).
    if (repeatedValueControl(control) && value === '' && control.dataset?.iridiumClear !== 'true') return;
    formData.append(name, type === 'checkbox' ? (value || 'true') : value);
}

function replaceCompleteControls(formData, form) {
    if (!formData?.append || !formData?.delete) return;
    const names = new Set();
    controlsFor(form).forEach(control => {
        const tag = String(control?.tagName || '').toLowerCase();
        if (control?.name && ['input', 'select', 'textarea'].includes(tag)) {
            names.add(String(control.name));
        }
    });
    names.forEach(name => formData.delete(name));
    controlsFor(form).forEach(control => appendCompleteControl(formData, control));
}

export function queueFormStateCommand(form, command) {
    if (!form || !command || !command.type || !command.path) return null;
    form.__iridiumFormStateCommands ||= [];
    const queued = {
        type: String(command.type),
        path: String(command.path),
        ...(command.item_id ? { item_id: String(command.item_id) } : {}),
        ...(command.order ? { order: Array.from(command.order, item => String(item)) } : {}),
    };
    // Of two orders of the same rows in a row, only the later one counts.
    const last = form.__iridiumFormStateCommands.at(-1);
    if (queued.type === 'reorder' && last?.type === 'reorder' && last.path === queued.path) {
        form.__iridiumFormStateCommands.pop();
    }
    form.__iridiumFormStateCommands.push(queued);
    return queued;
}

// The order last asked for a repeater's rows while the server hasn't answered
// yet, or null. The page can show an older one until it does.
export function pendingRowOrder(form, path) {
    const commands = [
        ...(form?.__iridiumFormStateCoordinator?.active?.commands || []),
        ...(form?.__iridiumFormStateCommands || []),
    ];
    return commands.filter(command => command.type === 'reorder' && command.path === path).pop()?.order || null;
}

function lockedControls(form) {
    const locked = new Map();
    controlsFor(form).forEach(control => {
        if (!valueControl(control) || !lockedControl(control)) return;
        const key = controlStateKey(form, control);
        if (!locked.has(key)) locked.set(key, []);
        locked.get(key).push(control);
    });
    return locked;
}

// What a rendered form holds in its locked controls.
export function lockedValues(form) {
    const values = new Map();
    lockedControls(form).forEach((controls, key) => {
        values.set(key, controls.map(control => ({
            value: control.value,
            checked: control.checked,
            selected: Array.from(control.options || [], option => option.selected),
        })));
    });
    return values;
}

// The server refuses a changed value in a locked field. An edit made while
// the request that locked the field was running is dropped, and the field
// shows what the response holds.
function dropLockedEdits(form, rendered, pending) {
    lockedControls(form).forEach((controls, key) => {
        pending.delete(key);
        // Inputs a widget makes have no counterpart in the response: the
        // widget takes over the response's state itself.
        const values = rendered?.get(key) || [];
        if (values.length !== controls.length) return;
        controls.forEach((control, index) => {
            if (control.dataset?.iridiumUnretained !== undefined) return;
            const { value, checked, selected } = values[index];
            if (selected.length) {
                Array.from(control.options || []).forEach((option, at) => { option.selected = Boolean(selected[at]); });
                return;
            }
            control.value = value;
            control.checked = checked;
        });
    });
}

function cloneSnapshot(snapshot) {
    const copy = new Map();
    for (const [name, values] of snapshotEntries(snapshot)) {
        copy.set(name, Array.from(values || [], value => String(value)));
    }
    return copy;
}

function snapshotsChangedSince(current, previous) {
    const changed = new Map();
    for (const [name, values] of snapshotEntries(current)) {
        const before = previous?.get?.(name) || [];
        if (!sameValues(values, before)) changed.set(name, Array.from(values));
    }
    return changed;
}

function mergeSnapshotChanges(target, additions) {
    for (const [name, values] of snapshotEntries(additions)) {
        target.set(name, Array.from(values || [], value => String(value)));
    }
    return target;
}

function commandKey(command) {
    return JSON.stringify({
        type: String(command?.type || ''),
        path: String(command?.path || ''),
        item_id: command?.item_id ? String(command.item_id) : null,
        order: command?.order ? Array.from(command.order, item => String(item)) : null,
    });
}

function removeAcknowledgedCommands(commands, acknowledged) {
    const remaining = Array.from(commands || []);
    for (const command of acknowledged || []) {
        const key = commandKey(command);
        const index = remaining.findIndex(candidate => commandKey(candidate) === key);
        if (index >= 0) remaining.splice(index, 1);
    }
    return remaining;
}

// The queue left once the server accepted a request. A request that claimed
// its commands at dispatch already took them out, so an equal command still
// queued is a later click: another add or duplicate must still be sent, while
// a second remove of the same row or the same reorder would only be refused
// or do nothing.
function commandsAfterAccepted(commands, request) {
    if (!request?.commandsClaimed) return removeAcknowledgedCommands(commands, request?.commands);
    const settled = new Set(Array.from(request.commands || [])
        .filter(command => command.type === 'remove' || command.type === 'reorder')
        .map(commandKey));
    return Array.from(commands || []).filter(command => !settled.has(commandKey(command)));
}

function connected(element) {
    return Boolean(element) && element.isConnected !== false;
}

function stateInputFor(form) {
    return controlsFor(form).find(control => control.name === STATE_FIELD_NAME) ||
        Array.from(form?.querySelectorAll?.('input[name]') || [])
            .find(input => input.name === STATE_FIELD_NAME);
}

function stateCarrierFor(form) {
    const local = form?.querySelector?.('[data-iridium-state-carrier][data-iridium-state-token]') ||
        form?.querySelector?.('[data-iridium-state-carrier]');
    if (local) return local;

    const formID = form?.id;
    if (!formID || !globalThis.document?.querySelectorAll) return null;
    return Array.from(globalThis.document.querySelectorAll('[data-iridium-state-carrier]'))
        .find(carrier => carrier.dataset?.iridiumStateFeid === formID) || null;
}

function formStateToken(form) {
    const input = stateInputFor(form);
    if (input?.value) return input.value;

    const token = stateCarrierFor(form)?.dataset?.iridiumStateToken || '';
    if (input && token) input.value = token;
    return token;
}

function renderedFormCheckpoint(form) {
    const carrier = stateCarrierFor(form);
    const revision = Number(form?.dataset?.iridiumStateRevision || carrier?.dataset?.iridiumStateRevision || 0);
    return {
        token: formStateToken(form),
        revision: Number.isSafeInteger(revision) ? revision : 0,
        draftID: form?.dataset?.iridiumStateDraft || carrier?.dataset?.iridiumStateDraft || '',
        dirty: (form?.dataset?.iridiumStateDirty || carrier?.dataset?.iridiumStateDirty) === 'true',
    };
}

function formForContext(ctx) {
    const source = ctx?.sourceElement;
    const requestForm = ctx?.request?.form;
    if (requestForm?.tagName?.toLowerCase?.() === 'form') return requestForm;
    if (source?.matches?.('form')) return source;
    return source?.closest?.('form') || ctx?.target?.closest?.('form') ||
        (ctx?.target?.matches?.('form') ? ctx.target : null);
}

function requestMethod(ctx) {
    return String(ctx?.request?.method || '').toUpperCase();
}

function stateRequestForContext(ctx, form) {
    if (!form || !formStateToken(form)) return false;
    const method = requestMethod(ctx);
    if (method === 'GET' || method === 'HEAD' || method === 'DELETE') return false;

    const source = ctx?.sourceElement;
    const eventType = String(ctx?.sourceEvent?.type || '');
    const target = ctx?.target || ctx?.request?.form;
    return source === form || eventType === 'submit' ||
        Boolean(source?.dataset?.iridiumLiveField) ||
        Boolean(source?.dataset?.iridiumStructuralTrigger) ||
        target === form || target?.matches?.('form');
}

function requestKind(ctx, form) {
    const source = ctx?.sourceElement;
    const eventType = String(ctx?.sourceEvent?.type || '');
    if (source === form || source?.matches?.('form') || eventType === 'submit') return 'submit';
    return 'live';
}

function requestIntent(ctx, form) {
    const source = ctx?.sourceElement;
    const kind = requestKind(ctx, form);
    const eventType = String(ctx?.sourceEvent?.type || '') ||
        (kind === 'submit' ? 'submit' : source?.dataset?.iridiumStructuralTrigger
            ? 'iridium-repeater-update'
            : 'change');
    return {
        kind,
        eventType,
        source,
        field: source?.dataset?.iridiumLiveField || source?.name || '',
        submitter: ctx?.sourceEvent?.submitter || null,
    };
}

// Structural commands are re-sent after a failure only when the request may
// not have reached the server or failed on its side. A refusal (4xx) is final:
// the command is out of date (e.g. a row already removed) or not allowed.
function commandsWorthRetrying(status) {
    if (!status || status === 408 || status === 429) return true;
    return status < 400 || status >= 500;
}

function responseNeedsSwap(ctx) {
	const status = Number(ctx?.response?.status || 0);
	const validation = ctx?.response?.headers?.get?.('X-Iridium-Validation') === 'true';
	const acceptedStatus = (status >= 200 && status < 300) || (status === 422 && validation);
	if (!acceptedStatus) return false;
	const headers = ctx?.response?.headers;
	if (headers?.get?.('HX-Redirect') || headers?.get?.('HX-Location') || headers?.get?.('HX-Refresh') === 'true') {
		return false;
	}
	const reswap = String(ctx?.response?.headers?.get?.('HX-Reswap') || ctx?.swap || '').toLowerCase();
	return reswap !== 'none';
}

// Where a caret belongs once a value is replaced: text the two values share
// before it keeps its offset, text they share after it keeps its distance from
// the end, and anything else puts it after the text that changed.
export function caretAfterChange(before, after, offset) {
    if (before === after) return offset;
    let prefix = 0;
    while (prefix < before.length && prefix < after.length && before[prefix] === after[prefix]) prefix++;
    if (offset <= prefix) return offset;
    let suffix = 0;
    while (suffix < before.length - prefix && suffix < after.length - prefix &&
        before[before.length - 1 - suffix] === after[after.length - 1 - suffix]) suffix++;
    if (before.length - offset <= suffix) return after.length - (before.length - offset);
    return after.length - suffix;
}

// Writing a control's value moves its caret to the end when the value changes,
// so a hook that rewrites a field (upper case, say) sent the rest of a word
// typed in the middle of it to the end. The field being typed in keeps its caret.
function keepingCaret(form, write) {
    const active = globalThis.document?.activeElement;
    if (!active || !controlsFor(form).includes(active)) return write();
    let before, start, end;
    try {
        before = String(active.value ?? '');
        start = active.selectionStart;
        end = active.selectionEnd;
    } catch (_) {
        return write();
    }
    if (start == null || end == null) return write();
    const result = write();
    const after = String(active.value ?? '');
    const nextStart = caretAfterChange(before, after, start);
    const nextEnd = caretAfterChange(before, after, end);
    if (active.selectionStart !== nextStart || active.selectionEnd !== nextEnd) {
        try { active.setSelectionRange(nextStart, nextEnd, active.selectionDirection); } catch (_) {}
    }
    return result;
}

// A text input is saved without the spaces around its text, and one for whole
// numbers as its digits. The box being typed in keeps what it holds: the space
// between two words comes last for a moment, and so does the 1 of 1e12.
function typingAround(control, value) {
    if (control !== globalThis.document?.activeElement ||
        String(control.tagName || '').toLowerCase() !== 'input') return false;
    const typed = String(control.value ?? '').trim();
    return typed === value ||
        (control.type === 'number' && typed !== '' && value !== '' && Number(typed) === Number(value));
}

function applySnapshotValues(form, snapshot) {
    if (!form || !snapshot) return new Map(snapshotEntries(snapshot));
    const unapplied = new Map();
    for (const [key, values] of snapshotEntries(snapshot)) {
        const controls = controlsFor(form).filter(control =>
            usableControl(control) && controlStateKey(form, control) === key,
        );
        if (controls.length === 0) {
            unapplied.set(key, Array.from(values));
            continue;
        }

        const first = controls[0];
        if (repeatedValueControl(first) && values.length > controls.length) {
            // Do not partially restore a repeated hidden-input field. The
            // missing controls may be created by Alpine after the morph; keep
            // the complete field value for the recovery pass instead.
            unapplied.set(key, Array.from(values));
            continue;
        }
        const type = String(first.type || '').toLowerCase();
        if (type === 'radio') {
            const selected = String(values[0] ?? '');
            controls.forEach(control => { control.checked = String(control.value ?? '') === selected; });
        } else if (type === 'checkbox') {
            const grouped = controls.length > 1;
            const selected = new Set(values.map(value => String(value)));
            controls.forEach(control => {
                const value = String(control.value || 'true');
                control.checked = grouped ? selected.has(value) : selected.has('true') || selected.has(value);
            });
        } else if (String(first.tagName || '').toLowerCase() === 'select' && first.multiple) {
            const selected = new Set(values.map(value => String(value)));
            controls.forEach(control => {
                Array.from(control.options || []).forEach(option => {
                    option.selected = selected.has(String(option.value ?? ''));
                });
            });
        } else {
            controls.forEach((control, index) => {
                const value = String(values[index] ?? '');
                if (!typingAround(control, value)) control.value = value;
            });
        }
    }
    return unapplied;
}

// Puts the value in the control's markup, the one the server rendered, in
// place of the one the user typed or chose.
function showRenderedValue(control) {
    const type = String(control.type || '').toLowerCase();
    if (type === 'checkbox' || type === 'radio') {
        control.checked = control.defaultChecked;
    } else if (String(control.tagName || '').toLowerCase() === 'select') {
        Array.from(control.options || []).forEach(option => { option.selected = option.defaultSelected; });
    } else if (control.value !== control.defaultValue) {
        control.value = control.defaultValue;
    }
}

export function beginFormStateUpload(form) {
    if (!form) return () => {};
    form.__iridiumPendingUploads ||= new Set();
    let release;
    const promise = new Promise(resolve => { release = resolve; });
    form.__iridiumPendingUploads.add(promise);
    let released = false;
    return () => {
        if (released) return;
        released = true;
        form.__iridiumPendingUploads.delete(promise);
        release();
    };
}

function waitForFormStateUploads(form) {
    const pending = Array.from(form?.__iridiumPendingUploads || []);
    if (!pending.length) return Promise.resolve();
    // An upload can hand over to the next stage of the same file (a picked
    // file to the one FilePond lists), so the set is read again each time.
    return Promise.all(pending).then(() => waitForFormStateUploads(form));
}

function intentSource(form, intent) {
    if (connected(intent?.source) && intent.source.getAttribute?.('hx-post')) return intent.source;
    // A live request is tied to the field that produced it. Falling back to a
    // form-level POST can turn a queued refresh into an unintended save.
    if (intent?.kind !== 'submit') return null;
    const candidates = [
        form,
        ...controlsFor(form),
        ...Array.from(form?.querySelectorAll?.('[hx-post], [data-iridium-live-field], [data-iridium-structural-trigger]') || []),
    ];
    return candidates.find(candidate => {
        if (!connected(candidate) || !candidate.getAttribute?.('hx-post')) return false;
        if (!intent?.field) return true;
        return candidate.dataset?.iridiumLiveField === intent.field ||
            candidate.name === intent.field ||
            candidate.dataset?.iridiumStructuralTrigger === intent.field;
    }) || candidates.find(candidate => connected(candidate) && candidate.getAttribute?.('hx-post')) || null;
}

function dispatchEventFor(type, submitter) {
    if (typeof globalThis.Event !== 'function') return { type, submitter };
    const event = new globalThis.Event(type, { bubbles: true, cancelable: true });
    if (submitter) {
        try { Object.defineProperty(event, 'submitter', { value: submitter }); } catch (_) {}
    }
    return event;
}

function responseState(responseText) {
    if (!responseText || typeof globalThis.DOMParser !== 'function') return null;
    const responseDocument = new globalThis.DOMParser().parseFromString(responseText, 'text/html');
    const stateInput = Array.from(responseDocument.querySelectorAll('input[name]'))
        .find(input => input.name === STATE_FIELD_NAME && input.value);
    const carrier = responseDocument.querySelector('[data-iridium-state-carrier][data-iridium-state-token]');
    const token = stateInput?.value || carrier?.dataset?.iridiumStateToken || '';
    if (!token) return null;
    const responseForm = stateInput?.closest('form') || carrier?.closest('form') ||
        (carrier?.dataset?.iridiumStateFeid ? responseDocument.getElementById(carrier.dataset.iridiumStateFeid) : null);
    const revision = Number(responseForm?.dataset?.iridiumStateRevision || carrier?.dataset?.iridiumStateRevision || 0);
    return {
        token,
        revision: Number.isSafeInteger(revision) ? revision : 0,
        formID: responseForm?.id || carrier?.dataset?.iridiumStateFeid || '',
        draftID: responseForm?.dataset?.iridiumStateDraft || carrier?.dataset?.iridiumStateDraft || '',
        dirty: (responseForm?.dataset?.iridiumStateDirty || carrier?.dataset?.iridiumStateDirty) === 'true',
        snapshot: responseForm ? snapshotFormState(responseForm) : null,
        locked: responseForm ? lockedValues(responseForm) : null,
    };
}

export function createFormStateCoordinator(form) {
    if (!form) return null;
    if (form.__iridiumFormStateCoordinator) {
        form.__iridiumFormStateCoordinator.reconcileRenderedCheckpoint?.();
        return form.__iridiumFormStateCoordinator;
    }

    // A form can change while a live request is running. Separating the last
    // accepted snapshot from the current DOM is what lets us identify edits
    // made after dispatch and carry them into the next request.
    const coordinator = {
        form,
        acceptedSnapshot: renderedSnapshot(form),
        acceptedRevision: Number(form.dataset?.iridiumStateRevision || 0),
        draftID: form.dataset?.iridiumStateDraft || '',
        acceptedServerDirty: form.dataset?.iridiumStateDirty === 'true',
        touchedStable: form.__iridiumFormStateTouchedStable || new Set(),
        _pendingIntent: null,
        // A save waits while another request runs and while uploads finish;
        // submitAwaitingUploads covers the second wait.
        submitAwaitingUploads: false,
        pendingFlushScheduled: false,
        pendingDispatch: false,
        active: null,
        requests: new Map(),
        settledRestoration: null,
        // The state keys of the fields edited since the last save; null
        // before one. See showFreshForm.
        editedSinceSave: null,
        // Set while a saved form waits for the page reload that brings its
        // fresh draft. See awaitFreshDraft.
        freshDraftWait: null,
        listeners: [],

        prepareRequest(formData, ctx, kind = requestKind(ctx, form)) {
            const token = formStateToken(form);
            if (!token || !formData?.set) return null;
            const touched = this.touchedStable.size
                ? this.touchedStable
                : (form.__iridiumFormStateTouched || new Set());
            const commands = Array.from(form.__iridiumFormStateCommands || []);
            const sentSnapshot = snapshotFormState(this.form);
            // Rebuild the complete control set at dispatch time. HTMX may have
            // created the request body before it was queued, so an old body
            // would otherwise lose edits made while another request runs.
            replaceCompleteControls(formData, this.form);
            formData.set(STATE_FIELD_NAME, token);
            formData.set(META_FIELD_NAME, JSON.stringify(buildFormMeta(this.form, touched, commands)));
            appendFormConfirmation(form, formData);
            const request = {
                requestID: newRequestID(),
                commands,
                sentSnapshot,
                intent: requestIntent(ctx, form),
                kind,
                accepted: null,
                pendingSnapshot: new Map(),
                waitingForSwap: false,
                completed: false,
                lockedControls: [],
            };
            setRequestHeader(ctx?.request?.headers, REQUEST_ID_HEADER_NAME, request.requestID);
            if (ctx) this.requests.set(ctx, request);
            this.active = request;
            return request;
        },

        get pendingIntent() { return this._pendingIntent; },
        set pendingIntent(intent) {
            this._pendingIntent = intent;
            this.markQueuedSubmit();
        },

        // The form is marked while a save waits to be sent, not only once
        // its request starts.
        markQueuedSubmit() {
            if (!form.dataset) return;
            if (this._pendingIntent?.kind === 'submit' || this.submitAwaitingUploads) {
                form.dataset.iridiumStateSubmitQueued = 'true';
            } else {
                delete form.dataset.iridiumStateSubmitQueued;
            }
        },

        // Tells the form's component that a save waits for uploads, or no
        // longer does. The time stays on the form for a component that Alpine
        // sets up meanwhile.
        noteUploadsWait(waiting) {
            if (waiting) form.__iridiumUploadsWaitSince = Date.now();
            else if (form.__iridiumUploadsWaitSince) delete form.__iridiumUploadsWaitSince;
            else return;
            form.dispatchEvent?.(new CustomEvent('iridium:form-uploads-wait'));
        },

        clearQueuedSubmit() {
            this.submitAwaitingUploads = false;
            this.markQueuedSubmit();
        },

        queueIntent(intent) {
            if (!intent) return;
            if (intent.kind === 'submit') {
                this.pendingIntent = intent;
                return;
            }
            if (this.pendingIntent?.kind === 'submit') return;
            // The DOM is the pending draft. One latest trigger is enough to send
            // every changed field, while the command array keeps structural order.
            this.pendingIntent = intent;
        },

        noteLocalEdit(event) {
            const target = event?.target;
            // Display-only controls (e.g. the date picker's visible input,
            // which carries data-name but no form name) still mark a touched
            // path; their hidden submission controls share the same identity.
            const key = controlStateKey(form, target);
            if (key && !internalNames.has(key) && !structuralBookkeepingControl(target)) {
                this.touchedStable.add(key);
                form.__iridiumFormStateTouchedStable = this.touchedStable;
                if (this.settledRestoration) this.settledRestoration.edited.add(key);
                // Only on input: a change event can come after a save, for
                // typing that the save took.
                if (event.type === 'input') {
                    this.editedSinceSave?.add(key);
                    this.freshDraftWait?.edited.add(key);
                }
            }
            // Edits are not requests. A live control's own HTMX trigger is
            // held by onConfigRequest while another request runs; any other
            // edit stays in the DOM, survives the response via the pending
            // snapshot, and travels with the next request. Replaying it
            // through another field's trigger would name the wrong field.
        },

        // Whether the form holds something that isn't saved: the server's
        // draft has changes, or something was typed since it was sent. A
        // password is in no snapshot: one that is there was just typed.
        hasUnsavedEdits() {
            return this.acceptedServerDirty
                || snapshotsChangedSince(snapshotFormState(form), this.acceptedSnapshot).size > 0
                || controlsFor(form).some(control => control.dataset?.iridiumUnretained !== undefined && control.value !== '');
        },

        lockForSubmit(request) {
            if (!request || request.kind !== 'submit' || request.lockedControls.length) return;
            request.lockedControls = controlsFor(form).filter(control => {
                if (!control || internalNames.has(control.name) || control.disabled) return false;
                const type = String(control.type || '').toLowerCase();
                return usableControl(control) || ['submit', 'button'].includes(type);
            });
            // A control loses focus when it is disabled. The one that had it
            // takes it back when the request ends (unlockRequest).
            const focused = globalThis.document?.activeElement;
            if (request.lockedControls.includes(focused)) request.focusedControl = focused;
            request.lockedControls.forEach(control => { control.disabled = true; });
            if (form.dataset) form.dataset.iridiumStateSubmitting = 'true';
            this.clearQueuedSubmit();
        },

        unlockRequest(request) {
            request?.lockedControls?.forEach(control => { control.disabled = false; });
            if (form.dataset) delete form.dataset.iridiumStateSubmitting;
            // Unless something took focus meanwhile, such as the page's heading
            // after a save or the first field a save refused.
            const focused = request?.focusedControl;
            if (request) request.focusedControl = null;
            const active = globalThis.document?.activeElement;
            if (focused?.isConnected && !focused.disabled && (!active || active === globalThis.document.body)) {
                focused.focus?.({ preventScroll: true });
            }
        },

        // Ends a settled request: unlocks the form and lets the next one run.
        releaseRequest(request) {
            request.completed = true;
            this.unlockRequest(request);
            if (this.active === request) this.active = null;
            for (const [ctx, current] of this.requests) {
                if (current === request) this.requests.delete(ctx);
            }
        },

        // A saved form that stays on its page is morphed into a new draft,
        // and a morph changes a control's markup, not what the user typed in
        // it. The save took those values: show the new draft's, except in a
        // field the user has edited since. A form given a new draft without
        // a save (an action reloaded the page) keeps what the user typed.
        //
        // A create form's new draft is a fresh form for the next record. A
        // morph keeps what a layout remembers too, such as a wizard's step,
        // so iridium:form-fresh tells the layouts to start over. Not while
        // the user is typing in the form: that keeps them where they are.
        showFreshForm() {
            const edited = this.editedSinceSave;
            if (!edited) return;
            const { draftID } = renderedFormCheckpoint(form);
            if (!draftID || draftID === this.draftID) return;
            this.editedSinceSave = null;
            controlsFor(form).forEach(control => {
                if (valueControl(control) && !edited.has(controlStateKey(form, control))) showRenderedValue(control);
            });
            // Those were touched in the saved draft and are blank here. A
            // request that edits no field would name them, and the server
            // would report the required ones.
            delete form.__iridiumFormStateTouched;
            if (edited.size) return;
            form.dispatchEvent?.(new CustomEvent('iridium:form-saved'));
            if (form.dataset?.iridiumStateCreates === 'true') form.dispatchEvent?.(new CustomEvent('iridium:form-fresh'));
        },

        // A save answered with HX-Location used up the form's draft: the
        // server refuses its token from then on. The page reload that follows
        // brings the fresh draft, and until it is in, each request for the
        // form waits for it. A request queued during the save is dropped:
        // the save sent what it was for.
        awaitFreshDraft(save) {
            this.stopWaitingForFreshDraft();
            if (!globalThis.document?.body?.addEventListener) return;
            this.pendingIntent = null;
            // edited holds the state keys of the fields typed in meanwhile.
            const wait = { save, draftID: this.draftID, reload: null, edited: new Set() };
            // htmx starts the reload as it reads the save's response, before
            // the save's request ends: a GET whose target holds the form.
            const stopStarted = onHtmxEvent('htmx:config:request', event => {
                const ctx = event.detail?.ctx;
                if (requestMethod(ctx) !== 'GET' || !ctx.target?.contains?.(form)) return;
                wait.reload = ctx;
                stopStarted();
            });
            const stopFinished = onHtmxEvent('htmx:finally:request', event => {
                const ctx = event.detail?.ctx;
                if (ctx === save) {
                    stopStarted();
                    // Nothing reloads the form, so no fresh draft is coming.
                    if (!wait.reload) this.stopWaitingForFreshDraft(true);
                    return;
                }
                if (ctx !== wait.reload) return;
                // A new draft is taken over by reconcileRenderedCheckpoint.
                // Without one (the reload failed), the held request is sent,
                // and the server says why the form cannot continue.
                if (!connected(form)) this.stopWaitingForFreshDraft();
                else if (renderedFormCheckpoint(form).draftID === wait.draftID) this.stopWaitingForFreshDraft(true);
            });
            wait.stop = () => {
                stopStarted();
                stopFinished();
            };
            this.freshDraftWait = wait;
        },

        // Lets the form's requests through again; with send, the one held
        // for the fresh draft as well.
        stopWaitingForFreshDraft(send = false) {
            const wait = this.freshDraftWait;
            if (!wait) return;
            this.freshDraftWait = null;
            wait.stop();
            if (send) this.schedulePendingFlush();
        },

        // The fresh draft lacks what the user typed while it loaded, which
        // the form kept (showFreshForm): those fields are unsaved and touched
        // in it, and the request held for the fresh draft is sent to carry
        // them. With nothing typed, that request was for the saved draft (a
        // second click on Submit), so it is dropped.
        resumeAfterFreshDraft(wait, held) {
            this.stopWaitingForFreshDraft();
            wait.edited.forEach(key => this.acceptedSnapshot.delete(key));
            this.touchedStable = new Set(wait.edited);
            form.__iridiumFormStateTouchedStable = this.touchedStable;
            if (!held || !wait.edited.size) return;
            this.pendingIntent = held;
            this.schedulePendingFlush();
        },

        reconcileRenderedCheckpoint() {
            if (this.active || this.requests.size) return false;
            const checkpoint = renderedFormCheckpoint(form);
            const draftChanged = Boolean(checkpoint.draftID && checkpoint.draftID !== this.draftID);
            const revisionAdvanced = checkpoint.revision > this.acceptedRevision;
            if (!checkpoint.token || (!draftChanged && !revisionAdvanced)) return false;
            // Only the fresh draft ends the wait for it.
            const wait = this.freshDraftWait;
            if (wait && !draftChanged) return false;
            const held = this.pendingIntent;

            // A successful form action can reload its page through HTMX while
            // morphing preserves the original form node. The server-rendered
            // checkpoint now defines a new draft, so stale local commands and
            // recovery state must not cross that draft boundary.
            this.acceptedSnapshot = renderedSnapshot(form);
            this.acceptedRevision = checkpoint.revision;
            this.draftID = checkpoint.draftID || this.draftID;
            this.acceptedServerDirty = checkpoint.dirty;
            this.touchedStable = new Set();
            this.pendingIntent = null;
            this.pendingDispatch = false;
            this.settledRestoration = null;
            form.__iridiumFormStateTouchedStable = this.touchedStable;
            delete form.__iridiumFormStateCommands;
            delete form.__iridiumFormStateRecovery;
            if (form.dataset) delete form.dataset.iridiumStateRecovery;
            if (wait) this.resumeAfterFreshDraft(wait, held);
            return true;
        },

        claimRequestCommands(request) {
            if (!request || request.commandsClaimed || !request.commands.length) return;
            const remaining = removeAcknowledgedCommands(form.__iridiumFormStateCommands, request.commands);
            if (remaining.length) form.__iridiumFormStateCommands = remaining;
            else delete form.__iridiumFormStateCommands;
            request.commandsClaimed = true;
        },

        acceptResponse(responseText, ctx) {
            const accepted = responseState(responseText);
            if (!accepted) return false;
            if (accepted.revision <= this.acceptedRevision) return false;
            if (accepted.formID && form.id && accepted.formID !== form.id) return false;
            if (accepted.draftID && this.draftID && accepted.draftID !== this.draftID) return false;

            const request = (ctx && this.requests.get(ctx)) || this.active;
            const sentSnapshot = request?.sentSnapshot || this.acceptedSnapshot;
            // Only the response checkpoint advances the accepted baseline.
            // Values changed after dispatch remain pending and are reapplied
            // after the response swap instead of being silently discarded.
            const pendingSnapshot = snapshotsChangedSince(snapshotFormState(form), sentSnapshot);
            this.acceptedSnapshot = cloneSnapshot(this.acceptedSnapshot);
            const responseSnapshot = accepted.snapshot || sentSnapshot;
            for (const [name, values] of snapshotEntries(responseSnapshot)) {
                this.acceptedSnapshot.set(name, Array.from(values));
            }
            if (request) {
                request.accepted = accepted;
                request.pendingSnapshot = pendingSnapshot;
                request.waitingForSwap = responseNeedsSwap(ctx);
                request.draftID = accepted.draftID || this.draftID;
            }

            const input = stateInputFor(form);
            if (input) input.value = accepted.token;
            const carrier = stateCarrierFor(form);
            if (carrier) {
                carrier.dataset.iridiumStateToken = accepted.token;
                carrier.dataset.iridiumStateRevision = String(accepted.revision);
                if (accepted.draftID) carrier.dataset.iridiumStateDraft = accepted.draftID;
            }
            this.acceptedRevision = accepted.revision;
            this.draftID = accepted.draftID || this.draftID;
            this.acceptedServerDirty = accepted.dirty;
            if (form.dataset) {
                form.dataset.iridiumStateRevision = String(accepted.revision);
                if (this.draftID) form.dataset.iridiumStateDraft = this.draftID;
                form.dataset.iridiumStateDirty = accepted.dirty ? 'true' : 'false';
            }
            return true;
        },

        // A submit answered with a new draft of the form saved the one it
        // sent: the response is the fresh form, which takes over once it is
        // swapped in.
        acceptFreshDraft(responseText, request) {
            const fresh = request.kind === 'submit' ? responseState(responseText) : null;
            if (!fresh?.draftID || !this.draftID || fresh.draftID === this.draftID) return false;
            if (fresh.formID && form.id && fresh.formID !== form.id) return false;
            this.editedSinceSave = new Set();
            this.releaseRequest(request);
            return true;
        },

        installAccepted(responseText, ctx) {
            if (!this.acceptResponse(responseText, ctx)) return false;
            const request = (ctx && this.requests.get(ctx)) || null;
            if (request) this.finishAccepted(request, ctx, false);
            return true;
        },

        emitRecovery(reason, request) {
            form.dispatchEvent?.(new CustomEvent('iridium:form-state-recovery-required', {
                bubbles: true,
                detail: { form, reason, requestID: request?.requestID || '' },
            }));
        },

        recoverPendingState() {
            const recovery = form.__iridiumFormStateRecovery;
            if (!recovery?.snapshot) return true;
            const remaining = keepingCaret(form, () => applySnapshotValues(form, recovery.snapshot));
            if (remaining.size) {
                recovery.snapshot = remaining;
                if (form.dataset) form.dataset.iridiumStateRecovery = 'true';
                form.dispatchEvent?.(new CustomEvent('iridium:form-state-recovery-available', {
                    bubbles: true,
                    detail: { form, requestID: recovery.requestID || '', snapshot: remaining },
                }));
                return false;
            }
            delete form.__iridiumFormStateRecovery;
            if (form.dataset) delete form.dataset.iridiumStateRecovery;
            return true;
        },

        // retryCommands is false when the server refused the request (4xx):
        // re-sending its structural commands would only fail again, taking
        // every later request down with them until the form is reloaded.
        finishFailure(request, reason, { retryCommands = true } = {}) {
            if (!request || request.completed) return;
            const sent = request.sentSnapshot || this.acceptedSnapshot;
            const pending = snapshotsChangedSince(sent, this.acceptedSnapshot);
            mergeSnapshotChanges(pending, snapshotsChangedSince(snapshotFormState(form), sent));
            if (pending.size) {
                form.__iridiumFormStateRecovery = {
                    snapshot: pending,
                    requestID: request.requestID || '',
                };
                if (form.dataset) form.dataset.iridiumStateRecovery = 'true';
            }
            if (retryCommands && request.commandsClaimed && request.commands.length) {
                form.__iridiumFormStateCommands = [
                    ...request.commands,
                    ...(form.__iridiumFormStateCommands || []),
                ];
            }
            this.releaseRequest(request);
            this.emitRecovery(reason, request);
            // Edits queued while this request was in flight were never sent.
            // Dispatch them once the failed request has fully released, so a
            // submit clicked during a failing live request is not dropped.
            this.schedulePendingFlush();
        },

        finishAccepted(request, ctx, afterSwap = true) {
            if (!request || request.completed || !request.accepted) return;
            if (afterSwap) {
                const replacement = this.replacementForm(ctx, request);
                if (replacement && replacement !== form) {
                    if (!this.transferTo(replacement, request)) {
                        this.finishFailure(request, 'form instance was replaced');
                        return;
                    }
                    return;
                }
                if (!replacement && form.isConnected === false) {
                    this.finishFailure(request, 'form instance was removed');
                    return;
                }
            }
            // Morphing can reinitialise a control from its markup before the
            // response checkpoint is handed back to the coordinator. Restore
            // the accepted server projection first, then put newer local edits
            // back on top of it.
            const unapplied = keepingCaret(form, () => {
                if (afterSwap) dropLockedEdits(form, request.accepted.locked, request.pendingSnapshot);
                applySnapshotValues(form, request.accepted?.snapshot);
                return applySnapshotValues(form, request.pendingSnapshot);
            });
            if (unapplied.size) {
                form.__iridiumFormStateRecovery = {
                    snapshot: unapplied,
                    requestID: request.requestID,
                };
                if (form.dataset) form.dataset.iridiumStateRecovery = 'true';
                this.emitRecovery('accepted values could not be restored', request);
            } else {
                delete form.__iridiumFormStateRecovery;
                if (form.dataset) delete form.dataset.iridiumStateRecovery;
            }
            if (afterSwap) {
                // Alpine and HTMX can reconcile a morphed x-data subtree after
                // afterSwap. Keep the accepted projection available until that
                // settle pass finishes, while noteLocalEdit protects any edit
                // made by the user in the interim.
                this.settledRestoration = {
                    accepted: cloneSnapshot(request.accepted?.snapshot),
                    pending: cloneSnapshot(request.pendingSnapshot),
                    edited: new Set(),
                    saved: request.kind === 'submit' && !request.accepted.dirty && !request.pendingSnapshot.size,
                };
                const restore = () => this.restoreAfterSettle();
                if (typeof requestAnimationFrame === 'function') requestAnimationFrame(restore);
                else setTimeout(restore, 0);
            }
            this.releaseRequest(request);
            if (request.commands.length) {
                const remaining = commandsAfterAccepted(form.__iridiumFormStateCommands, request);
                if (remaining.length) form.__iridiumFormStateCommands = remaining;
                else delete form.__iridiumFormStateCommands;
            }
            this.dispatchPending();
        },

        replacementForm(ctx, request) {
            const target = ctx?.target;
            if (target?.matches?.('form') && connected(target)) return target;
            if (target?.closest) {
                const targetForm = target.closest('form');
                if (targetForm && connected(targetForm)) return targetForm;
            }
            if (!globalThis.document || !form.id) return connected(form) ? form : null;
            return Array.from(globalThis.document.querySelectorAll('form')).find(candidate =>
                candidate.id === form.id && connected(candidate) &&
                (!request.draftID || candidate.dataset?.iridiumStateDraft === request.draftID),
            ) || null;
        },

        transferTo(replacement, request) {
            if (!replacement || !request.accepted) return false;
            if (request.draftID && replacement.dataset?.iridiumStateDraft &&
                replacement.dataset.iridiumStateDraft !== request.draftID) return false;
            const next = createFormStateCoordinator(replacement);
            next.acceptedSnapshot = cloneSnapshot(this.acceptedSnapshot);
            next.acceptedRevision = this.acceptedRevision;
            next.draftID = request.draftID || this.draftID;
            next.pendingIntent = this.pendingIntent;
            next.touchedStable = new Set(this.touchedStable);
            next.form.__iridiumFormStateTouchedStable = next.touchedStable;
            next.unappliedPending = keepingCaret(replacement, () => {
                dropLockedEdits(replacement, request.accepted.locked, request.pendingSnapshot);
                applySnapshotValues(replacement, request.accepted?.snapshot);
                return applySnapshotValues(replacement, request.pendingSnapshot);
            });
            next.settledRestoration = {
                accepted: cloneSnapshot(request.accepted?.snapshot),
                pending: cloneSnapshot(request.pendingSnapshot),
                edited: new Set(),
                saved: request.kind === 'submit' && !request.accepted.dirty && !request.pendingSnapshot.size,
            };
            const restore = () => next.restoreAfterSettle();
            if (typeof requestAnimationFrame === 'function') requestAnimationFrame(restore);
            else setTimeout(restore, 0);
            if (next.unappliedPending.size) {
                replacement.__iridiumFormStateRecovery = {
                    snapshot: next.unappliedPending,
                    requestID: request.requestID,
                };
                if (replacement.dataset) replacement.dataset.iridiumStateRecovery = 'true';
            }
            nextRemainingCommands(form, replacement, request);
            if (form.__iridiumPendingUploads) replacement.__iridiumPendingUploads = form.__iridiumPendingUploads;
            this.pendingIntent = null;
            this.active = null;
            request.completed = true;
            this.unlockRequest(request);
            delete form.__iridiumFormStateCoordinator;
            next.dispatchPending();
            return true;
        },

        restoreAfterSettle() {
            const restoration = this.settledRestoration;
            if (!restoration) return;
            this.settledRestoration = null;
            if (!connected(form)) return;

            const protectedSnapshot = new Map();
            for (const [key, values] of snapshotEntries(restoration.accepted)) {
                if (!restoration.edited.has(key)) protectedSnapshot.set(key, values);
            }
            for (const [key, values] of snapshotEntries(restoration.pending)) {
                if (!restoration.edited.has(key)) protectedSnapshot.set(key, values);
            }

            const unapplied = keepingCaret(form, () => applySnapshotValues(form, protectedSnapshot));
            if (unapplied.size) {
                form.__iridiumFormStateRecovery = {
                    snapshot: unapplied,
                    requestID: '',
                };
                if (form.dataset) form.dataset.iridiumStateRecovery = 'true';
            }
            if (restoration.saved && !restoration.edited.size && !unapplied.size) {
                form.dispatchEvent?.(new CustomEvent('iridium:form-saved'));
            }
        },

        dispatchPending() {
            if (this.active || this.pendingDispatch || this.freshDraftWait || !this.pendingIntent) return;
            const intent = this.pendingIntent;
            this.submitAwaitingUploads = intent.kind === 'submit';
            this.pendingIntent = null;
            const run = () => {
                this.pendingDispatch = false;
                this.noteUploadsWait(false);
                this.dispatchIntent(intent);
            };
            if (intent.kind === 'submit') {
                this.pendingDispatch = true;
                if (form.__iridiumPendingUploads?.size) this.noteUploadsWait(true);
                waitForFormStateUploads(form).then(run, () => run());
                return;
            }
            run();
        },

        dispatchIntent(intent) {
            // A save that is sent stays marked through its request; one that
            // is dropped here or by htmx is unmarked.
            const settle = () => { if (intent.kind === 'submit') this.clearQueuedSubmit(); };
            if (!connected(form)) {
                settle();
                this.emitRecovery('form instance was removed', null);
                return;
            }
            const source = intentSource(form, intent);
            const action = source?.getAttribute?.('hx-post') || form.getAttribute?.('hx-post');
            if (!source || !action) {
                const pending = snapshotsChangedSince(snapshotFormState(form), this.acceptedSnapshot);
                if (pending.size) {
                    form.__iridiumFormStateRecovery = {
                        snapshot: pending,
                        requestID: '',
                    };
                    if (form.dataset) form.dataset.iridiumStateRecovery = 'true';
                }
                settle();
                this.emitRecovery('pending form request is unavailable', null);
                return;
            }
            // The response being dispatched after may already have settled
            // the value that queued this intent: a live request with nothing
            // new to say is not sent.
            if (intent.kind !== 'submit' && source.dataset?.iridiumLiveField &&
                !form.__iridiumFormStateCommands?.length &&
                snapshotsEqual(snapshotFormState(form), this.acceptedSnapshot)) {
                return;
            }
            const htmx = globalThis.htmx;
            if (htmx?.ajax) {
                Promise.resolve(htmx.ajax('POST', action, {
                    source,
                    target: form,
                    swap: source.getAttribute?.('hx-swap') || form.getAttribute?.('hx-swap') || 'outerMorph',
                    event: dispatchEventFor(intent.eventType, intent.submitter),
                })).catch(() => {}).finally(settle);
                return;
            }
            settle();
            source.dispatchEvent?.(dispatchEventFor(intent.eventType, intent.submitter));
        },

        schedulePendingFlush() {
            if (this.pendingFlushScheduled || !this.pendingIntent) return;
            this.pendingFlushScheduled = true;
            const flush = () => {
                this.pendingFlushScheduled = false;
                this.dispatchPending();
            };
            if (typeof queueMicrotask === 'function') queueMicrotask(flush);
            else setTimeout(flush, 0);
        },

        // config:request runs before HTMX admits the request to its
        // per-element queue, which may still drop or delay it. Only hold
        // intent here, so a second request for this form never reaches an
        // HTMX queue that would send a stale body, token, or CSRF header.
        onConfigRequest(event) {
            if (event.defaultPrevented) return;
            const ctx = event.detail?.ctx;
            const intent = requestIntent(ctx, form);
            const uploading = intent.kind === 'submit' && (form.__iridiumPendingUploads?.size || 0) > 0;
            if (!this.active && !uploading && !this.freshDraftWait) return;
            event.preventDefault?.();
            // A save that waits for uploads sends the form as it is by then,
            // so pressing Submit again asks for nothing more.
            if (intent.kind === 'submit' && this.pendingDispatch) return;
            this.queueIntent(intent);
            if (!this.active) this.dispatchPending();
        },

        // before:request runs once HTMX has admitted the request, and a
        // request stopped here still ends with htmx:finally:request. Taking
        // ownership here means `active` is always released.
        onBeforeRequest(event) {
            if (event.defaultPrevented) return;
            const ctx = event.detail?.ctx;
            const intent = requestIntent(ctx, form);
            if (this.active || this.freshDraftWait) {
                event.preventDefault?.();
                this.queueIntent(intent);
                return;
            }
            const request = this.prepareRequest(ctx?.request?.body, ctx, intent.kind);
            if (!request) return;
            if (ctx) ctx.__iridiumFormStateCoordinator = this;
            this.claimRequestCommands(request);
            if (request.kind === 'submit') this.lockForSubmit(request);
        },

        onAfterRequest(event) {
            const ctx = event.detail?.ctx;
            const request = ctx && this.requests.get(ctx);
            if (!request || request.completed) return;
            const status = Number(ctx?.response?.status || 0);
            const successful = status >= 200 && status < 400;
            const acceptedStatus = successful || status === 422;
            if (!acceptedStatus || !this.acceptResponse(ctx?.text || '', ctx)) {
                if (successful && this.acceptFreshDraft(ctx?.text || '', request)) return;
                this.finishFailure(request, status ? `request failed with status ${status}` : 'checkpoint acknowledgement was missing', {
                    retryCommands: commandsWorthRetrying(status),
                });
                return;
            }
            const saved = successful && request.kind === 'submit' && !request.accepted.dirty;
            // A submit locks the form's controls: edits come after this.
            if (saved) this.editedSinceSave = new Set();
            if (saved && ctx?.response?.headers?.get?.('HX-Location')) this.awaitFreshDraft(ctx);
            if (!request.waitingForSwap && saved && !request.pendingSnapshot.size) {
                form.dispatchEvent?.(new CustomEvent('iridium:form-saved'));
            }
            if (!request.waitingForSwap) this.finishAccepted(request, ctx, false);
            else ctx.__iridiumFormStateRequest = request;
        },

        onAfterSwap(event) {
            const ctx = event.detail?.ctx;
            const request = ctx?.__iridiumFormStateRequest;
            if (!request || request.completed) return;
            this.finishAccepted(request, ctx, true);
        },

        onFinallyRequest(event) {
            const ctx = event.detail?.ctx;
            const request = ctx && this.requests.get(ctx);
            if (!request || request.completed) return;
            if (request.accepted && ctx?.status === 'swapped') {
                this.finishAccepted(request, ctx, true);
                return;
            }
            this.finishFailure(request, 'request did not complete');
        },

        onError(event) {
            const ctx = event.detail?.ctx;
            const request = ctx && this.requests.get(ctx);
            if (request && !request.completed) this.finishFailure(request, 'network request failed');
        },

        initListeners() {
            if (!form.addEventListener) return;
            const bindings = [
                ['input', event => this.noteLocalEdit(event), true],
                ['change', event => this.noteLocalEdit(event), true],
                ['submit', event => this.noteLocalEdit(event), true],
                ['iridium-repeater-update', event => this.noteLocalEdit(event), true],
            ];
            bindings.forEach(([name, listener, capture]) => {
                form.addEventListener(name, listener, capture);
                this.listeners.push([name, listener, capture]);
            });
        },

        destroy() {
            this.stopWaitingForFreshDraft();
            this.requests.clear();
            this.active = null;
            this.pendingIntent = null;
            this.listeners.forEach(([name, listener, capture]) => form.removeEventListener?.(name, listener, capture));
            this.listeners = [];
            delete form.__iridiumFormStateCommands;
            delete form.__iridiumPendingUploads;
            delete form.__iridiumUploadsWaitSince;
            delete form.__iridiumFormStateTouchedStable;
            delete form.__iridiumFormStateRecovery;
            delete form.__iridiumFormStateCoordinator;
        },
    };
    coordinator.initListeners();
    form.__iridiumFormStateCoordinator = coordinator;
    return coordinator;
}

// True while `element` holds a control the user changed after the request
// that is now swapping was sent. Server-state reconciliation must leave such a
// component alone: its Alpine state is the only copy of that edit, and the
// next request carries it to the server.
export function hasPendingLocalEdit(element) {
    const form = element?.closest?.('form');
    const restoration = form?.__iridiumFormStateCoordinator?.settledRestoration;
    if (!restoration) return false;
    const keys = new Set([...restoration.pending.keys(), ...restoration.edited]);
    if (!keys.size) return false;
    return Array.from(element.querySelectorAll?.('input, select, textarea') || [])
        .some(control => keys.has(controlStateKey(form, control)));
}

function nextRemainingCommands(oldForm, newForm, request) {
    const remaining = commandsAfterAccepted(oldForm.__iridiumFormStateCommands, request);
    if (remaining.length) newForm.__iridiumFormStateCommands = remaining;
    else delete newForm.__iridiumFormStateCommands;
}

export function registerFormStateCoordinator() {
    if (!globalThis.document?.body || globalThis.document.body.__iridiumFormStateRegistered) return;
    globalThis.document.body.__iridiumFormStateRegistered = true;

    const initialise = root => {
        if (!root) return;
        const forms = [];
        if (root.matches?.('form')) forms.push(root);
        forms.push(...Array.from(root.querySelectorAll?.('form') || []));
        forms.forEach(candidate => {
            if (!stateInputFor(candidate) || !formStateToken(candidate)) return;
            createFormStateCoordinator(candidate);
            const recovery = candidate.__iridiumFormStateRecovery;
            if (!recovery?.snapshot) return;
            createFormStateCoordinator(candidate)?.recoverPendingState();
        });
    };
    const scheduleInitialisation = root => {
        const run = () => initialise(root || globalThis.document.body);
        if (typeof requestAnimationFrame === 'function') requestAnimationFrame(run);
        else if (typeof queueMicrotask === 'function') queueMicrotask(run);
        else setTimeout(run, 0);
    };

    globalThis.document.body.addEventListener('iridium:form-hydrated', event => {
        scheduleInitialisation(event.target);
    });
    globalThis.document.body.addEventListener('iridium:form-state-recovery-required', event => {
        const form = event.detail?.form || event.target?.closest?.('form') || null;
        form?.__iridiumFormStateCoordinator?.recoverPendingState();
    });
    globalThis.document.body.addEventListener('htmx:after:settle', event => {
        const root = event.detail?.elt || event.detail?.target || event.target;
        // An outer morph can disconnect the event target before the replacement
        // form is available through the event context. Initialise from the
        // document body so the replacement coordinator can receive the
        // accepted projection during this settle cycle.
        scheduleInitialisation(globalThis.document.body || root);
        const forms = [];
        const contextForm = formForContext(event.detail?.ctx);
        if (contextForm) forms.push(contextForm);
        if (root?.matches?.('form')) forms.push(root);
        forms.push(...Array.from(root?.querySelectorAll?.('form') || []));
        const restore = () => {
            // An outer morph can disconnect the event target before the new
            // form is available through the event context. Scan the document
            // as well so the replacement coordinator receives its accepted
            // projection after Alpine has finished hydrating it.
            const candidates = new Set(forms);
            globalThis.document.querySelectorAll?.('form').forEach(candidate => candidates.add(candidate));
            candidates.forEach(candidate => candidate.__iridiumFormStateCoordinator?.restoreAfterSettle());
        };
        if (typeof requestAnimationFrame === 'function') requestAnimationFrame(restore);
        else setTimeout(restore, 0);
    });
    scheduleInitialisation(globalThis.document.body);

    [
        ['htmx:config:request', 'onConfigRequest'],
        ['htmx:before:request', 'onBeforeRequest'],
    ].forEach(([name, handler]) => {
        globalThis.document.body.addEventListener(name, event => {
            const ctx = event.detail?.ctx;
            const form = formForContext(ctx);
            if (!stateRequestForContext(ctx, form)) return;
            createFormStateCoordinator(form)?.[handler](event);
        });
    });

    // Registered before the pass that has components read their server state:
    // some read it from their input's value.
    onHtmxEvent('htmx:after:swap', () => {
        globalThis.document.querySelectorAll?.('form')
            .forEach(candidate => candidate.__iridiumFormStateCoordinator?.showFreshForm());
    });

    // A registered request remembers its coordinator. The morph can detach
    // the source element, so the form cannot always be found again from it.
    [
        ['htmx:after:request', 'onAfterRequest'],
        ['htmx:after:swap', 'onAfterSwap'],
        ['htmx:finally:request', 'onFinallyRequest'],
        ['htmx:error', 'onError'],
    ].forEach(([name, handler]) => {
        const dispatch = event => {
            const ctx = event.detail?.ctx;
            ctx?.__iridiumFormStateCoordinator?.[handler](event);
        };
        // Body listeners keep their place ahead of other body handlers that
        // read coordinator state during the swap.
        globalThis.document.body.addEventListener(name, dispatch);
        // Once the morph has detached the source element, htmx dispatches on
        // `document` itself, which never passes through the body. Without
        // this the request would never finish and later requests would queue.
        globalThis.document.addEventListener(name, event => {
            if (event.target === globalThis.document) dispatch(event);
        });
    });
}
