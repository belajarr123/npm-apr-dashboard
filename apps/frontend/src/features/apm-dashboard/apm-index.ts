// APM Dashboard barrel exports
// Re-export all types from apm-types
export type {
  APMStats,
  ApplicationHealth,
  TopTransaction,
  ExternalService,
  UXMetric,
  ResourceUsage,
  ResponseTimeline,
  ErrorDistribution,
  ThroughputData,
  ErrorEntry,
  DatabasePerf,
} from './apm-types';

// Re-export APMDashboard type with an alias to avoid conflict
export type { APMDashboard as APMDashboardData } from './apm-types';

// Export API
export { apmApi } from './api/apmApi';

// Export hooks
export { useAPM } from './hooks/useAPM';

// Export components
export { APMPage } from './components/APMPage';
export { APMDashboard } from './components/APMDashboard';
export { APMStatsGrid } from './components/APMStatsGrid';
export { ApplicationHealthGrid } from './components/ApplicationHealthGrid';
export { DatabasePerformanceTable } from './components/DatabasePerformanceTable';
export { ErrorDistributionChart } from './components/ErrorDistributionChart';
export { ExternalServicesTable } from './components/ExternalServicesTable';
export { RecentErrorsTable } from './components/RecentErrorsTable';
export { ResourceUsageGrid } from './components/ResourceUsageGrid';
export { ResponseTimeChart } from './components/ResponseTimeChart';
export { ThroughputChart } from './components/ThroughputChart';
export { TopTransactionsTable } from './components/TopTransactionsTable';
export { UXMetricsGrid } from './components/UXMetricsGrid';