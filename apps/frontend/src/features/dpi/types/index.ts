// types/index.ts

export type ProtocolStatus = 'normal' | 'suspicious' | 'malicious' | 'blocked';

export interface PacketFlags {
  syn: boolean;
  ack: boolean;
  fin: boolean;
  rst: boolean;
  psh: boolean;
  urg: boolean;
}

export interface DPIStats {
  packetsAnalyzed: number;
  packetsLast24h: number;
  protocolsDetected: number;
  suspiciousPatterns: number;
  maliciousPayloads: number;
  blockedPackets: number;
  totalBytes: number;
  totalBytesGB: number;
  avgPacketSize: number;
}

export interface ProtocolAnalysis {
  protocol: string;
  packetCount: number;
  totalBytes: number;
  bytesHuman: string;
  trafficPercent: number;
  avgPacketSize: number;
  status: ProtocolStatus;
  uniqueFlows: number;
  firstSeen: string;
  lastSeen: string;
}

export interface PacketCapture {
  id: string;
  timestamp: string;
  sourceIp: string;
  sourcePort: number;
  destIp: string;
  destPort: number;
  protocol: string;
  appProtocol: string;
  size: number;
  flags: PacketFlags;
  flagsString: string;
  payloadSize: number;
  hasPayload: boolean;
  status: ProtocolStatus;
}

export interface DPITimelinePoint {
  timestamp: string;
  packetCount: number;
  bytesTotal: number;
  protocols: number;
  suspicious: number;
}

export interface PayloadAnalysis {
  payloadType: string;
  count: number;
  totalSize: number;
  percentage: number;
  suspiciousRate: number;
  examples?: string[];
}

export interface ApplicationProtocol {
  protocol: string;
  count: number;
  bytes: number;
  percentage: number;
  port?: number;
  description?: string;
}

export interface DPIData {
  stats: DPIStats;
  protocolAnalysis: ProtocolAnalysis[];
  packetCaptures: PacketCapture[];
  timeline: DPITimelinePoint[];
  payloadAnalysis: PayloadAnalysis[];
  applicationProto: ApplicationProtocol[];
  lastUpdate: string;
}

export interface DPIFilters {
  timeRange?: string;
  protocol?: string;
  status?: string;
  sourceIp?: string;
  destIp?: string;
}

export interface DPIError {
  error: string;
  details?: string;
}
