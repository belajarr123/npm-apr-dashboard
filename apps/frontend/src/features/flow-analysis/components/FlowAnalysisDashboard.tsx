import React from 'react';
import { useFlowAnalysis } from '../hooks/useFlowAnalysis';
import { FlowStatsGrid } from './FlowStatsGrid';
import { FlowTimelineChart } from './FlowTimelineChart';
import { ActiveFlowsTable } from './ActiveFlowsTable';
import { FlowDistributionCharts } from './FlowDistributionCharts';
import { TopSourcesTable } from './TopSourcesTable';
import { TopDestPortsTable } from './TopDestPortsTable';
import { FlowPatternsGrid } from './FlowPatternsGrid';
import { FlowDirectionChart } from './FlowDirectionChart';
import { FlowStatsSummaryTable } from './FlowStatsSummaryTable';
import { TimeRange, FlowFilter } from '../flow-types';

interface FlowAnalysisDashboardProps {
  timeRange: TimeRange;
  flowFilter: FlowFilter;
  onTimeRangeChange: (range: TimeRange) => void;
  onFlowFilterChange: (filter: FlowFilter) => void;
}

export const FlowAnalysisDashboard: React.FC<FlowAnalysisDashboardProps> = ({
  timeRange,
  flowFilter,
  onTimeRangeChange,
  onFlowFilterChange,
}) => {
  const { data, loading, error } = useFlowAnalysis({ timeRange, flowFilter });

  // 1. Handling Loading State
  if (loading) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '400px',
        color: '#00ffff',
        fontSize: '1.2rem',
        fontFamily: "'Rajdhani', sans-serif"
      }}>
        <div className="loading-spinner"></div>
        INITIALIZING FLOW ANALYSIS SCAN...
      </div>
    );
  }

  // 2. Handling Error State
  if (error) {
    return (
      <div style={{ 
        padding: '30px', 
        background: 'rgba(255, 0, 0, 0.1)', 
        border: '1px solid #ff4d4d', 
        borderRadius: '8px',
        color: '#ff4d4d',
        margin: '20px'
      }}>
        <h3>⚠️ Analysis Error</h3>
        <p>{error}</p>
        <button 
          onClick={() => window.location.reload()}
          style={{ 
            marginTop: '10px', 
            padding: '8px 16px', 
            background: '#ff4d4d', 
            color: 'white', 
            border: 'none', 
            borderRadius: '4px',
            cursor: 'pointer' 
          }}
        >
          Retry Connection
        </button>
      </div>
    );
  }

  // 3. Handling Null Data (Pencegahan Utama agar tidak Blank)
  if (!data) {
    return (
      <div style={{ textAlign: 'center', padding: '100px', color: '#8891a3' }}>
        No network flow data received from the sensor.
      </div>
    );
  }

  return (
    <div className="flow-analysis-dashboard">
      {/* Header Section */}
      <div className="dashboard-header" style={{ marginBottom: '30px', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end' }}>
        <div>
          <h2 style={{ fontSize: '2rem', color: '#e0e6ed', marginBottom: '5px' }}>Network Flow Analysis</h2>
          <p style={{ color: '#8891a3' }}>Real-time NetFlow/sFlow traffic analysis and visualization</p>
          <span className="last-update" style={{ fontSize: '0.85rem', color: '#00ffff' }}>
            ⏱️ Last Update: {data.lastUpdate || new Date().toLocaleTimeString()}
          </span>
        </div>
        
        <div className="time-range-selector" style={{ display: 'flex', gap: '8px' }}>
          {(['1h', '6h', '24h', '7d', '30d'] as TimeRange[]).map((range) => (
            <button
              key={range}
              className={timeRange === range ? 'active' : ''}
              onClick={() => onTimeRangeChange(range)}
              style={{
                padding: '6px 12px',
                background: timeRange === range ? 'rgba(0, 255, 255, 0.15)' : 'rgba(10, 25, 47, 0.5)',
                border: `1px solid ${timeRange === range ? '#00ffff' : '#233554'}`,
                color: timeRange === range ? '#00ffff' : '#8891a3',
                borderRadius: '4px',
                cursor: 'pointer',
                transition: 'all 0.2s'
              }}
            >
              {range}
            </button>
          ))}
        </div>
      </div>

      {/* Stats Grid */}
      <FlowStatsGrid stats={data.stats} />
      
      {/* Timeline Chart - Safe Guard with empty array */}
      <FlowTimelineChart timeline={data.timeline || []} />
      
      {/* Active Flows Table */}
      <ActiveFlowsTable 
        flows={data.activeFlows || []}
        currentFilter={flowFilter}
        onFilterChange={onFlowFilterChange}
      />
      
      {/* Distributions (Size & Duration) */}
      <FlowDistributionCharts 
        sizeDistribution={data.sizeDistribution || []}
        durationDistribution={data.durationDistribution || []}
      />
      
      {/* Top Sources & Ports Grid */}
      <div className="chart-grid" style={{ 
        display: 'grid', 
        gridTemplateColumns: 'repeat(auto-fit, minmax(450px, 1fr))', 
        gap: '20px', 
        marginTop: '20px' 
      }}>
        <TopSourcesTable sources={data.topSources || []} />
        <TopDestPortsTable ports={data.topDestPorts || []} />
      </div>

      {/* Patterns & Anomalies */}
      <div style={{ marginTop: '20px' }}>
        <FlowPatternsGrid patterns={data.patterns || []} />
      </div>

      {/* Direction & Summary Grid */}
      <div className="chart-grid" style={{ 
        display: 'grid', 
        gridTemplateColumns: 'repeat(auto-fit, minmax(450px, 1fr))', 
        gap: '20px', 
        marginTop: '20px',
        marginBottom: '40px'
      }}>
        <FlowDirectionChart directions={data.directionDistribution || []} />
        <FlowStatsSummaryTable summary={data.statsSummary || []} />
      </div>
    </div>
  );
};