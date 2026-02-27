import React, { useState } from 'react';
import { TraceSearchRequest, TimeRange, TraceStatus } from '../transaction-tracing-types';

interface TraceSearchFormProps {
  onSearch: (request: TraceSearchRequest) => void;
  timeRange: TimeRange;
}

export const TraceSearchForm: React.FC<TraceSearchFormProps> = ({ onSearch, timeRange }) => {
  const [service, setService] = useState('');
  const [operation, setOperation] = useState('');
  const [minDuration, setMinDuration] = useState('');
  const [maxDuration, setMaxDuration] = useState('');
  const [status, setStatus] = useState<TraceStatus>('all');
  const [traceId, setTraceId] = useState('');

  const handleSearch = () => {
    // Membangun request sesuai interface TraceSearchRequest (snake_case)
    const request: TraceSearchRequest = {
      time_range: timeRange,
      status: status,
    };

    if (service && service.trim() !== '') {
      request.service = service;
    }
    if (operation && operation.trim() !== '') {
      request.operation = operation;
    }
    if (minDuration) {
      request.min_duration = parseInt(minDuration, 10);
    }
    if (maxDuration) {
      request.max_duration = parseInt(maxDuration, 10);
    }
    if (traceId && traceId.trim() !== '') {
      request.trace_id = traceId;
    }

    onSearch(request);
  };

  const handleReset = () => {
    setService('');
    setOperation('');
    setMinDuration('');
    setMaxDuration('');
    setStatus('all');
    setTraceId('');
  };

  return (
    <div className="table-card" style={{ marginBottom: '20px' }}>
      <div className="table-header" style={{ marginBottom: '15px' }}>
        <h3>🔍 Trace Search & Filter</h3>
      </div>
      
      <div className="search-container" style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
        {/* Baris Pertama: Service & Operation */}
        <div className="search-row" style={{ display: 'flex', gap: '15px' }}>
          <div className="search-field" style={{ flex: 1 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Service</label>
            <input
              type="text"
              className="search-input"
              placeholder="e.g. api-gateway"
              value={service}
              onChange={(e) => setService(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>
          <div className="search-field" style={{ flex: 1 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Operation</label>
            <input
              type="text"
              className="search-input"
              placeholder="e.g. GET /api/v1/orders"
              value={operation}
              onChange={(e) => setOperation(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>
        </div>

        {/* Baris Kedua: Duration & Status */}
        <div className="search-row" style={{ display: 'flex', gap: '15px' }}>
          <div className="search-field" style={{ flex: 0.5 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Min Dur (ms)</label>
            <input
              type="number"
              className="search-input"
              placeholder="0"
              value={minDuration}
              onChange={(e) => setMinDuration(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>
          <div className="search-field" style={{ flex: 0.5 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Max Dur (ms)</label>
            <input
              type="number"
              className="search-input"
              placeholder="5000"
              value={maxDuration}
              onChange={(e) => setMaxDuration(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>
          <div className="search-field" style={{ flex: 1 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Status</label>
            <select 
              className="search-input" 
              value={status} 
              onChange={(e) => setStatus(e.target.value as TraceStatus)}
              style={{ width: '100%', cursor: 'pointer' }}
            >
              <option value="all">All Statuses</option>
              <option value="success">Success Only</option>
              <option value="error">Errors Only</option>
            </select>
          </div>
        </div>

        {/* Baris Ketiga: Trace ID & Buttons */}
        <div className="search-row" style={{ display: 'flex', gap: '15px', alignItems: 'flex-end' }}>
          <div className="search-field" style={{ flex: 1 }}>
            <label style={{ display: 'block', marginBottom: '5px', color: '#8891a3', fontSize: '0.85rem' }}>Specific Trace ID</label>
            <input
              type="text"
              className="search-input"
              placeholder="Enter full trace ID..."
              value={traceId}
              onChange={(e) => setTraceId(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>
          <div className="search-actions" style={{ display: 'flex', gap: '10px' }}>
            <button 
              className="action-btn" 
              onClick={handleReset}
              style={{ background: 'rgba(136, 145, 163, 0.1)', color: '#8891a3', border: '1px solid rgba(136, 145, 163, 0.2)' }}
            >
              Reset
            </button>
            <button 
              className="action-btn primary" 
              onClick={handleSearch}
              style={{ paddingLeft: '30px', paddingRight: '30px' }}
            >
              Search Traces
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};