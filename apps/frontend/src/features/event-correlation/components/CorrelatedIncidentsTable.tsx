import React, { useState, useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import type { CorrelatedIncident, CorrelationSeverity, CorrelationStatus } from '../types';

interface CorrelatedIncidentsTableProps {
  incidents: CorrelatedIncident[];
}

const CorrelatedIncidentsTable: React.FC<CorrelatedIncidentsTableProps> = ({ incidents }) => {
  const navigate = useNavigate();
  const [filterSeverity, setFilterSeverity] = useState<CorrelationSeverity | 'all'>('all');
  const [filterStatus, setFilterStatus] = useState<CorrelationStatus | 'all'>('all');

  const filteredIncidents = useMemo(() => {
    return incidents.filter(incident => {
      const matchesSeverity = filterSeverity === 'all' || incident.severity === filterSeverity;
      const matchesStatus = filterStatus === 'all' || incident.status === filterStatus;
      return matchesSeverity && matchesStatus;
    });
  }, [incidents, filterSeverity, filterStatus]);

  const getSeverityColor = (severity: CorrelationSeverity) => {
    switch (severity) {
      case 'critical': return '#ef4444';
      case 'high': return '#f97316';
      case 'medium': return '#fbbf24';
      case 'low': return '#22c55e';
      default: return '#64748b';
    }
  };

  const getStatusColor = (status: CorrelationStatus) => {
    switch (status) {
      case 'active': return '#00ffff';
      case 'investigating': return '#fbbf24';
      case 'resolved': return '#22c55e';
      case 'false_positive': return '#64748b';
      default: return '#64748b';
    }
  };

  const getStatusLabel = (status: CorrelationStatus) => {
    switch (status) {
      case 'active': return 'Active';
      case 'investigating': return 'Investigating';
      case 'resolved': return 'Resolved';
      case 'false_positive': return 'False Positive';
      default: return status;
    }
  };

  const getConfidenceColor = (confidence: number) => {
    if (confidence >= 90) return '#00ff88';
    if (confidence >= 80) return '#ffaa00';
    return '#ff6600';
  };

  return (
    <div className="table-card" style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '30px'
    }}>
      <h3 style={{
        fontSize: '1.25rem',
        fontWeight: '600',
        marginBottom: '20px',
        color: '#e8edf4'
      }}>
        🔗 Active Correlated Incidents
      </h3>
      
      <div style={{ marginBottom: '15px', display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
        <button
          className={`filter-btn ${filterSeverity === 'all' && filterStatus === 'all' ? 'active' : ''}`}
          onClick={() => { setFilterSeverity('all'); setFilterStatus('all'); }}
          style={{
            padding: '8px 16px',
            background: (filterSeverity === 'all' && filterStatus === 'all') ? 'rgba(0, 255, 255, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(0, 255, 255, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          All
        </button>
        <button
          onClick={() => { setFilterSeverity('critical'); setFilterStatus('all'); }}
          style={{
            padding: '8px 16px',
            background: filterSeverity === 'critical' ? 'rgba(239, 68, 68, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(239, 68, 68, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          Critical
        </button>
        <button
          onClick={() => { setFilterSeverity('high'); setFilterStatus('all'); }}
          style={{
            padding: '8px 16px',
            background: filterSeverity === 'high' ? 'rgba(249, 115, 22, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(249, 115, 22, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          High
        </button>
        <button
          onClick={() => { setFilterSeverity('all'); setFilterStatus('active'); }}
          style={{
            padding: '8px 16px',
            background: filterStatus === 'active' ? 'rgba(0, 255, 255, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(0, 255, 255, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          Active
        </button>
        <button
          onClick={() => { setFilterSeverity('all'); setFilterStatus('investigating'); }}
          style={{
            padding: '8px 16px',
            background: filterStatus === 'investigating' ? 'rgba(251, 191, 36, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(251, 191, 36, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          Under Investigation
        </button>
      </div>

      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', tableLayout: 'fixed' }}>
          <colgroup>
            <col style={{ width: '18%' }} />
            <col style={{ width: '30%' }} />
            <col style={{ width: '8%' }} />
            <col style={{ width: '9%' }} />
            <col style={{ width: '9%' }} />
            <col style={{ width: '8%' }} />
            <col style={{ width: '10%' }} />
            <col style={{ width: '8%' }} />
          </colgroup>
          <thead>
            <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Correlation ID</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Pattern</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Severity</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Events Count</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Time Span</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Confidence</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Status</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Action</th>
            </tr>
          </thead>
          <tbody>
            {filteredIncidents.map((incident) => (
              <tr key={incident.correlationId} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                <td style={{ padding: '12px', overflow: 'hidden' }}>
                  <code
                    title={incident.correlationId}
                    style={{
                      display: 'block',
                      background: 'rgba(0, 255, 255, 0.1)',
                      padding: '4px 8px',
                      borderRadius: '4px',
                      fontSize: '0.85rem',
                      color: '#00ffff',
                      fontFamily: "'JetBrains Mono', monospace",
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap'
                    }}
                  >
                    {incident.correlationId}
                  </code>
                </td>
                <td
                  title={incident.pattern}
                  style={{
                    padding: '12px',
                    color: '#e8edf4',
                    fontSize: '0.85rem',
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                    maxWidth: 0
                  }}
                >
                  {incident.pattern}
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '4px 12px',
                    borderRadius: '12px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    textTransform: 'capitalize',
                    background: `${getSeverityColor(incident.severity)}33`,
                    color: getSeverityColor(incident.severity)
                  }}>
                    {incident.severity}
                  </span>
                </td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontFamily: "'JetBrains Mono', monospace" }}>
                  {incident.eventsCount.toLocaleString()}
                </td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontFamily: "'JetBrains Mono', monospace" }}>
                  {incident.timeSpan}
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    color: getConfidenceColor(incident.confidence),
                    fontWeight: '600',
                    fontFamily: "'JetBrains Mono', monospace",
                    fontSize: '0.85rem'
                  }}>
                    {incident.confidence.toFixed(1)}%
                  </span>
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '4px 12px',
                    borderRadius: '12px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    background: `${getStatusColor(incident.status)}33`,
                    color: getStatusColor(incident.status)
                  }}>
                    {getStatusLabel(incident.status)}
                  </span>
                </td>
                <td style={{ padding: '12px' }}>
                  <button
                    onClick={() => navigate(`/security/event-correlation/${encodeURIComponent(incident.correlationId)}`, { state: { incident } })}
                    style={{
                      padding: '6px 12px',
                      background: 'rgba(0, 255, 255, 0.1)',
                      border: '1px solid rgba(0, 255, 255, 0.3)',
                      borderRadius: '6px',
                      color: '#00ffff',
                      cursor: 'pointer',
                      fontSize: '0.75rem'
                    }}
                  >
                    {incident.status === 'active' ? 'Investigate' : 'Details'}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {filteredIncidents.length === 0 && (
        <div style={{ textAlign: 'center', padding: '40px', color: '#8891a3' }}>
          No correlated incidents found matching your filters
        </div>
      )}
    </div>
  );
};

export default CorrelatedIncidentsTable;