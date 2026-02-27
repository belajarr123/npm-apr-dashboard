export type AssetType =
  | 'server'
  | 'workstation'
  | 'router'
  | 'switch'
  | 'firewall'
  | 'iot'
  | 'printer'
  | 'mobile'
  | 'other';

export type AssetCriticality = 'high' | 'medium' | 'low';

export type AssetStatus = 'online' | 'offline' | 'unknown';

export interface GeoLocation {
  country: string;
  countryCode: string;
  city: string;
  latitude: number;
  longitude: number;
}

export interface Asset {
  id: string;
  ipAddress: string;
  macAddress: string;
  hostname: string;
  assetType: AssetType;
  criticality: AssetCriticality;
  status: AssetStatus;
  firstSeen: string;
  lastSeen: string;
  bytesSent: number;
  bytesReceived: number;
  connectionCount: number;
  openPorts: number[];
  services: string[];
  geoLocation?: GeoLocation;
}

export interface AssetStats {
  totalAssets: number;
  criticalAssets: number;
  onlineAssets: number;
  offlineAssets: number;
  unclassifiedAssets: number;
  newAssetsToday: number;
}

export interface AssetTypeDistribution {
  type: AssetType;
  count: number;
}

export interface CriticalityDistribution {
  criticality: AssetCriticality;
  count: number;
}

export interface TopCommunicator {
  ipAddress: string;
  hostname: string;
  totalBytes: number;
  connectionCount: number;
  assetType: AssetType;
}

export interface RecentActivity {
  timestamp: string;
  ipAddress: string;
  hostname: string;
  activityType: string;
  description: string;
}

export interface AssetInventoryData {
  stats: AssetStats;
  assets: Asset[];
  assetsByType: AssetTypeDistribution[];
  assetsByCriticality: CriticalityDistribution[];
  topCommunicators: TopCommunicator[];
  recentActivity: RecentActivity[];
  lastUpdate: string;
}

export interface AssetFilters {
  assetType?: string;
  criticality?: string;
  status?: string;
  search?: string;
}
