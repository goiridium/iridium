
// SSE.js handles a single sse connection with the Iridium client for dynamic updates
// Right now this supports streaming notifications & immediant updates for tables (indicate they should refresh, not their content)
export default (endpoint = '/events') => ({
    source: null,
    reconnectTimeout: null,
    connected: false,

    init() {
        if (!endpoint) return;
        this.connect();

        // Cleanup on ctxPage navigation
        window.addEventListener('beforeunload', () => this.disconnect());
    },

    connect() {
        if (this.source) this.disconnect();

        this.source = new EventSource(endpoint);

        this.source.onopen = () => {
            this.connected = true;
            console.debug(`[Iridium] SSE Connected to ${endpoint}`);
        };

        this.source.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);

                if (!data.type) {
                    console.warn('[Iridium] Received SSE without "type" property', data);
                    return;
                }
                console.log(`[Iridium] Received SSE ${data.type}`, data);
                window.dispatchEvent(new CustomEvent(data.type, {
                    detail: data.payload || {}
                }));


            } catch (e) {
                console.error('[Iridium] Failed to parse SSE message', e);
            }
        };

        this.source.onerror = (err) => {
            console.error('[Iridium] SSE Connection Lost', err);
            this.connected = false;
            this.source.close();

            // todo - manual back off?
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