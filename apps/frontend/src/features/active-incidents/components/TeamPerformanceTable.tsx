import React from 'react';
import { TeamMember } from '../active-incidents-types';

interface TeamPerformanceTableProps {
  team: TeamMember[];
}

export const TeamPerformanceTable: React.FC<TeamPerformanceTableProps> = ({ team }) => {
  if (!team || team.length === 0) {
    return (
      <div className="table-card">
        <h3>👥 Team Performance</h3>
        <p style={{ textAlign: 'center', padding: '20px', color: '#8891a3' }}>
          No team performance data available
        </p>
      </div>
    );
  }

  return (
    <div className="table-card">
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
          {team.map((member, index) => (
            <tr key={index}>
              <td><strong>{member.name}</strong></td>
              <td>{member.activeCases}</td>
              <td>{member.resolved24h}</td>
              <td>{member.avgResponseTime}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
