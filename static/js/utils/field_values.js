export function normalizeFieldValues(value) {
    const values = Array.isArray(value) ? value : [value];
    return values
        .filter(item => item !== null && item !== undefined && item !== '')
        .map(String);
}

export function fieldValuesEqual(left, right) {
    const leftValues = normalizeFieldValues(left);
    const rightValues = normalizeFieldValues(right);
    return leftValues.length === rightValues.length
        && leftValues.every((value, index) => value === rightValues[index]);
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

export function serializeFieldValue(value) {
    return Array.isArray(value) ? JSON.stringify(normalizeFieldValues(value)) : String(value ?? '');
}

export function deserializeFieldValue(value, multiple = false) {
    if (!multiple || Array.isArray(value)) return value;
    try {
        const parsed = JSON.parse(value);
        return Array.isArray(parsed) ? normalizeFieldValues(parsed) : [];
    } catch {
        return normalizeFieldValues(value);
    }
}
