export type DeviceType = 'router' | 'switch' | 'firewall' | 'server' | 'workstation' | 'iot' | 'unknown';
export type DeviceStatus = 'online' | 'offline' | 'warning';

export interface MappingStats {
  discoveredDevices: number;
  networkSegments: number;
  activeScans: number;
  unmappedDevices: number;
}

export interface Device {
  id: string;
  name: string;
  type: DeviceType;
  ipAddress: string;
  macAddress: string;
  connections: number;
  uptime: string;
  status: DeviceStatus;
  firstSeen: string;
  lastSeen: string;
  vlanId?: number;
  subnet: string;
}

export interface GraphNode {
  id: string;
  label: string;
  type: DeviceType;
  status: DeviceStatus;
  ip: string;
  layer: 'core' | 'distribution' | 'access';
}

export interface GraphEdge {
  source: string;
  target: string;
  protocol?: string;
  bandwidth?: number;
}

export interface NetworkGraph {
  nodes: GraphNode[];
  edges: GraphEdge[];
}

export interface DeviceTypeDistribution {
  type: DeviceType;
  count: number;
}

export interface DeviceSegmentDistribution {
  segment: string;
  count: number;
}

export interface DiscoveryScan {
  id: string;
  name: string;
  targetRange: string;
  status: 'complete' | 'running' | 'failed';
  discoveredCount: number;
  duration: string;
  lastRun: string;
}

export interface NetworkMappingData {
  stats: MappingStats;
  devices: Device[];
  networkGraph: NetworkGraph;
  devicesByType: DeviceTypeDistribution[];
  devicesBySegment: DeviceSegmentDistribution[];
  discoveryScans: DiscoveryScan[];
  lastUpdate: string;
}

export interface NetworkFilters {
  deviceType?: string;
  status?: string;
  subnet?: string;
}
