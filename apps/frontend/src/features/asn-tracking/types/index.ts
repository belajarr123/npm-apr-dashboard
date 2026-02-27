export type ASNReputation = 'good' | 'neutral' | 'bad' | 'unknown';

export type AlertType =
  | 'port_scan'
  | 'brute_force'
  | 'ddos'
  | 'malware'
  | 'phishing'
  | 'c2_communication'
  | 'data_exfiltration';

export type AlertSeverity = 'critical' | 'high' | 'medium' | 'low';

export interface ASNStats {
  uniqueASNs: number;
  totalNetworks: number;
  suspiciousASNs: number;
  blockedASNs: number;
  newASNsToday: number;
  totalTraffic: number;
}

export interface TopASN {
  rank: number;
  asn: string;
  asNumber: number;
  organization: string;
  country: string;
  countryCode: string;
  prefixes: number;
  totalTraffic: number;
  bytesSent: number;
  bytesReceived: number;
  connections: number;
  reputation: ASNReputation;
  threatScore: number;
}

export interface ASNTraffic {
  asn: string;
  organization: string;
  traffic: number;
  timestamp: string;
}

export interface ASNDistribution {
  category: string;
  count: number;
}

export interface SuspiciousASN {
  asn: string;
  asNumber: number;
  organization: string;
  alertType: AlertType;
  severity: AlertSeverity;
  connections: number;
  detectedAt: string;
  description: string;
  sourceIps: string[];
  targetPorts: number[];
}

export interface CountryDistribution {
  country: string;
  countryCode: string;
  asnCount: number;
  traffic: number;
}

export interface RecentConnection {
  timestamp: string;
  sourceIp: string;
  destIp: string;
  asn: string;
  organization: string;
  country: string;
  protocol: string;
  port: number;
  bytes: number;
}

export interface ASNTrackingData {
  stats: ASNStats;
  topASNs: TopASN[];
  trafficByASN: ASNTraffic[];
  asnDistribution: ASNDistribution[];
  suspiciousActivity: SuspiciousASN[];
  countryDistribution: CountryDistribution[];
  recentConnections: RecentConnection[];
  lastUpdate: string;
}

export interface ASNFilters {
  reputation?: string;
  country?: string;
  minTraffic?: number;
  search?: string;
}
