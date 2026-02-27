export type ReputationScore = 'clean' | 'suspicious' | 'malicious' | 'critical';
export type ThreatCategory = 'malware' | 'phishing' | 'botnet' | 'scanning' | 'brute_force' | 'ddos' | 'c2' | 'unknown';

export interface ReputationStats {
  totalScannedIPs: number;
  maliciousIPs: number;
  suspiciousIPs: number;
  blockedIPs: number;
  riskScore: number;
  threatIncrease: number;
  newThreatsToday: number;
  blocklistHits: number;
}

export interface IPReputation {
  ipAddress: string;
  reputationScore: ReputationScore;
  riskLevel: number;
  threatCategory: ThreatCategory;
  country: string;
  countryCode: string;
  totalConnections: number;
  maliciousCount: number;
  lastSeen: string;
  firstSeen: string;
  isBlocked: boolean;
  blocklistNames?: string[];
}

export interface ActivityEntry {
  id: string;
  timestamp: string;
  ipAddress: string;
  activity: string;
  threatCategory: ThreatCategory;
  reputationScore: ReputationScore;
  targetIp: string;
  protocol: string;
  severity: string;
  details: string;
}

export interface ThreatDistribution {
  category: ThreatCategory;
  count: number;
  percentage: number;
}

export interface GeoLocation {
  country: string;
  countryCode: string;
  ipCount: number;
  threatCount: number;
  riskScore: number;
}

export interface TrendPoint {
  timestamp: string;
  malicious: number;
  suspicious: number;
  clean: number;
  riskScore: number;
}

export interface BlocklistEntry {
  ipAddress: string;
  blocklistName: string;
  category: string;
  addedDate: string;
  reason: string;
  status: string;
}

export interface IPReputationData {
  stats: ReputationStats;
  topMaliciousIPs: IPReputation[];
  recentActivity: ActivityEntry[];
  threatsByCategory: ThreatDistribution[];
  geoDistribution: GeoLocation[];
  reputationTrend: TrendPoint[];
  blocklists: BlocklistEntry[];
  lastUpdate: string;
}

export interface IPReputationFilters {
  reputationScore?: string;
  threatCategory?: string;
  country?: string;
  minRiskLevel?: number;
}
