import { API_URL, getToken } from '@/service/api';

/**
 * Subscribe to the server's real-time SSE stream (/events/logs)
 * which pushes: { type: 'log' | 'alert' | 'output' | 'file', data: ... }
 * Returns an unsubscribe() function.
 */
export function subscribeRealtime(onEvent) {
    const token = encodeURIComponent(getToken());
    const es = new EventSource(`${API_URL}/events/logs?token=${token}`);

    es.onmessage = (ev) => {
        try {
            const parsed = JSON.parse(ev.data);
            if (parsed && parsed.type) {
                onEvent(parsed);
            }
        } catch (e) {}
    };

    return () => {
        es.close();
    };
}
