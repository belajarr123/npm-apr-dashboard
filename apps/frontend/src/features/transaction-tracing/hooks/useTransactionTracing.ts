import { useState, useEffect, useCallback } from 'react';
import { TransactionTracingData, TraceDetails, TraceSearchParams } from '../transaction-tracing-types';
import { transactionTracingApi } from '../api/transactionTracingApi';

export const useTransactionTracing = (autoRefresh = true, refreshInterval = 30000) => {
  const [data, setData] = useState<TransactionTracingData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const result = await transactionTracingApi.getTransactionTracingData();
      setData(result);
      setError(null);
    } catch (err) {
      setError(err as Error);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();

    if (autoRefresh) {
      const interval = setInterval(fetchData, refreshInterval);
      return () => clearInterval(interval);
    }
  }, [fetchData, autoRefresh, refreshInterval]);

  return { data, loading, error, refetch: fetchData };
};

export const useTraceDetails = (traceId: string | null) => {
  const [data, setData] = useState<TraceDetails | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    if (!traceId) {
      setData(null);
      return;
    }

    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await transactionTracingApi.getTraceDetails(traceId);
        setData(result);
        setError(null);
      } catch (err) {
        setError(err as Error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [traceId]);

  return { data, loading, error };
};

export const useTraceSearch = () => {
  const [data, setData] = useState<TransactionTracingData | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const search = useCallback(async (params: TraceSearchParams) => {
    try {
      setLoading(true);
      const result = await transactionTracingApi.searchTraces(params);
      setData(result);
      setError(null);
    } catch (err) {
      setError(err as Error);
    } finally {
      setLoading(false);
    }
  }, []);

  return { data, loading, error, search };
};
