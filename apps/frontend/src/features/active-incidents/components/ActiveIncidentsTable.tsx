import React, { useState, useMemo } from 'react';
import { ActiveIncident } from '../active-incidents-types';

interface ActiveIncidentsTableProps {
  incidents: ActiveIncident[];
  onFilterChange: (filter: string, value: string) => void;
  onSearch: (term: string) => void;
  currentFilter?: { severity?: string; status?: string; search?: string };
}

export const ActiveIncidentsTable: React.FC<ActiveIncidentsTableProps> = ({
  incidents,
  onFilterChange,
  onSearch,
}) => {
  const [activeFilterBtn, setActiveFilterBtn] = useState('all');
  const [searchTerm, setSearchTerm] = useState('');

  const handleFilterClick = (filter: string, value: string) => {
    setActiveFilterBtn(filter);
    onFilterChange(filter, value);
  };

  const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = e.target.value;
    setSearchTerm(value);
    onSearch(value);
  };

  const getSeverityClass = (severity: string) => {
    return `severity-${severity.toLowerCase()}`;
  };

  const getStatusClass = (status: string) => {
    return `status-${status.toLowerCase().replace(' ', '-')}`;
  };

  const handleManageIncident = (incidentId: string) => {
    alert(`Managing incident: ${incidentId}`);
  };

  const handleCreateIncident = () => {
    alert('Create new incident functionality');
  };

  // Count incidents by type
  const counts = useMemo(() => {
    const critical = incidents.filter(i => i.severity.toLowerCase() === 'critical').length;
    const high = incidents.filter(i => i.severity.toLowerCase() === 'high').length;
    const investigating = incidents.filter(i => i.status.toLowerCase() === 'investigating').length;
    const contained = incidents.filter(i => i.status.toLowerCase() === 'contained').length;
    
    return { critical, high, investigating, contained, all: incidents.length };
  }, [incidents]);

  return (
    <div className="table-card">
      <h3>🚨 Active Incidents</h3>
      
      <div className="filter-controls">
        <button
          className={`filter-btn ${activeFilterBtn === 'all' ? 'active' : ''}`}
          onClick={() => handleFilterClick('all', 'all')}
        >
          All ({counts.all})
        </button>
        <button
          className={`filter-btn ${activeFilterBtn === 'critical' ? 'active' : ''}`}
          onClick={() => handleFilterClick('severity', 'critical')}
        >
          Critical ({counts.critical})
        </button>
        <button
          className={`filter-btn ${activeFilterBtn === 'high' ? 'active' : ''}`}
          onClick={() => handleFilterClick('severity', 'high')}
        >
          High ({counts.high})
        </button>
        <button
          className={`filter-btn ${activeFilterBtn === 'investigating' ? 'active' : ''}`}
          onClick={() => handleFilterClick('status', 'investigating')}
        >
          Investigating ({counts.investigating})
        </button>
        <button
          className={`filter-btn ${activeFilterBtn === 'contained' ? 'active' : ''}`}
          onClick={() => handleFilterClick('status', 'contained')}
        >
          Contained ({counts.contained})
        </button>
        
        <div style={{ marginLeft: 'auto', display: 'flex', gap: '10px', flex: '1', justifyContent: 'flex-end' }}>
          <input
            type="text"
            className="search-input"
            placeholder="Search incidents..."
            value={searchTerm}
            onChange={handleSearchChange}
          />
          <button className="filter-btn" onClick={handleCreateIncident}>
            ➕ New Incident
          </button>
        </div>
      </div>

      {incidents.length === 0 ? (
        <p style={{ textAlign: 'center', padding: '20px', color: '#8891a3' }}>
          No incidents found
        </p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Title</th>
              <th>Severity</th>
              <th>Category</th>
              <th>Assigned To</th>
              <th>Status</th>
              <th>Time Open</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {incidents.map((incident) => (
              <tr
                key={incident.incidentId}
                data-severity={incident.severity.toLowerCase()}
                data-status={incident.status.toLowerCase()}
              >
                <td>
                  <code>{incident.incidentId}</code>
                </td>
                <td>{incident.title}</td>
                <td>
                  <span className={`severity-badge ${getSeverityClass(incident.severity)}`}>
                    {incident.severity}
                  </span>
                </td>
                <td>{incident.category}</td>
                <td>{incident.assignedTo}</td>
                <td>
                  <span className={getStatusClass(incident.status)}>
                    {incident.status}
                  </span>
                </td>
                <td>{incident.timeOpen}</td>
                <td>
                  <button
                    className="action-btn"
                    onClick={() => handleManageIncident(incident.incidentId)}
                  >
                    Manage
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
};
