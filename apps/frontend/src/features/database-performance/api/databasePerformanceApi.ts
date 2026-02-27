import { DatabasePerformanceData, TimeRange } from '../database-performance-types';

const API_BASE_URL = '/api';

export const databasePerformanceApi = {
  async getPerformanceData(timeRange: TimeRange): Promise<DatabasePerformanceData> {
    try {
      const response = await fetch(`${API_BASE_URL}/database-performance/performance-data?timeRange=${timeRange}`);
      
      if (!response.ok) {
        throw new Error(`HTTP Error: ${response.status} - ${response.statusText}`);
      }
      
      const data = await response.json();
      return data;
    } catch (error) {
      console.error("Failed to fetch database performance:", error);
      throw error;
    }
  },

  async invalidateCache(timeRange?: TimeRange): Promise<void> {
    const range = timeRange || 'all';
    try {
      const response = await fetch(`${API_BASE_URL}/database-performance/cache/invalidate?timeRange=${range}`, {
        method: 'POST',
      });
      
      if (!response.ok) {
        throw new Error(`Failed to invalidate cache: ${response.statusText}`);
      }
    } catch (error) {
      console.error("Cache Invalidation Error:", error);
      throw error;
    }
  },

  async healthCheck(): Promise<{ status: string; checks: any }> {
    try {
      const response = await fetch(`${API_BASE_URL}/database-performance/health`);
      
      if (!response.ok) {
        throw new Error(`Health check failed: ${response.statusText}`);
      }
      
      return await response.json();
    } catch (error) {
      console.error("Database Health Check Error:", error);
      throw error;
    }
  },
};