import React, { useState } from 'react';
import { ActiveFlow, FlowFilter } from '../flow-types';

interface ActiveFlowsTableProps {
  flows: ActiveFlow[];
  currentFilter: FlowFilter;
  onFilterChange: (filter: FlowFilter) => void;
}

export const ActiveFlowsTable: React.FC<ActiveFlowsTableProps> = ({ 
  flows, 
  currentFilter,
  onFilterChange 
}) => {
  const [searchTerm, setSearchTerm] = useState('');

  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(1)} MB`;
    if (bytes >= 1000) return `${(bytes / 1000).toFixed(1)} KB`;
    return `${bytes} B`;
  };

  const filteredFlows = flows.filter(flow => {
    if (!searchTerm) return true;
    return flow.sourceIp.includes(searchTerm) || 
           flow.destIp.includes(searchTerm) ||
           flow.protocol.toLowerCase().includes(searchTerm.toLowerCase());
  });

  const filters: { value: FlowFilter; label: string }[] = [
    { value: 'all', label: 'All Flows' },
    { value: 'tcp', label: 'TCP' },
    { value: 'udp', label: 'UDP' },
    { value: 'high-volume', label: 'High Volume' },
    { value: 'long-duration', label: 'Long Duration' },
  ];

  return (
    <div className="table-card">
      <h3>🌊 Active Network Flows</h3>

      {/* Filter bar: buttons kiri, search kanan */}
      <div className="filter-bar">
        {filters.map(f => (
          <button
            key={f.value}
            className={`filter-btn ${currentFilter === f.value ? 'active' : ''}`}
            onClick={() => onFilterChange(f.value)}
          >
            {f.label}
          </button>
        ))}
        <div className="filter-bar-search">
          <input
            type="text"
            className="flow-search-input"
            placeholder="Search flows..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>
      </div>

      <table>
        <thead>
          <tr>
            <th>Source IP</th>
            <th>Dest IP</th>
            <th>Protocol</th>
            <th>Src Port</th>
            <th>Dst Port</th>
            <th>Bytes</th>
            <th>Packets</th>
            <th>Duration</th>
          </tr>
        </thead>
        <tbody>
          {filteredFlows.map((flow, idx) => (
            <tr key={idx}>
              <td><code>{flow.sourceIp}</code></td>
              <td><code>{flow.destIp}</code></td>
              <td>
                <span className={`protocol-badge ${flow.protocol.toLowerCase()}`}>
                  {flow.protocol}
                </span>
              </td>
              <td>{flow.sourcePort}</td>
              <td>{flow.destPort}</td>
              <td>{formatBytes(flow.bytes)}</td>
              <td>{flow.packets.toLocaleString()}</td>
              <td>{flow.duration}s</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
