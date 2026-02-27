// database-performance-types.ts - UPDATED WITH QUERY FIELD

export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface DatabasePerformanceData {
  stats: DatabaseStats;
  instances: DatabaseInstance[];
  slowQueries: SlowQuery[];
  topQueries: TopQuery[];
  recentQueries: QueryDetail[];
  cacheMetrics: CacheMetrics;
  lockMetrics: LockMetrics;
  lastUpdate: string;
}

export interface DatabaseStats {
  avgQueryTime: number;
  avgQueryTimeChange: number;
  queriesPerSecond: number;
  queriesPerSecondChange: number;
  activeConnections: number;
  activeConnectionsPercent: number;
  slowQueries: number;
  slowQueriesChange: number;
}

export interface DatabaseInstance {
  instance: string;
  type: string;
  status: string;
  queriesPerSec: number;
  avgQueryTime: number;
  connections: number;
  maxConnections: number;
  cpu: number;
  memory: number;
}

export interface SlowQuery {
  query: string;
  database: string;
  executionTime: number;
  rowsExamined: number;
  rowsReturned: number;
  timestamp: string;
}

export interface TopQuery {
  rank: number;
  queryPattern: string;
  count: number;
  avgTime: number;
  totalTime: number;
}

// UPDATED: Query Detail Interface with optional query field
export interface QueryDetail {
  timestamp: string;
  sourceIp: string;
  sourcePort: number;
  destIp: string;
  destPort: number;
  databaseType: string;
  duration: number;
  status: string;
  bytesSent: number;
  bytesReceived: number;
  query?: string; // Optional: SQL/NoSQL query text or connection description
}

export interface CacheMetrics {
  hitRate: number;
  missRate: number;
  evictionRate: number;
}

export interface LockMetrics {
  activeLocks: number;
  lockWaitTime: number;
  deadlocks24h: number;
  transactionsPerSec: number;
}