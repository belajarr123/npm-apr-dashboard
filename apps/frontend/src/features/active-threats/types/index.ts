// ─── Enums ───────────────────────────────────────────────────────────────────

export type ThreatSeverity = 'critical' | 'high' | 'medium' | 'low';

export type ThreatStatus =
  | 'active'
  | 'blocked'
  | 'investigating'
  | 'quarantined'
  | 'mitigating'
  | 'monitoring'
  | 'mitigated';

// ─── Stats ───────────────────────────────────────────────────────────────────

export interface ThreatStats {
  criticalCount: number;
  criticalLastHour: number;
  highCount: number;
  highLastHourDelta: number;
  underInvestigation: number;
  investigationNew: number;
  mitigatedToday: number;
  mitigationRate: number;
}

// ─── Threat Feed ──────────────────────────────────────────────────────────────

export interface ThreatFeedEntry {
  id: string;
  timestamp: string; // ISO-8601 from Go time.Time
  threatType: string;
  description: string;
  severity: ThreatSeverity;
  sourceIp: string;
  target: string;
  status: ThreatStatus;
}

// ─── Threat Actors ───────────────────────────────────────────────────────────

export interface ThreatActor {
  rank: number;
  ipAddress: string;
  country: string;
  countryCode: string;
  attacks: number;
  threatScore: number;
  status: ThreatStatus;
}

// ─── Attack Vectors ──────────────────────────────────────────────────────────

export interface AttackVector {
  attackType: string;
  count: number;
  percentage: number;
  trendDelta: number; // positive = ↗, negative = ↘
}

// ─── Chart data ──────────────────────────────────────────────────────────────

export interface ThreatTypeDistribution {
  label: string;
  value: number;
}

export interface SourceTimelinePoint {
  timestamp: string;
  zeek: number;
  suricata: number;
}

export interface SeverityDistribution {
  severity: ThreatSeverity;
  count: number;
}

// ─── Full API response ────────────────────────────────────────────────────────

export interface ActiveThreatsData {
  stats: ThreatStats;
  threatFeed: ThreatFeedEntry[];
  threatActors: ThreatActor[];
  attackVectors: AttackVector[];
  threatTypes: ThreatTypeDistribution[];
  sourceTimeline: SourceTimelinePoint[];
  severityDist: SeverityDistribution[];
  lastUpdate: string;
}

// ─── Filter passed to API ────────────────────────────────────────────────────

export interface ThreatFilters {
  severity?: ThreatSeverity | 'all';
}
