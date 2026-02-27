import React from 'react';
import { useAPM } from '../hooks/useAPM';
import { APMStatsGrid } from './APMStatsGrid';
import { ApplicationHealthGrid } from './ApplicationHealthGrid';
import { ResponseTimeChart } from './ResponseTimeChart';
import { TopTransactionsTable } from './TopTransactionsTable';
import { ErrorDistributionChart } from './ErrorDistributionChart';
import { ThroughputChart } from './ThroughputChart';
import { RecentErrorsTable } from './RecentErrorsTable';
import { DatabasePerformanceTable } from './DatabasePerformanceTable';
import { ExternalServicesTable } from './ExternalServicesTable';
import { UXMetricsGrid } from './UXMetricsGrid';
import { ResourceUsageGrid } from './ResourceUsageGrid';

export const APMDashboard: React.FC = () => {
  const {
    stats,
    appHealth,
    transactions,
    errors,
    databases,
    externalServices,
    uxMetrics,
    resources,
    timeline,
    errorDistribution,
    throughput,
    loading,
    error,
    filterErrors,
  } = useAPM();

  if (loading && !stats) {
    return (
      <div style={{ textAlign: 'center', padding: '40px', color: '#00ffff' }}>
        <div style={{ fontSize: '1.5rem', marginBottom: '10px' }}>📊</div>
        <div>Loading APM dashboard...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div style={{
        textAlign: 'center',
        padding: '40px',
        color: '#ff0066',
        background: 'rgba(255, 0, 102, 0.1)',
        borderRadius: '12px',
        margin: '20px'
      }}>
        <div style={{ fontSize: '1.5rem', marginBottom: '10px' }}>❌</div>
        <div>Error: {error}</div>
      </div>
    );
  }

  return (
    <div className="apm-dashboard">
      <APMStatsGrid stats={stats} />

      <div className="chart-grid">
        <ApplicationHealthGrid applications={appHealth} />
        <ResponseTimeChart data={timeline} />
      </div>

      <TopTransactionsTable transactions={transactions} />

      <div className="chart-grid">
        <ErrorDistributionChart data={errorDistribution} />
        <ThroughputChart data={throughput} />
      </div>

      <RecentErrorsTable errors={errors} onFilterChange={filterErrors} />

      <div className="chart-grid">
        <DatabasePerformanceTable databases={databases} />
        <ExternalServicesTable services={externalServices} />
      </div>

      <UXMetricsGrid metrics={uxMetrics} />

      <ResourceUsageGrid resources={resources} />
    </div>
  );
};
