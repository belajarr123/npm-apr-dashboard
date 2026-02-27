import { ResponseTimeData } from '../response-time-types';

// Backend response types (matching Go structs)
interface BackendResponseTimeStats {
  totalRequests: number;
  avgResponseTime: number;
  p50: number;
  p95: number;
  p99: number;
  slowRequests: number;
}

interface BackendResponseTimePoint {
  timestamp: string;
  avgResponseTime: number;
  p95ResponseTime: number;
}

interface BackendResponseTimePercentiles {
  p50: number;
  p75: number;
  p90: number;
  p95: number;
  p99: number;
}

interface BackendSlowRequest {
  timestamp: string;
  method: string;
  endpoint: string;
  responseTime: number;
  statusCode: number;
}

interface BackendEndpointPerformance {
  endpoint: string;
  requestCount: number;
  avgResponseTime: number;
  p95ResponseTime: number;
}

interface BackendResponseTimeData {
  stats: BackendResponseTimeStats;
  timeline: BackendResponseTimePoint[];
  percentiles: BackendResponseTimePercentiles;
  slowRequests: BackendSlowRequest[];
  endpointPerformance: BackendEndpointPerformance[];
}

// Transform backend data to frontend format
function transformBackendData(backendData: BackendResponseTimeData): ResponseTimeData {
  // Transform stats
  const stats = {
    totalRequests: backendData.stats.totalRequests,
    avgResponseTime: backendData.stats.avgResponseTime,
    p50: backendData.stats.p50,
    p95: backendData.stats.p95,
    p99: backendData.stats.p99,
    slowRequests: backendData.stats.slowRequests,
  };

  // Transform timeline
  const timeline = backendData.timeline.map(point => ({
    timestamp: point.timestamp,
    avgResponseTime: point.avgResponseTime,
    p95ResponseTime: point.p95ResponseTime,
  }));

  // Transform percentiles - simple flat structure
  const percentiles = {
    p50: backendData.percentiles.p50,
    p75: backendData.percentiles.p75,
    p90: backendData.percentiles.p90,
    p95: backendData.percentiles.p95,
    p99: backendData.percentiles.p99,
  };

  // Transform slow requests
  const slowRequests = backendData.slowRequests.map(request => ({
    timestamp: request.timestamp,
    method: request.method,
    endpoint: request.endpoint,
    responseTime: request.responseTime,
    statusCode: request.statusCode,
  }));

  // Transform endpoint performance
  const endpointPerformance = backendData.endpointPerformance.map(endpoint => ({
    endpoint: endpoint.endpoint,
    requestCount: endpoint.requestCount,
    avgResponseTime: endpoint.avgResponseTime,
    p95ResponseTime: endpoint.p95ResponseTime,
  }));

  return {
    stats,
    timeline,
    percentiles,
    slowRequests,
    endpointPerformance,
  };
}

export const responseTimeApi = {
  getResponseTime: async (timeRange: string = '1h'): Promise<ResponseTimeData> => {
    try {
      const response = await fetch(`/api/response-time?timeRange=${timeRange}`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
      });
      
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      
      const backendData: BackendResponseTimeData = await response.json();
      
      // Transform backend data to frontend format
      return transformBackendData(backendData);
    } catch (error) {
      console.error('Failed to fetch response time data:', error);
      throw error;
    }
  },
};