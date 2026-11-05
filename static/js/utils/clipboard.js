import { t } from './i18n.js';

// copyToClipboard writes value to the clipboard and tells the reader, with
// a toast, whether it worked.
export async function copyToClipboard(value) {
    try {
        if (!navigator.clipboard?.writeText) throw new Error('Clipboard API unavailable');
        await navigator.clipboard.writeText(value);
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'success',
                message: t('ui.clipboard.copied'),
                description: t('ui.clipboard.value_copied'),
            }
        }));
    } catch {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                message: t('ui.clipboard.copy_failed'),
                description: t('ui.clipboard.value_copy_failed'),
            }
        }));
    }
}
