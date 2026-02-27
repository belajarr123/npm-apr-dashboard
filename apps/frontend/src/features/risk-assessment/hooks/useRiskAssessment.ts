import { useState, useEffect, useCallback } from 'react';
import { riskAssessmentApi } from '../api/riskAssessmentApi';
import { RiskAssessmentData } from '../risk-assessment-types';

export const useRiskAssessment = (autoRefresh: boolean = false, refreshInterval: number = 60000) => {
  const [data, setData] = useState<RiskAssessmentData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdate, setLastUpdate] = useState<Date>(new Date());

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await riskAssessmentApi.getAllData();
      setData(result);
      setLastUpdate(new Date(result.lastUpdate));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
    } finally {
      setLoading(false);
    }
  }, []);

  const filterRisks = useCallback(async (severity?: string, category?: string) => {
    try {
      setLoading(true);
      const risks = await riskAssessmentApi.getTopRisks(20, severity, category);
      if (data) {
        setData({ ...data, topRisks: risks });
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Filter failed');
    } finally {
      setLoading(false);
    }
  }, [data]);

  const searchRisks = useCallback(async (query: string) => {
    try {
      setLoading(true);
      const risks = await riskAssessmentApi.searchRisks(query);
      if (data) {
        setData({ ...data, topRisks: risks });
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Search failed');
    } finally {
      setLoading(false);
    }
  }, [data]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  useEffect(() => {
    if (autoRefresh) {
      const interval = setInterval(fetchData, refreshInterval);
      return () => clearInterval(interval);
    }
  }, [autoRefresh, refreshInterval, fetchData]);

  return {
    data,
    loading,
    error,
    lastUpdate,
    refresh: fetchData,
    filterRisks,
    searchRisks,
  };
};
