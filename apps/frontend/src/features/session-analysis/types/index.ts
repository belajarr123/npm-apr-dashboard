export type SessionState = 'established' | 'closed' | 'suspicious' | 'failed';
export type SessionProtocol = 'http' | 'https' | 'ssh' | 'dns' | 'other';

export interface SessionStats {
  activeSessions: number;
  avgDuration: number;
  longSessions: number;
  failedSessions: number;
  totalBytes: number;
}

export interface NetworkSession {
  sessionId: string;
  sourceIp: string;
  sourcePort: number;
  destIp: string;
  destPort: number;
  protocol: SessionProtocol;
  state: SessionState;
  duration: number;
  bytesSent: number;
  bytesReceived: number;
}

export interface LongSession {
  sessionId: string;
  sourceHost: string;
  destIp: string;
  destPort: number;
  duration: number;
  dataTransferred: number;
}

export interface TimelinePoint {
  timestamp: string;
  sessionCount: number;
}

export interface ProtocolDist {
  protocol: SessionProtocol;
  count: number;
}

export interface SessionAnalysisData {
  stats: SessionStats;
  activeSessions: NetworkSession[];
  longSessions: LongSession[];
  sessionTimeline: TimelinePoint[];
  protocolDist: ProtocolDist[];
  lastUpdate: string;
}

export interface SessionFilters {
  protocol?: string;
  state?: string;
  search?: string;
}
