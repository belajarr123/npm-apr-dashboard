export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface CPUStats {
  overallUsage: number;
  usageChange: number;
  systemLoad1m: number;
  coresAvailable: number;
  userCpu: number;
  systemCpu: number;
}

export interface CPUTimelinePoint {
  timestamp: string;
  usage: number;
  user: number;
  system: number;
}

export interface CPUCore {
  coreId: number;
  usage: number;
  status: 'low' | 'medium' | 'high';
}

export interface TopProcess {
  pid: number;
  processName: string;
  user: string;
  cpuPercent: number;
  memory: number;
  threads: number;
  uptime: string;
}

export interface CPUBreakdown {
  userSpace: number;
  system: number;
  ioWait: number;
  irq: number;
  steal: number;
  idle: number;
}

export interface SystemActivity {
  contextSwitches: number;
  interrupts: number;
  runningProcesses: number;
  blockedProcesses: number;
}

export interface CPUUsageData {
  stats: CPUStats;
  timeline: CPUTimelinePoint[];
  cores: CPUCore[];
  topProcesses: TopProcess[];
  breakdown: CPUBreakdown;
  systemActivity: SystemActivity;
  lastUpdate: string;
}
