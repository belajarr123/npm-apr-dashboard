export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';
export type FlowFilter = 'all' | 'tcp' | 'udp' | 'high-volume' | 'long-duration';

export interface FlowStats {
  activeFlows: number;
  flowsPerSecond: number;
  avgFlowDuration: number;
  totalTrafficBytes: number;
  activeFlowsChange: number;
  flowsPerSecChange: number;
  avgDurationChange: number;
  totalTrafficChange: number;
}

export interface FlowTimelinePoint {
  timestamp: string;
  flowCount: number;
  bytesCount: number;
  flowsPerSec: number;
}

export interface ActiveFlow {
  sourceIp: string;
  destIp: string;
  protocol: string;
  sourcePort: number;
  destPort: number;
  bytes: number;
  packets: number;
  duration: number;
  startTime: string;
  volume: string;
}

export interface FlowDistribution {
  category: string;
  count: number;
  percent: number;
}

export interface TopSource {
  rank: number;
  sourceIp: string;
  hostname: string;
  flowCount: number;
  totalBytes: number;
  avgDuration: number;
}

export interface TopDestPort {
  port: number;
  service: string;
  flowCount: number;
  totalBytes: number;
  trafficPercent: number;
}

export interface FlowPattern {
  patternType: string;
  flowCount: number;
  percentage: number;
}

export interface FlowDirection {
  direction: string;
  flowCount: number;
  percent: number;
}

export interface FlowStatsSummary {
  metric: string;
  currentValue: string;
  oneHourAvg: string;
  twentyFourAvg: string;
}

export interface FlowAnalysisData {
  stats: FlowStats;
  timeline: FlowTimelinePoint[];
  activeFlows: ActiveFlow[];
  sizeDistribution: FlowDistribution[];
  durationDistribution: FlowDistribution[];
  topSources: TopSource[];
  topDestPorts: TopDestPort[];
  patterns: FlowPattern[];
  directionDistribution: FlowDirection[];
  statsSummary: FlowStatsSummary[];
  lastUpdate: string;
}

export interface FlowAnalysisFilters {
  timeRange?: TimeRange;
  flowFilter?: FlowFilter;
}
