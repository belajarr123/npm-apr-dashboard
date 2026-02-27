export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface LatencyStats {
  avgLatency: number;
  p95Latency: number;
  maxLatency: number;
  jitter: number;
  avgChange: number;
  p95Change: number;
}

export interface LatencyPoint {
  timestamp: string;
  latency: number;
  jitter: number;
}

export interface LatencyDistribution {
  range: string;
  count: number;
  percent: number;
}

export interface LatencyPercentile {
  percentile: string;
  latency: number;
  status: string;
}

export interface EndpointLatency {
  endpoint: string;
  type: string;
  currentRTT: number;
  avgRTT: number;
  minRTT: number;
  maxRTT: number;
  jitter: number;
  status: string;
}

export interface HeatmapRow {
  timeRange: string;
  cells: number[];
}

export interface LatencyTrend {
  period: string;
  value: number;
  change: number;
}

export interface LatencyData {
  stats: LatencyStats;
  timeline: LatencyPoint[];
  distribution: LatencyDistribution[];
  percentiles: LatencyPercentile[];
  endpoints: EndpointLatency[];
  heatmap: HeatmapRow[];
  trends: LatencyTrend[];
  lastUpdate: string;
}
