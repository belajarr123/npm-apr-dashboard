import React from 'react';
import { useEventCorrelation } from '../hooks/useEventCorrelation';
import { SkeletonLoader } from '../../../shared/ui/SkeletonLoader';
import CorrelationStatsGrid from './CorrelationStatsGrid';
import CorrelationTimelineChart from './CorrelationTimelineChart';
import CorrelatedIncidentsTable from './CorrelatedIncidentsTable';
import TopCorrelationRules from './TopCorrelationRules';
import AttackChainVisualization from './AttackChainVisualization';
import CorrelationCharts from './CorrelationCharts';

export const EventCorrelationDashboard: React.FC = () => {
  const { data, isLoading, error } = useEventCorrelation();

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
        <h3>Error loading event correlation data</h3>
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

  // Find a critical incident with attack chain for visualization
  const criticalIncidentWithChain = data.incidents.find(
    incident => incident.severity === 'critical' && incident.attackChain && incident.attackChain.length > 0
  );

  return (
    <div style={{ padding: '30px' }}>
      {/* Header */}
      <h2 style={{
        fontFamily: "'Rajdhani', sans-serif",
        fontSize: '2.5rem',
        marginBottom: '10px',
        background: 'linear-gradient(135deg, #aa00ff, #ff00aa)',
        WebkitBackgroundClip: 'text',
        WebkitTextFillColor: 'transparent',
        backgroundClip: 'text'
      }}>
        Event Correlation Engine
      </h2>
      
      <p style={{
        color: '#8891a3',
        marginBottom: '10px',
        fontSize: '1.1rem'
      }}>
        Advanced correlation analysis to detect complex attack patterns
      </p>
      
      <span style={{
        display: 'inline-block',
        padding: '6px 12px',
        background: 'rgba(170, 0, 255, 0.1)',
        border: '1px solid rgba(170, 0, 255, 0.3)',
        borderRadius: '6px',
        fontSize: '0.9rem',
        color: '#aa00ff',
        marginBottom: '30px'
      }}>
        ⏱️ Last Update: {data.stats.lastUpdate}
      </span>

      {/* Correlation Stats */}
      <CorrelationStatsGrid stats={data.stats} />

      {/* Timeline Chart */}
      <CorrelationTimelineChart timeline={data.timeline} />

      {/* Active Correlations Table */}
      <CorrelatedIncidentsTable incidents={data.incidents} />

      {/* Top Rules and Confidence Distribution */}
      <div className="chart-grid" style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(400px, 1fr))',
        gap: '20px',
        marginBottom: '30px'
      }}>
        <TopCorrelationRules topRules={data.topRules} />
        
        <div className="chart-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px'
        }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
            🎯 Correlation Confidence Distribution
          </h3>
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
                  <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Confidence Range</th>
                  <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Count</th>
                  <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Percentage</th>
                </tr>
              </thead>
              <tbody>
                {data.confidenceDistribution.map((dist, idx) => (
                  <tr key={idx} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                    <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{dist.range}</td>
                    <td style={{ 
                      padding: '12px', 
                      color: '#aa00ff', 
                      fontSize: '0.85rem',
                      fontWeight: '600',
                      fontFamily: "'JetBrains Mono', monospace"
                    }}>
                      {dist.count}
                    </td>
                    <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>
                      {dist.percentage.toFixed(1)}%
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {/* Attack Chain Visualization */}
      {criticalIncidentWithChain && (
        <AttackChainVisualization
          correlationId={criticalIncidentWithChain.correlationId}
          attackChain={criticalIncidentWithChain.attackChain!}
        />
      )}

      {/* Correlation Patterns Charts */}
      <CorrelationCharts
        topRules={data.topRules}
        attackPatterns={data.attackPatterns}
        severityBreakdown={data.severityBreakdown}
        confidenceDistribution={data.confidenceDistribution}
      />
    </div>
  );
};
