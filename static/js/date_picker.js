// Pass-through entry point so vite's rollupOptions.input can resolve
// `./static/js/date_picker.js`.  The actual component lives at
// ./components/date_picker.js - re-exported here to avoid touching the build
// config (which is shared and might be intentional elsewhere).
export * from './components/date_picker.js';
