export function normalizeFieldValues(value) {
    const values = Array.isArray(value) ? value : [value];
    return values
        .filter(item => item !== null && item !== undefined && item !== '')
        .map(String);
}

export function createFieldValuePayload(name, value, multiple = Array.isArray(value)) {
    return {
        name,
        values: normalizeFieldValues(value),
        multiple: Boolean(multiple),
    };
}

export function readFieldValuePayload(payload = {}) {
    const values = normalizeFieldValues(payload.values);
    return payload.multiple ? values : (values[0] ?? '');
}
