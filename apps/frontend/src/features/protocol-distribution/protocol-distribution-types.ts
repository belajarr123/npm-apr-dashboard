export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface ProtocolStats {
  dominantProtocol: string;
  dominantPercent: number;
  activeProtocols: number;
  applicationPercent: number;
  encryptedPercent: number;
  encryptedChange: number;
}

export interface ProtocolDistribution {
  protocol: string;
  bytes: number;
  packets: number;
  trafficPercent: number;
}

export interface ProtocolTrend {
  timestamp: string;
  protocols: { [key: string]: number };
}

export interface ProtocolDetail {
  protocol: string;
  layer: string;
  trafficVolume: number;
  packets: number;
  connections: number;
  trafficPercent: number;
  avgPacketSize: number;
  status: string;
  trend: string;
}

export interface LayerDistribution {
  layer: string;
  layerNumber: string;
  layerName: string;
  protocols: string;
  trafficVolume: number;
  trafficPercent: number;
}

export interface ApplicationProtocol {
  name: string;
  port: string;
  trafficVolume: number;
  trafficPercent: number;
  encrypted: boolean;
  icon: string;
}

export interface EncryptionStatus {
  status: string;
  trafficVolume: number;
  trafficPercent: number;
}

export interface SecurityRecommendation {
  type: string;
  title: string;
  description: string;
  severity: string;
}

export interface ProtocolDistributionData {
  stats: ProtocolStats;
  protocolDistribution: ProtocolDistribution[];
  protocolTrends: ProtocolTrend[];
  protocolDetails: ProtocolDetail[];
  layerDistribution: LayerDistribution[];
  applicationProtocols: ApplicationProtocol[];
  encryptionStatus: EncryptionStatus[];
  securityRecommendations: SecurityRecommendation[];
  lastUpdate: string;
}

export interface ProtocolDistributionFilters {
  timeRange?: TimeRange;
}
