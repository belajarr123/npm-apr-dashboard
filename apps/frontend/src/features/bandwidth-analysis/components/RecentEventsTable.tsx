import React, { useState, useMemo } from 'react';
import type { SecurityEvent, SeverityLevel } from '../bandwidth-analysis-types';

interface RecentEventsTableProps {
  events: SecurityEvent[];
}

const RecentEventsTable: React.FC<RecentEventsTableProps> = ({ events }) => {
  const [filterSeverity, setFilterSeverity] = useState<SeverityLevel | 'all'>('all');
  const [searchTerm, setSearchTerm] = useState('');

  const filteredEvents = useMemo(() => {
    return events.filter(event => {
      const matchesSeverity = filterSeverity === 'all' || event.severity === filterSeverity;
      const matchesSearch = searchTerm === '' || 
        event.eventType.toLowerCase().includes(searchTerm.toLowerCase()) ||
        event.sourceIp.includes(searchTerm) ||
        event.destIp.includes(searchTerm);
      
      return matchesSeverity && matchesSearch;
    });
  }, [events, filterSeverity, searchTerm]);

  const getSeverityColor = (severity: SeverityLevel) => {
    switch (severity) {
      case 'critical': return '#ef4444';
      case 'high': return '#f97316';
      case 'medium': return '#fbbf24';
      case 'low': return '#22c55e';
      default: return '#64748b';
    }
  };

  const exportEvents = () => {
    const csv = [
      ['Timestamp', 'Source', 'Event Type', 'Severity', 'Source IP', 'Dest IP', 'Protocol'],
      ...filteredEvents.map(e => [
        e.timestamp,
        e.source,
        e.eventType,
        e.severity,
        e.sourceIp,
        e.destIp,
        e.protocol
      ])
    ].map(row => row.join(',')).join('\n');

    const blob = new Blob([csv], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `security-events-${new Date().toISOString()}.csv`;
    a.click();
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
        📋 Recent Security Events
      </h3>
      
      <div style={{ marginBottom: '15px', display: 'flex', gap: '10px', flexWrap: 'wrap', alignItems: 'center' }}>
        <button
          className={`filter-btn ${filterSeverity === 'all' ? 'active' : ''}`}
          onClick={() => setFilterSeverity('all')}
          style={{
            padding: '8px 16px',
            background: filterSeverity === 'all' ? 'rgba(0, 255, 255, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(0, 255, 255, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          All Events
        </button>
        <button
          className={`filter-btn ${filterSeverity === 'critical' ? 'active' : ''}`}
          onClick={() => setFilterSeverity('critical')}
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
          className={`filter-btn ${filterSeverity === 'high' ? 'active' : ''}`}
          onClick={() => setFilterSeverity('high')}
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
          className={`filter-btn ${filterSeverity === 'medium' ? 'active' : ''}`}
          onClick={() => setFilterSeverity('medium')}
          style={{
            padding: '8px 16px',
            background: filterSeverity === 'medium' ? 'rgba(251, 191, 36, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(251, 191, 36, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          Medium
        </button>
        <button
          className={`filter-btn ${filterSeverity === 'low' ? 'active' : ''}`}
          onClick={() => setFilterSeverity('low')}
          style={{
            padding: '8px 16px',
            background: filterSeverity === 'low' ? 'rgba(34, 197, 94, 0.2)' : 'rgba(20, 30, 60, 0.6)',
            border: '1px solid rgba(34, 197, 94, 0.3)',
            borderRadius: '6px',
            color: '#e8edf4',
            cursor: 'pointer',
            transition: 'all 0.2s'
          }}
        >
          Low
        </button>
        
        <div style={{ marginLeft: 'auto', display: 'flex', gap: '10px' }}>
          <input
            type="text"
            placeholder="Search events..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            style={{
              padding: '8px 12px',
              background: 'rgba(20, 30, 60, 0.6)',
              border: '1px solid rgba(0, 255, 255, 0.2)',
              borderRadius: '6px',
              color: '#e8edf4',
              outline: 'none'
            }}
          />
          <button
            onClick={exportEvents}
            style={{
              padding: '8px 16px',
              background: 'rgba(0, 255, 255, 0.1)',
              border: '1px solid rgba(0, 255, 255, 0.3)',
              borderRadius: '6px',
              color: '#e8edf4',
              cursor: 'pointer',
              transition: 'all 0.2s'
            }}
          >
            📥 Export
          </button>
        </div>
      </div>

      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.2)' }}>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Timestamp</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Source</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Event Type</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Severity</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Source IP</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Dest IP</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Protocol</th>
              <th style={{ padding: '12px', textAlign: 'left', color: '#8891a3', fontWeight: '600', fontSize: '0.85rem' }}>Action</th>
            </tr>
          </thead>
          <tbody>
            {filteredEvents.map((event, idx) => (
              <tr key={idx} style={{ borderBottom: '1px solid rgba(0, 255, 255, 0.1)' }}>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{event.timestamp}</td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{event.source}</td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{event.eventType}</td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '4px 12px',
                    borderRadius: '12px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    textTransform: 'capitalize',
                    background: `${getSeverityColor(event.severity)}33`,
                    color: getSeverityColor(event.severity)
                  }}>
                    {event.severity}
                  </span>
                </td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontFamily: "'JetBrains Mono', monospace" }}>{event.sourceIp}</td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem', fontFamily: "'JetBrains Mono', monospace" }}>{event.destIp}</td>
                <td style={{ padding: '12px', color: '#e8edf4', fontSize: '0.85rem' }}>{event.protocol}</td>
                <td style={{ padding: '12px' }}>
                  <button style={{
                    padding: '6px 12px',
                    background: 'rgba(0, 255, 255, 0.1)',
                    border: '1px solid rgba(0, 255, 255, 0.3)',
                    borderRadius: '6px',
                    color: '#00ffff',
                    cursor: 'pointer',
                    fontSize: '0.75rem'
                  }}>
                    Details
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {filteredEvents.length === 0 && (
        <div style={{ textAlign: 'center', padding: '40px', color: '#8891a3' }}>
          No events found matching your filters
        </div>
      )}
    </div>
  );
};

export default RecentEventsTable;
