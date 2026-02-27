export interface EventStats {
  totalEvents: number;
  totalEventsChange: number;
  highSeverityEvents: number;
  highSeverityChange: number;
  eventsAnalyzedPercent: number;
  eventsAnalyzed: number;
  anomaliesDetected: number;
  anomaliesChange: number;
  lastUpdate: string;
}

export interface EventVolumeDataPoint {
  timestamp: string;
  count: number;
}

export interface EventSourceData {
  source: string;
  count: number;
  percentage: number;
}

export interface EventTypeData {
  eventType: string;
  count: number;
  percentage: number;
}

export interface ZeekEventData {
  eventType: string;
  count: number;
}

export interface SuricataEventData {
  category: string;
  count: number;
}

export type SeverityLevel = 'critical' | 'high' | 'medium' | 'low';

export interface SecurityEvent {
  timestamp: string;
  source: 'Zeek' | 'Suricata';
  eventType: string;
  severity: SeverityLevel;
  sourceIp: string;
  destIp: string;
  protocol: string;
  details?: string;
}

export interface TopEventGenerator {
  rank: number;
  ipAddress: string;
  hostname: string;
  totalEvents: number;
  severityBreakdown: {
    critical: number;
    high: number;
    medium: number;
    low: number;
  };
  status: 'investigating' | 'monitoring' | 'normal' | 'blocked';
}

export interface TopEventType {
  eventType: string;
  count: number;
  percentage: number;
  avgSeverity: SeverityLevel;
}

export interface EventDeepDive {
  peakHour: string;
  peakHourEvents: number;
  topSourceCountry: string;
  topSourceCountryPercentage: number;
  secondSourceCountry: string;
  secondSourceCountryPercentage: number;
  mostTargetedAsset: string;
  mostTargetedAssetEvents: number;
  avgResponseTime: number;
}

export interface EventAnalysisData {
  stats: EventStats;
  eventVolume: EventVolumeDataPoint[];
  eventSources: EventSourceData[];
  eventTypes: EventTypeData[];
  zeekEvents: ZeekEventData[];
  suricataEvents: SuricataEventData[];
  recentEvents: SecurityEvent[];
  topGenerators: TopEventGenerator[];
  topEventTypes: TopEventType[];
  deepDive: EventDeepDive;
}

export interface EventFilters {
  severity?: SeverityLevel | 'all';
  search?: string;
  source?: 'Zeek' | 'Suricata' | 'all';
  timeRange?: string;
}
