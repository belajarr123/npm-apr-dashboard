// ─── Network Stats ───────────────────────────────────────────────────────────

export interface NetworkStats {
  totalDevices: number;
  devicesDelta: number;
  bandwidthGbps: number;
  bandwidthPercent: number;
  activeConnections: number;
  connectionsDelta: number;
  networkIssues: number;
  issuesResolved: number;
}

// ─── Topology ────────────────────────────────────────────────────────────────

export type NodeStatus = 'online' | 'degraded' | 'offline';

export interface TopologyNode {
  name: string;
  status: NodeStatus;
  icon: string;
  devices?: number;
  ports?: number;
  clients?: number;
}

export interface TopologyHealth {
  gateway: TopologyNode[];
  core: TopologyNode[];
  distribution: TopologyNode[];
  access: TopologyNode[];
}

// ─── Traffic Timeline ────────────────────────────────────────────────────────

export interface TrafficTimelinePoint {
  timestamp: string;
  inbound: number;
  outbound: number;
  total: number;
}

// ─── Protocol Distribution ───────────────────────────────────────────────────

export interface ProtocolDistribution {
  protocol: string;
  count: number;
  percentage: number;
  bytes: number;
}

// ─── Top Talkers ─────────────────────────────────────────────────────────────

export interface TopTalker {
  rank: number;
  ipAddress: string;
  hostname: string;
  bandwidth: number;
  connections: number;
  location: string;
}

// ─── Network Segments ────────────────────────────────────────────────────────

export interface NetworkSegment {
  name: string;
  icon: string;
  subnet: string;
  devices: number;
  usagePercent: number;
  status: string;
}

// ─── Health Indicators ───────────────────────────────────────────────────────

export type HealthStatus = 'excellent' | 'good' | 'warning' | 'critical';

export interface HealthIndicator {
  metric: string;
  current: string;
  threshold: string;
  status: HealthStatus;
  trend: string;
}

// ─── Full API Response ───────────────────────────────────────────────────────

export interface NetworkOverviewData {
  stats: NetworkStats;
  topologyHealth: TopologyHealth;
  trafficTimeline: TrafficTimelinePoint[];
  protocolDist: ProtocolDistribution[];
  topTalkers: TopTalker[];
  networkSegments: NetworkSegment[];
  healthIndicators: HealthIndicator[];
  lastUpdate: string;
}
