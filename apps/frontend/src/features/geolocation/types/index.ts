// types/index.ts

export type RiskLevel = 'low' | 'medium' | 'high' | 'critical';

export interface GeoStats {
  uniqueCountries: number;
  totalConnections: number;
  connections24h: number;
  highRiskCountries: number;
  blockedCountries: number;
  anomalies: number;
  totalTrafficBytes: number;
  totalTrafficGB: number;
}

export interface CountryTraffic {
  rank: number;
  country: string;
  countryCode: string;
  connections: number;
  trafficBytes: number;
  trafficHuman: string;
  uniqueIps: number;
  riskLevel: RiskLevel;
  avgBytes: number;
  percentage: number;
}

export interface RegionDistribution {
  region: string;
  connections: number;
  percentage: number;
  trafficBytes: number;
}

export interface GeoTimelinePoint {
  timestamp: string;
  connections: number;
  trafficBytes: number;
  uniqueIps: number;
}

export interface RiskCountry {
  country: string;
  countryCode: string;
  riskLevel: RiskLevel;
  riskScore: number;
  connections: number;
  threatEvents: number;
  blockedEvents: number;
  reason: string;
}

export interface ConnectionType {
  protocol: string;
  count: number;
  percentage: number;
  trafficBytes: number;
}

export interface GeolocationData {
  stats: GeoStats;
  countryTraffic: CountryTraffic[];
  regionDist: RegionDistribution[];
  timeline: GeoTimelinePoint[];
  riskCountries: RiskCountry[];
  connectionTypes: ConnectionType[];
  lastUpdate: string;
}

export interface GeolocationError {
  error: string;
  details?: string;
}
