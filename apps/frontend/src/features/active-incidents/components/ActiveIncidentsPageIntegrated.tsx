import React, { useState, useEffect } from 'react';
import { useActiveIncidents } from '../hooks/useActiveIncidents';
import { IncidentTimeline, ActiveIncident, IncidentCategory, TeamMember, SLACompliance } from '../active-incidents-types';
import './active-incidents.css';

export const ActiveIncidentsPage: React.FC = () => {
  const {
    stats,
    timeline,
    incidents,
    categories,
    team,
    slaCompliance,
    lastUpdate,
    loading,
    error,
    refresh,
    filterBySeverity,
    filterByStatus,
    searchIncidents
  } = useActiveIncidents();

  const [activeFilter, setActiveFilter] = useState<string>('all');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState<string>('');

  useEffect(() => {
    const delayDebounceFn = setTimeout(() => {
      if (activeFilter !== 'all') {
        filterBySeverity(activeFilter);
      }
      if (statusFilter !== 'all') {
        filterByStatus(statusFilter);
      }
      if (searchQuery) {
        searchIncidents(searchQuery);
      }
    }, 300);

    return () => clearTimeout(delayDebounceFn);
  }, [activeFilter, statusFilter, searchQuery, filterBySeverity, filterByStatus, searchIncidents]);

  const handleSeverityFilter = (filter: string) => {
    setActiveFilter(filter);
  };

  const handleStatusFilter = (filter: string) => {
    setStatusFilter(filter);
  };

  const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setSearchQuery(e.target.value);
  };

  const getSeverityClass = (severity: string): string => {
    return `severity-badge severity-${severity.toLowerCase()}`;
  };

  const getStatusClass = (status: string): string => {
    return `status-${status.toLowerCase().replace(' ', '-')}`;
  };

  if (error) {
    return (
      <div className="active-incidents-page">
        <div className="error-message">
          <h3>❌ Error Loading Data</h3>
          <p>{error}</p>
          <button onClick={refresh} className="action-btn">🔄 Retry</button>
        </div>
      </div>
    );
  }

  return (
    <div className="active-incidents-page">
      <div className="incidents-header">
        <div>
          <h2>Active Incidents Dashboard</h2>
          <p>Real-time monitoring and management of active security incidents</p>
        </div>
        <button onClick={refresh} className="refresh-btn" disabled={loading}>
          {loading ? '🔄 Refreshing...' : '🔄 Refresh'}
        </button>
      </div>

      {loading && !stats ? (
        <div className="loading-spinner">
          <div className="spinner"></div>
          <p>Loading incidents data...</p>
        </div>
      ) : (
        <>
          <div className="incidents-stats-grid">
            <div className="stat-card critical">
              <div className="stat-label">Critical Incidents</div>
              <div className="stat-value">{stats?.criticalIncidents || 0}</div>
              <div className="stat-change up">
                ↗️ +{stats?.criticalChange || 0} in last hour
              </div>
            </div>
            <div className="stat-card warning">
              <div className="stat-label">Under Investigation</div>
              <div className="stat-value">{stats?.underInvestigation || 0}</div>
              <div className="stat-change up">
                ↗️ +{stats?.investigationChange || 0} new cases
              </div>
            </div>
            <div className="stat-card info">
              <div className="stat-label">Avg Response Time</div>
              <div className="stat-value">{stats?.avgResponseTime || 0}m</div>
              <div className="stat-change down">
                ↘️ {Math.abs(stats?.responseTimeChange || 0)}m improvement
              </div>
            </div>
            <div className="stat-card success">
              <div className="stat-label">Resolved Today</div>
              <div className="stat-value">{stats?.resolvedToday || 0}</div>
              <div className="stat-change up">
                ↗️ {stats?.successRate || 0}% success rate
              </div>
            </div>
          </div>

          <div className="timeline-section">
            <h3>📊 Incident Timeline (Last 24 Hours)</h3>
            <div className="timeline-chart">
              {timeline && timeline.length > 0 ? (
                <div className="timeline-bars">
                  {timeline.slice(-12).map((point: IncidentTimeline, idx: number) => {
                    const total = point.criticalCount + point.highCount + point.mediumCount;
                    const maxHeight = 200;
                    const height = total > 0 ? Math.min((total / 20) * maxHeight, maxHeight) : 20;
                    
                    return (
                      <div key={idx} className="timeline-bar-group">
                        <div className="bar-stack" style={{ height: `${height}px` }}>
                          {point.criticalCount > 0 && (
                            <div 
                              className="bar-segment critical"
                              style={{ 
                                height: `${(point.criticalCount / total) * 100}%`,
                                flex: point.criticalCount
                              }}
                              title={`Critical: ${point.criticalCount}`}
                            />
                          )}
                          {point.highCount > 0 && (
                            <div 
                              className="bar-segment high"
                              style={{ 
                                height: `${(point.highCount / total) * 100}%`,
                                flex: point.highCount
                              }}
                              title={`High: ${point.highCount}`}
                            />
                          )}
                          {point.mediumCount > 0 && (
                            <div 
                              className="bar-segment medium"
                              style={{ 
                                height: `${(point.mediumCount / total) * 100}%`,
                                flex: point.mediumCount
                              }}
                              title={`Medium: ${point.mediumCount}`}
                            />
                          )}
                        </div>
                        <div className="bar-label">
                          {new Date(point.timestamp).toLocaleTimeString('en-US', { 
                            hour: '2-digit', 
                            minute: '2-digit' 
                          })}
                        </div>
                      </div>
                    );
                  })}
                </div>
              ) : (
                <div className="no-data">No timeline data available</div>
              )}
            </div>
          </div>

          <div className="incidents-table-section">
            <h3>🚨 Active Incidents</h3>
            <div className="table-controls">
              <div className="filter-buttons">
                <button
                  className={activeFilter === 'all' ? 'active' : ''}
                  onClick={() => handleSeverityFilter('all')}
                >
                  All ({incidents.length || 0})
                </button>
                <button
                  className={activeFilter === 'critical' ? 'active' : ''}
                  onClick={() => handleSeverityFilter('critical')}
                >
                  Critical
                </button>
                <button
                  className={activeFilter === 'high' ? 'active' : ''}
                  onClick={() => handleSeverityFilter('high')}
                >
                  High
                </button>
                <button
                  className={activeFilter === 'medium' ? 'active' : ''}
                  onClick={() => handleSeverityFilter('medium')}
                >
                  Medium
                </button>
                <button
                  className={statusFilter === 'investigating' ? 'active' : ''}
                  onClick={() => handleStatusFilter('investigating')}
                >
                  Investigating
                </button>
                <button
                  className={statusFilter === 'contained' ? 'active' : ''}
                  onClick={() => handleStatusFilter('contained')}
                >
                  Contained
                </button>
              </div>
              <div className="search-controls">
                <input
                  type="text"
                  placeholder="Search incidents..."
                  value={searchQuery}
                  onChange={handleSearchChange}
                />
                <button className="action-btn">➕ New Incident</button>
              </div>
            </div>

            <div className="table-wrapper">
              <table className="incidents-table">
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
                  {incidents && incidents.length > 0 ? (
                    incidents.map((incident: ActiveIncident) => (
                      <tr key={incident.incidentId}>
                        <td><code>{incident.incidentId}</code></td>
                        <td className="incident-title">{incident.title}</td>
                        <td>
                          <span className={getSeverityClass(incident.severity)}>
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
                          <button className="action-btn small">Manage</button>
                        </td>
                      </tr>
                    ))
                  ) : (
                    <tr>
                      <td colSpan={8} className="no-data">
                        No active incidents found
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>

          <div className="categories-team-grid">
            <div className="chart-card">
              <h3>📊 Incident Categories</h3>
              <div className="categories-list">
                {categories && categories.length > 0 ? (
                  categories.map((category: IncidentCategory, idx: number) => (
                    <div key={idx} className="category-item">
                      <div className="category-header">
                        <span className="category-name">{category.category}</span>
                        <span className="category-count">{category.count}</span>
                      </div>
                      <div className="category-bar">
                        <div 
                          className="category-fill" 
                          style={{ width: `${category.percentage}%` }}
                        />
                      </div>
                      <span className="category-percentage">
                        {category.percentage.toFixed(1)}%
                      </span>
                    </div>
                  ))
                ) : (
                  <div className="no-data">No category data available</div>
                )}
              </div>
            </div>

            <div className="team-section">
              <h3>👥 Team Performance</h3>
              <table>
                <thead>
                  <tr>
                    <th>Team Member</th>
                    <th>Active Cases</th>
                    <th>Resolved (24h)</th>
                    <th>Avg Time</th>
                  </tr>
                </thead>
                <tbody>
                  {team && team.length > 0 ? (
                    team.map((member: TeamMember, idx: number) => (
                      <tr key={idx}>
                        <td><strong>{member.name}</strong></td>
                        <td>{member.activeCases}</td>
                        <td>{member.resolved24h}</td>
                        <td>{member.avgResponseTime}m</td>
                      </tr>
                    ))
                  ) : (
                    <tr>
                      <td colSpan={4} className="no-data">No team data available</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>

          <div className="sla-section">
            <h3>⏱️ SLA Compliance Overview</h3>
            <div className="sla-grid">
              {slaCompliance && slaCompliance.length > 0 ? (
                slaCompliance.map((sla: SLACompliance, idx: number) => (
                  <div key={idx} className="sla-card">
                    <div className="sla-header">
                      <span className="sla-title">{sla.severityLevel}</span>
                      <span className="sla-target">Target: {sla.target}</span>
                    </div>
                    <div className="sla-progress">
                      <div className="sla-bar">
                        <div
                          className={`sla-fill ${sla.compliance >= 90 ? 'good' : sla.compliance >= 75 ? 'warning' : 'critical'}`}
                          style={{ width: `${sla.compliance}%` }}
                        />
                      </div>
                      <span className="sla-percentage">{sla.compliance}% Compliance</span>
                    </div>
                    <div className="sla-stats">
                      <span>Avg Response: {sla.avgResponse}</span>
                      <span>
                        {sla.withinSla} of {sla.totalIncidents} within SLA
                      </span>
                    </div>
                  </div>
                ))
              ) : (
                <div className="no-data">No SLA data available</div>
              )}
            </div>
          </div>

          {lastUpdate && (
            <div className="last-update">
              ⏱️ Last Update: {new Date(lastUpdate).toLocaleString()}
            </div>
          )}
        </>
      )}
    </div>
  );
};