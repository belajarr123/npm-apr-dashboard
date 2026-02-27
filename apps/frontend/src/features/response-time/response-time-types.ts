export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface ResponseTimeStats {
  totalRequests: number;
  avgResponseTime: number;
  p50: number;
  p95: number;
  p99: number;
  slowRequests: number;
}

export interface ResponseTimePoint {
  timestamp: string;
  avgResponseTime: number;
  p95ResponseTime: number;
}

export interface ResponseTimePercentiles {
  p50: number;
  p75: number;
  p90: number;
  p95: number;
  p99: number;
}

export interface SlowRequest {
  timestamp: string;
  method: string;
  endpoint: string;
  responseTime: number;
  statusCode: number;
}

export interface EndpointPerformance {
  endpoint: string;
  requestCount: number;
  avgResponseTime: number;
  p95ResponseTime: number;
}

export interface ResponseTimeData {
  stats: ResponseTimeStats;
  timeline: ResponseTimePoint[];
  percentiles: ResponseTimePercentiles;
  slowRequests: SlowRequest[];
  endpointPerformance: EndpointPerformance[];
}