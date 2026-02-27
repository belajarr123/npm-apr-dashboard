import { useState, useEffect } from 'react';
import { incidentResponseApi } from '../api/incidentResponseApi';
import { IncidentResponseData } from '../incident-response-types';

export const useIncidentResponse = () => {
  const [data, setData] = useState<IncidentResponseData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const result = await incidentResponseApi.getIncidentResponse();
        setData(result);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
    const interval = setInterval(fetchData, 30000); // Refresh every 30s
    return () => clearInterval(interval);
  }, []);

  return { data, loading, error };
};
