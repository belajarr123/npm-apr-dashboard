import { useState, useEffect, useCallback } from 'react';
import { activeIncidentsApi } from '../api/activeIncidentsApi';
import {
  IncidentStats,
  IncidentTimeline,
  ActiveIncident,
  IncidentCategory,
  TeamMember,
  SLACompliance,
} from '../active-incidents-types';

export const useActiveIncidents = () => {
  const [stats, setStats] = useState<IncidentStats | null>(null);
  const [timeline, setTimeline] = useState<IncidentTimeline[]>([]);
  const [incidents, setIncidents] = useState<ActiveIncident[]>([]);
  const [categories, setCategories] = useState<IncidentCategory[]>([]);
  const [team, setTeam] = useState<TeamMember[]>([]);
  const [slaCompliance, setSlaCompliance] = useState<SLACompliance[]>([]);
  const [lastUpdate, setLastUpdate] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [currentFilter, setCurrentFilter] = useState<{
    severity?: string;
    status?: string;
    search?: string;
  }>({});

  const fetchAllData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);

      const data = await activeIncidentsApi.getAllData(currentFilter);
      
      setStats(data.stats);
      setTimeline(data.timeline);
      setIncidents(data.activeIncidents);
      setCategories(data.incidentCategories);
      setTeam(data.teamPerformance);
      setSlaCompliance(data.slaCompliance);
      setLastUpdate(data.lastUpdate);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
      console.error('Error fetching active incidents data:', err);
    } finally {
      setLoading(false);
    }
  }, [currentFilter]);

  useEffect(() => {
    fetchAllData();
    
    // Auto-refresh every 30 seconds
    const interval = setInterval(fetchAllData, 30000);
    
    return () => clearInterval(interval);
  }, [fetchAllData]);

  const filterBySeverity = useCallback((severity: string) => {
    setCurrentFilter(prev => ({
      ...prev,
      severity: severity === 'all' ? undefined : severity
    }));
  }, []);

  const filterByStatus = useCallback((status: string) => {
    setCurrentFilter(prev => ({
      ...prev,
      status: status === 'all' ? undefined : status
    }));
  }, []);

  const searchIncidents = useCallback((searchTerm: string) => {
    setCurrentFilter(prev => ({
      ...prev,
      search: searchTerm || undefined
    }));
  }, []);

  const clearFilters = useCallback(() => {
    setCurrentFilter({});
  }, []);

  return {
    stats,
    timeline,
    incidents,
    categories,
    team,
    slaCompliance,
    lastUpdate,
    loading,
    error,
    currentFilter,
    filterBySeverity,
    filterByStatus,
    searchIncidents,
    clearFilters,
    refresh: fetchAllData,
  };
};
