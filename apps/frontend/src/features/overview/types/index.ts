// apps/frontend/src/features/overview/types/index.ts

export interface Stats {
  totalEvents: number;
  totalThreats: number;
  uniqueIps: number;
  eventsPerHour: number;
  criticalIncidents: number;
  highIncidents: number;
  mediumIncidents: number;
  blockedIps: number;
  avgResponseTimeMs: number;
  networkThroughputGbps: number;
}

export interface TimelinePoint {
  timestamp: string;
  count: number;
}

export interface CategoryBucket {
  key: string;
  docCount: number;
}

export interface CountryBucket {
  key: string;
  docCount: number;
}

export interface ProtocolBucket {
  key: string;
  docCount: number;
}

export interface RecentThreat {
  timestamp: string;
  source: string;
  alert: string;
  severity: string;
  sourceIp: string;
  destIp: string;
  status: string;
}

export interface TopTalker {
  rank: number;
  ip: string;
  hostname: string;
  connections: number;
  dataSent: string;
  dataReceived: string;
  riskScore: number;
  riskLevel: string;
}

export interface OverviewResponse {
  lastUpdate: string;
  stats: Stats;
  timeline: TimelinePoint[];
  threatCategories: CategoryBucket[];
  topCountries: CountryBucket[];
  protocolDistribution: ProtocolBucket[];
  recentCriticalThreats: RecentThreat[];
  topTalkers: TopTalker[];
}