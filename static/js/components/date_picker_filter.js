document.querySelectorAll('[data-filter-date-picker-pending]').forEach(wrapper => {
    // Remove x-ignore attribute
    wrapper.removeAttribute('x-ignore');
    wrapper.removeAttribute('data-filter-date-picker-pending');

    // Use nextTick to ensure DOM updates are processed
    queueMicrotask(() => {
        // Initialize Alpine on this element
        window.Alpine.initTree(wrapper);
    });
});