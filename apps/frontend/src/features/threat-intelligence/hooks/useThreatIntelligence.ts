import { useState, useEffect } from 'react';
import { threatIntelligenceApi } from '../api/threatIntelligenceApi';
import { ThreatIntelligenceData } from '../threat-intelligence-types';

export const useThreatIntelligence = () => {
  const [data, setData] = useState<ThreatIntelligenceData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await threatIntelligenceApi.getThreatIntelligence();
        setData(result);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    const interval = setInterval(fetchData, 60000); // Refresh every 60s
    return () => clearInterval(interval);
  }, []);

  return { data, loading, error };
};
