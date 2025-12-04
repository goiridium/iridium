// LICENSE for morph extension: https://github.com/bigskysoftware/htmx-extensions/blob/main/src/alpine-morph/LICENSE
// Adapted for IridiumGo
export function RegisterHtmxAlpineMorph() {
    htmx.defineExtension('alpine-morph', {
        isInlineSwap: function(swapStyle) {
            return swapStyle === 'morph';
        },
        handleSwap: function(swapStyle, target, fragment) {
            if (swapStyle === 'morph') {
                // Allow morph to skip and completely clone certain sections of the DOM tree
                // using data-no-morph. Sometimes we want to preserve alpine state, sometimes it needs to
                // be fully refreshed from the server.
                if (fragment.nodeType === Node.DOCUMENT_FRAGMENT_NODE) {
                    Alpine.morph(target, fragment.firstElementChild, {
                        updating: (el, toEl, childrenOnly, skip) => {
                            // If a nested child has data-no-morph
                            if (el.hasAttribute && el.hasAttribute('data-no-morph')) {
                                // Clone, replace, and say that we're done with this path
                                el.replaceWith(toEl.cloneNode(true));
                                return false;
                            }
                        }
                    });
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
