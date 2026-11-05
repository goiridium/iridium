import { copyToClipboard } from '../utils/clipboard.js';

// A display field's copyable value: clicking it copies its data-copy-value.
export default () => ({
    copy(event) {
        return copyToClipboard(event.currentTarget?.dataset?.copyValue ?? '');
    },
});
