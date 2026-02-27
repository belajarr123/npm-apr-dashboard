import React from 'react';
import type { TopEventGenerator, TopEventType, SeverityLevel } from '../types';

interface EventTablesProps {
  topGenerators: TopEventGenerator[];
  topEventTypes: TopEventType[];
}

const EventTables: React.FC<EventTablesProps> = ({ topGenerators, topEventTypes }) => {
  const getStatusColor = (status: TopEventGenerator['status']) => {
    switch (status) {
      case 'investigating': return '#fbbf24';
      case 'monitoring': return '#00ffff';
      case 'normal': return '#22c55e';
      case 'blocked': return '#ef4444';
      default: return '#64748b';
    }
  };

  const getStatusLabel = (status: TopEventGenerator['status']) => {
    switch (status) {
      case 'investigating': return 'Investigating';
      case 'monitoring': return 'Monitoring';
      case 'normal': return 'Normal';
      case 'blocked': return 'Blocked';
      default: return 'Unknown';
    }
  };

  const getSeverityColor = (severity: SeverityLevel) => {
    switch (severity) {
      case 'critical': return '#ef4444';
      case 'high': return '#f97316';
      case 'medium': return '#fbbf24';
      case 'low': return '#22c55e';
      default: return '#64748b';
    }
  };

  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  };

  return (
    <div className="chart-grid" style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(500px, 1fr))',
      gap: '20px',
      marginBottom: '30px'
    }}>
      <div className="table-card" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 255, 255, 0.2)',
        borderRadius: '12px',
        padding: '20px'
      }}>
        <h3 style={{
          fontSize: '1.1rem',
          fontWeight: '600',
          marginBottom: '15px',
          color: '#e8edf4'
        }}>
          👥 Top Event Generators (Last 24h)
        </h3>
        <div style={{ overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Rank</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>IP Address</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Hostname</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Events</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Severity Breakdown</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Status</th>
              </tr>
            </thead>
            <tbody>
              {topGenerators.map((gen) => (
                <tr key={gen.rank} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                  <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontWeight: '600' }}>{gen.rank}</td>
                  <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontFamily: "'JetBrains Mono', monospace" }}>{gen.ipAddress}</td>
                  <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{gen.hostname}</td>
                  <td style={{ padding: '12px', color: '#00ffff', fontSize: '0.85rem', fontWeight: '600' }}>{formatNumber(gen.totalEvents)}</td>
                  <td style={{ padding: '12px' }}>
                    <div style={{ display: 'flex', gap: '5px', flexWrap: 'wrap' }}>
                      {gen.severityBreakdown.critical > 0 && (
                        <span style={{
                          padding: '2px 8px',
                          borderRadius: '10px',
                          fontSize: '0.7rem',
                          fontWeight: '600',
                          background: 'rgba(239, 68, 68, 0.2)',
                          color: '#ef4444'
                        }}>
                          C:{formatNumber(gen.severityBreakdown.critical)}
                        </span>
                      )}
                      {gen.severityBreakdown.high > 0 && (
                        <span style={{
                          padding: '2px 8px',
                          borderRadius: '10px',
                          fontSize: '0.7rem',
                          fontWeight: '600',
                          background: 'rgba(249, 115, 22, 0.2)',
                          color: '#f97316'
                        }}>
                          H:{formatNumber(gen.severityBreakdown.high)}
                        </span>
                      )}
                      {gen.severityBreakdown.medium > 0 && (
                        <span style={{
                          padding: '2px 8px',
                          borderRadius: '10px',
                          fontSize: '0.7rem',
                          fontWeight: '600',
                          background: 'rgba(251, 191, 36, 0.2)',
                          color: '#fbbf24'
                        }}>
                          M:{formatNumber(gen.severityBreakdown.medium)}
                        </span>
                      )}
                    </div>
                  </td>
                  <td style={{ padding: '12px' }}>
                    <span style={{
                      padding: '4px 12px',
                      borderRadius: '12px',
                      fontSize: '0.75rem',
                      fontWeight: '600',
                      background: `${getStatusColor(gen.status)}33`,
                      color: getStatusColor(gen.status)
                    }}>
                      {getStatusLabel(gen.status)}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="table-card" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 255, 255, 0.2)',
        borderRadius: '12px',
        padding: '20px'
      }}>
        <h3 style={{
          fontSize: '1.1rem',
          fontWeight: '600',
          marginBottom: '15px',
          color: '#e8edf4'
        }}>
          🔝 Top Event Types (24h)
        </h3>
        <div style={{ overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Event Type</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Count</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>% of Total</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Avg Severity</th>
              </tr>
            </thead>
            <tbody>
              {topEventTypes.map((type, idx) => (
                <tr key={idx} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                  <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{type.eventType}</td>
                  <td style={{ padding: '12px', color: '#00ffff', fontSize: '0.85rem', fontWeight: '600' }}>{formatNumber(type.count)}</td>
                  <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{type.percentage.toFixed(1)}%</td>
                  <td style={{ padding: '12px' }}>
                    <span style={{
                      padding: '4px 12px',
                      borderRadius: '12px',
                      fontSize: '0.75rem',
                      fontWeight: '600',
                      textTransform: 'capitalize',
                      background: `${getSeverityColor(type.avgSeverity)}33`,
                      color: getSeverityColor(type.avgSeverity)
                    }}>
                      {type.avgSeverity}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};

export default EventTables;
