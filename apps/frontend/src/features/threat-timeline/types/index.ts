export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface TimelineStats {
  totalThreats: number;
  totalChangePercent: number;
  peakHour: string;
  peakHourCount: number;
  averagePerHour: number;
  averageChangePercent: number;
  detectionRate: number;
  detectionRateChange: number;
}

export interface TimelinePoint {
  timestamp: string;
  count: number;
}

export interface HeatmapRow {
  dayLabel: string;
  hourlyValues: number[];
}

export interface ThreatTypeTrend {
  label: string;
  points: TimelinePoint[];
}

export interface GeoTrend {
  country: string;
  points: TimelinePoint[];
}

export type KeyEventSeverity = 'critical' | 'high' | 'medium';

export interface KeyEvent {
  timestamp: string;
  title: string;
  description: string;
  severity: KeyEventSeverity;
}

export interface ThreatTimelineData {
  stats: TimelineStats;
  mainTimeline: TimelinePoint[];
  criticalTimeline: TimelinePoint[];
  highTimeline: TimelinePoint[];
  heatmap: HeatmapRow[];
  threatTypeTrends: ThreatTypeTrend[];
  geoTrends: GeoTrend[];
  keyEvents: KeyEvent[];
  lastUpdate: string;
}

export interface ThreatTimelineFilters {
  timeRange?: TimeRange;
}
