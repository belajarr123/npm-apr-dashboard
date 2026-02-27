export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface MemoryStats {
  memoryUsagePercent: number;
  memoryUsedGb: number;
  memoryTotalGb: number;
  availableGb: number;
  availablePercent: number;
  swapUsagePercent: number;
  swapUsedGb: number;
  swapTotalGb: number;
  pageFaultsPerSec: number;
  pageFaultsChange: number;
}

export interface MemoryOverview {
  usedGb: number;
  cacheGb: number;
  buffersGb: number;
  freeGb: number;
  totalGb: number;
}

export interface MemoryTimelinePoint {
  timestamp: string;
  usedPercent: number;
  cachePercent: number;
  bufferPercent: number;
}

export interface MemoryBreakdown {
  category: string;
  sizeGb: number;
  percentage: number;
  status: string;
}

export interface TopMemoryProcess {
  pid: number;
  processName: string;
  user: string;
  memoryRss: number;
  virtualMemory: number;
  shared: number;
  memoryPercent: number;
}

export interface SwapDetails {
  totalGb: number;
  usedGb: number;
  freeGb: number;
  usedPercent: number;
  swapInKb: number;
  swapOutKb: number;
  swappiness: number;
}

export interface MemoryPerformance {
  pageFaultsPerSec: number;
  majorFaultsPerSec: number;
  cacheHitRate: number;
  memoryPressure: string;
}

export interface MemoryUsageData {
  stats: MemoryStats;
  overview: MemoryOverview;
  timeline: MemoryTimelinePoint[];
  breakdown: MemoryBreakdown[];
  topProcesses: TopMemoryProcess[];
  swapDetails: SwapDetails;
  performance: MemoryPerformance;
  lastUpdate: string;
}
