import { useState, useEffect, useCallback } from 'react';
import { apmApi } from '../api/apmApi';
import { APMDashboard } from '../apm-types';

export const useAPM = () => {
  const [dashboard, setDashboard] = useState<APMDashboard | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [errorFilter, setErrorFilter] = useState<string>('all');

  const fetchDashboard = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await apmApi.getDashboard();
      setDashboard(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch APM dashboard');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchDashboard();
    const interval = setInterval(fetchDashboard, 30000);
    return () => clearInterval(interval);
  }, [fetchDashboard]);

  const filterErrors = useCallback((category: string) => {
    setErrorFilter(category);
  }, []);

  const filteredErrors = dashboard?.recent_errors?.filter(err => 
    errorFilter === 'all' || err.category === errorFilter
  ) || [];

  return {
    dashboard,
    stats: dashboard?.stats || null,
    appHealth: dashboard?.application_health || [],
    transactions: dashboard?.top_transactions || [],
    externalServices: dashboard?.external_services || [],
    uxMetrics: dashboard?.ux_metrics || [],
    resources: dashboard?.resource_usage || [],
    timeline: dashboard?.response_timeline || [],
    errorDistribution: dashboard?.error_distribution || [],
    throughput: dashboard?.throughput || [],
    errors: filteredErrors,
    databases: dashboard?.database_performance || [],
    loading,
    error,
    refresh: fetchDashboard,
    filterErrors,
  };
};