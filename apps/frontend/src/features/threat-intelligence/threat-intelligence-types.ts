export interface IntelStats {
  iocCount: number;
  iocChangePercent: number;
  iocToday: number;
  activeFeeds: number;
  highConfidence: number;
  highConfidenceToday: number;
  highChangePercent: number;
}

export interface ThreatCampaign {
  severity: string;
  date: string;
  title: string;
  description: string;
  tags: string[];
  iocs: number;
  victims: number;
  confidence: number;
}

export interface IntelPoint {
  timestamp: string;
  count: number;
}

export interface CampaignTrend {
  label: string;
  points: IntelPoint[];
}

export interface ThreatIntelligenceData {
  stats: IntelStats;
  campaigns: ThreatCampaign[];
  campaignTrends: CampaignTrend[];
  lastUpdate: string;
}

export interface ThreatFeed {
  feedName: string;
  type: string;
  status: string;
  lastUpdate: string;
  iocs: number;
  confidence: string;
}

export interface IOC {
  indicator: string;
  type: string;
  threat: string;
  confidence: number;
  firstSeen: string;
  lastSeen: string;
  source: string;
}

export interface CVE {
  cveId: string;
  published: string;
  cvssScore: number;
  affectedProduct: string;
  exploitAvailable: string;
  status: string;
}
