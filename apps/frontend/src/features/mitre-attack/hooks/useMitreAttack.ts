// hooks/useMitreAttack.ts
import { useState, useEffect, useRef } from 'react';
import { fetchMitreMatrix } from '../api/mitreAttackApi';
import type { MitreAttackResponse } from '../mitre-attack-types';

export const useMitreAttack = (timeRange: string) => {
  const [data, setData]       = useState<MitreAttackResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError]     = useState<string | null>(null);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    let cancelled = false;

    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await fetchMitreMatrix(timeRange);
        if (!cancelled) {
          setData(result);
          setError(null);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Unknown error');
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    };

    fetchData();
    timerRef.current = setInterval(fetchData, 60_000); // 60s — selaras staleTime detail module
    return () => {
      cancelled = true;
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [timeRange]);

  return { data, loading, error };
};
