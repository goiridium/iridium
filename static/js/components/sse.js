
// SSE.js handles a single sse connection with the Iridium client for dynamic updates
// Right now this supports streaming notifications & immediant updates for tables (indicate they should refresh, not their content)
export default (endpoint = '/events') => ({
    source: null,
    reconnectTimeout: null,
    connected: false,

    init() {
        if (!endpoint) return;
        this.connect();

        // Cleanup on page navigation
        window.addEventListener('beforeunload', () => this.disconnect());
    },

    connect() {
        if (this.source) this.disconnect();

        this.source = new EventSource(endpoint);

        this.source.onopen = () => {
            this.connected = true;
            console.debug(`[Iridium] SSE Connected to ${endpoint}`);
        };

        // Generic Message Handler
        // We use onmessage (default) so the server can dictate the event type via JSON
        this.source.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);

                if (!data.type) {
                    console.warn('[Iridium] Received SSE without "type" property', data);
                    return;
                }

                // switch (data.type) {
                // case 'notify':
                    window.dispatchEvent(new CustomEvent(data.type, {
                        detail: data.payload || {}
                    }));
                    // return;

                // }

            } catch (e) {
                console.error('[Iridium] Failed to parse SSE message', e);
            }
        };

        this.source.onerror = (err) => {
            console.error('[Iridium] SSE Connection Lost', err);
            this.connected = false;
            this.source.close();

            // Native EventSource reconnects automatically, but specific error handling
            // or manual backoff can be added here if needed.
        };
    },

    disconnect() {
        if (this.source) {
            this.source.close();
            this.source = null;
            this.connected = false;
        }
    },

    destroy() {
        this.disconnect();
    }
});