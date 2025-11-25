// LICENSE for morph extension: https://github.com/bigskysoftware/htmx-extensions/blob/main/src/alpine-morph/LICENSE
export function RegisterHtmxAlpineMorph() {
    htmx.defineExtension('alpine-morph', {
        isInlineSwap: function(swapStyle) {
            return swapStyle === 'morph';
        },
        handleSwap: function(swapStyle, target, fragment) {
            if (swapStyle === 'morph') {
                // If we are swapping a fragment (HTMX specific), get the element inside
                if (fragment.nodeType === Node.DOCUMENT_FRAGMENT_NODE) {
                    Alpine.morph(target, fragment.firstElementChild);
                    return [target];
                } else {
                    // Standard swap
                    Alpine.morph(target, fragment.outerHTML);
                    return [target];
                }
            }
        }
    });
}
