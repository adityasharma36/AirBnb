import { apiClient } from './client';

export interface ServiceHealth {
  name: string;
  endpoint: string;
  ok: boolean;
  detail: string;
}

async function pingEndpoint(name: string, endpoint: string): Promise<ServiceHealth> {
  try {
    await apiClient.get(endpoint, { timeout: 4000 });
    return { name, endpoint, ok: true, detail: 'Reachable' };
  } catch (err) {
    return {
      name,
      endpoint,
      ok: false,
      detail: err instanceof Error ? err.message : 'Unreachable',
    };
  }
}

export const healthApi = {
  async checkAll(): Promise<ServiceHealth[]> {
    return Promise.all([
      pingEndpoint('Proxy Service', '/ping'),
      pingEndpoint('Hotel Service', '/api/v1/hotels'),
      pingEndpoint('Booking Service', '/api/v1/bookings/ping/health'),
      pingEndpoint('Notification Service', '/api/v1/notifications/ping/health'),
      pingEndpoint('Review Service', '/api/v1/reviews'),
    ]);
  },
};
