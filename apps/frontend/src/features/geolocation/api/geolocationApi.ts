// api/geolocationApi.ts

import { apiClient } from '../../../lib/apiClient';
import type { GeolocationData } from '../types';

export class GeolocationApiError extends Error {
  constructor(
    message: string,
    public status?: number,
    public details?: string
  ) {
    super(message);
    this.name = 'GeolocationApiError';
  }
}

export const geolocationApi = {
  async getGeolocationData(): Promise<GeolocationData> {
    try {
      const response = await apiClient.get<GeolocationData>('/geolocation');
      return response.data;
    } catch (error: any) {
      if (error instanceof GeolocationApiError) {
        throw error;
      }
      throw new GeolocationApiError(
        error?.response?.data?.error || 'Failed to fetch geolocation data',
        error?.response?.status,
        error?.response?.data?.details || (error instanceof Error ? error.message : 'Unknown error')
      );
    }
  },

  async invalidateCache(): Promise<void> {
    try {
      await apiClient.post('/geolocation/cache/invalidate');
    } catch (error: any) {
      if (error instanceof GeolocationApiError) {
        throw error;
      }
      throw new GeolocationApiError(
        error?.response?.data?.error || 'Failed to invalidate cache',
        error?.response?.status,
        error?.response?.data?.details || (error instanceof Error ? error.message : 'Unknown error')
      );
    }
  },
};