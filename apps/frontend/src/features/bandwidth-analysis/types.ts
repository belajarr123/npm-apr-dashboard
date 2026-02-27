export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface BandwidthStats {
  currentBandwidthMbps: number;
  capacityMbps: number;
  utilizationPercent: number;
  peakBandwidthMbps: number;
  peakTime: string;
  avgUtilizationPercent: number;
  avgChangePercent: number;
  totalTrafficBytes: number;
  totalChangePercent: number;
  uploadMbps: number;
  downloadMbps: number;
}

export interface TimelinePoint {
  timestamp: string;
  inBytes: number;
  outBytes: number;
}

export interface InterfaceStat {
  name: string;
  label: string;
  status: 'up' | 'down';
  currentMbps: number;
  inTrafficBytes: number;
  outTrafficBytes: number;
  utilizationPct: number;
  errorRate: number;
}

export interface ProtocolShare {
  protocol: string;
  bytes: number;
}

export interface AppShare {
  application: string;
  bytes: number;
}

export interface TopTalker {
  ip: string;
  hostname: string;
  totalBytes: number;
  uploadBytes: number;
  downloadBytes: number;
  sessions: number;
}

export interface HourlyBucket {
  hour: number;
  bytes: number;
}

export interface DailyTotal {
  dayLabel: string;
  bytes: number;
}

export interface BandwidthAnalysisData {
  stats: BandwidthStats;
  timeline: TimelinePoint[];
  interfaces: InterfaceStat[];
  protocolDist: ProtocolShare[];
  applicationDist: AppShare[];
  topTalkers: TopTalker[];
  hourlyPattern: HourlyBucket[];
  weeklyCompare: DailyTotal[];
  lastUpdate: string;
}

export interface BandwidthAnalysisFilters {
  timeRange?: TimeRange;
}

// Security Event Types (for RecentEventsTable component)
export type SeverityLevel = 'critical' | 'high' | 'medium' | 'low';

export interface SecurityEvent {
  timestamp: string;
  source: string;
  eventType: string;
  severity: SeverityLevel;
  sourceIp: string;
  destIp: string;
  protocol: string;
}