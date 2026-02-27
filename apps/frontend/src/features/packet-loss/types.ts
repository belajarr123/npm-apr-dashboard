export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface PacketLossStats {
  packetLossRate: number;
  packetsSent: number;
  packetsLost: number;
  networkReliability: number;
  lossRateChange: number;
  packetsSentChange: number;
  packetsLostChange: number;
  reliabilityChange: number;
  packetsRetransmitted: number;
  packetsOutOfOrder: number;
}

export interface PacketLossTimelinePoint {
  timestamp: string;
  lossRate: number;
  packetsLost: number;
  packetsSent: number;
}

export interface InterfacePacketLoss {
  interface: string;
  label: string;
  packetsSent: number;
  packetsLost: number;
  lossRate: number;
  retransmits: number;
  outOfOrder: number;
  status: string;
}

export interface LossEvent {
  timestamp: string;
  interface: string;
  duration: number;
  packetsLost: number;
  lossRate: number;
  impact: string;
  status: string;
}

export interface DestinationLoss {
  destination: string;
  type: string;
  packetsSent: number;
  packetsLost: number;
  lossRate: number;
}

export interface HourlyLoss {
  hour: number;
  lossRate: number;
  packetsLost: number;
}

export interface QualityMetrics {
  packetDelivery: number;
  retransmissionRate: number;
  inOrderDelivery: number;
  overallReliability: number;
}

export interface LossDistribution {
  category: string;
  count: number;
  percent: number;
}

export interface PacketLossData {
  stats: PacketLossStats;
  timeline: PacketLossTimelinePoint[];
  interfaces: InterfacePacketLoss[];
  recentEvents: LossEvent[];
  topDestinations: DestinationLoss[];
  hourlyPattern: HourlyLoss[];
  qualityMetrics: QualityMetrics;
  lossDistribution: LossDistribution[];
  lastUpdate: string;
}

export interface PacketLossFilters {
  timeRange?: TimeRange;
}
