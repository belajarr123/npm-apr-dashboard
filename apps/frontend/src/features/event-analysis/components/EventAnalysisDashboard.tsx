import React from 'react';
import { useEventAnalysis } from '../hooks/useEventAnalysis';
import { SkeletonLoader } from '../../../shared/ui/SkeletonLoader';
import EventStatsGrid from './EventStatsGrid';
import EventCharts from './EventCharts';
import RecentEventsTable from './RecentEventsTable';
import EventTables from './EventTables';
import EventDeepDiveAnalysis from './EventDeepDiveAnalysis';

export const EventAnalysisDashboard: React.FC = () => {
  const { data, isLoading, error } = useEventAnalysis();

  if (isLoading) {
    return (
      <div style={{ padding: '30px' }}>
        <SkeletonLoader type="dashboard" />
      </div>
    );
  }

  if (error) {
    return (
      <div style={{
        padding: '30px',
        textAlign: 'center',
        color: '#ef4444'
      }}>
        <h3>Error loading event analysis data</h3>
        <p>{error instanceof Error ? error.message : 'An unknown error occurred'}</p>
      </div>
    );
  }

  if (!data) {
    return (
      <div style={{
        padding: '30px',
        textAlign: 'center',
        color: '#8891a3'
      }}>
        <h3>No data available</h3>
      </div>
    );
  }

  return (
    <div style={{ padding: '30px' }}>
      {/* Header */}
      <h2 style={{
        fontFamily: "'Rajdhani', sans-serif",
        fontSize: '2.5rem',
        marginBottom: '10px',
        background: 'linear-gradient(135deg, #00ffff, #00ff88)',
        WebkitBackgroundClip: 'text',
        WebkitTextFillColor: 'transparent',
        backgroundClip: 'text'
      }}>
        Event Analysis Dashboard
      </h2>
      
      <p style={{
        color: '#8891a3',
        marginBottom: '10px',
        fontSize: '1.1rem'
      }}>
        Deep dive analysis of security events from Zeek and Suricata
      </p>
      
      <span style={{
        display: 'inline-block',
        padding: '6px 12px',
        background: 'rgba(0, 255, 255, 0.1)',
        border: '1px solid rgba(0, 255, 255, 0.3)',
        borderRadius: '6px',
        fontSize: '0.9rem',
        color: '#00ffff',
        marginBottom: '30px'
      }}>
        ⏱️ Last Update: {data.stats.lastUpdate}
      </span>

      {/* Event Stats */}
      <EventStatsGrid stats={data.stats} />

      {/* Charts */}
      <EventCharts
        eventVolume={data.eventVolume}
        eventSources={data.eventSources}
        eventTypes={data.eventTypes}
        zeekEvents={data.zeekEvents}
        suricataEvents={data.suricataEvents}
      />

      {/* Recent Events Table */}
      <RecentEventsTable events={data.recentEvents} />

      {/* Top Talkers & Event Types */}
      <EventTables
        topGenerators={data.topGenerators}
        topEventTypes={data.topEventTypes}
      />

      {/* Deep Dive Analysis */}
      <EventDeepDiveAnalysis deepDive={data.deepDive} />
    </div>
  );
};
