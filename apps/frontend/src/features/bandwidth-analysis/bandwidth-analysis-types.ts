// Time range type
export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

// Stats interface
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

// Timeline point
export interface TimelinePoint {
  timestamp: string;
  inBytes: number;
  outBytes: number;
}

// Interface bandwidth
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

// Distribution
export interface ProtocolShare {
  protocol: string;
  bytes: number;
  percentage?: number;
}

export interface AppShare {
  application: string;
  bytes: number;
  percentage?: number;
}

// Top talker
export interface TopTalker {
  ip: string;
  hostname: string;
  totalBytes: number;
  uploadBytes: number;
  downloadBytes: number;
  sessions: number;
}

// Hourly pattern
export interface HourlyBucket {
  hour: number;
  bytes: number;
}

export interface DailyTotal {
  dayLabel: string;
  bytes: number;
}

// Security event (for RecentEventsTable)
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

// Main bandwidth analysis data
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