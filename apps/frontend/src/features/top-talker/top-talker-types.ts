export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface TopTalkerStats {
  totalHosts: number;
  totalConversations: number;
  totalTrafficBytes: number;
  avgBytesPerHost: number;
  totalHostsChange: number;
  conversationsChange: number;
  trafficChange: number;
  avgBytesChange: number;
}

export interface TopHost {
  rank: number;
  ipAddress: string;
  hostname: string;
  totalBytes: number;
  bytesSent: number;
  bytesReceived: number;
  connections: number;
  trafficPercent: number;
  hostType: string;
}

export interface Conversation {
  rank: number;
  sourceIp: string;
  sourceHostname: string;
  destIp: string;
  destHostname: string;
  totalBytes: number;
  packets: number;
  duration: number;
  protocol: string;
  trafficPercent: number;
}

export interface TopTalkerTimeline {
  timestamp: string;
  topHost: string;
  bytes: number;
}

export interface ProtocolBreakdown {
  protocol: string;
  bytes: number;
  packets: number;
  connections: number;
  trafficPercent: number;
}

export interface HostCategory {
  category: string;
  hostCount: number;
  totalBytes: number;
  trafficPercent: number;
}

export interface TrafficDirection {
  host: string;
  inboundBytes: number;
  outboundBytes: number;
  totalBytes: number;
  inboundPercent: number;
  outboundPercent: number;
}

export interface GeographicDistribution {
  country: string;
  hostCount: number;
  totalBytes: number;
  trafficPercent: number;
}

export interface TopTalkerData {
  stats: TopTalkerStats;
  topTalkersByBytes: TopHost[];
  topTalkersByConnections: TopHost[];
  topConversations: Conversation[];
  timeline: TopTalkerTimeline[];
  protocolBreakdown: ProtocolBreakdown[];
  hostCategories: HostCategory[];
  trafficDirection: TrafficDirection[];
  geographicDistribution: GeographicDistribution[];
  lastUpdate: string;
}

export interface TopTalkerFilters {
  timeRange?: TimeRange;
}
