import React from 'react';
import { TopTalker } from '../types';

interface TopTalkersTableProps {
  topTalkers: TopTalker[];
}

/**
 * Auto-format bandwidth: values >= 1000 Mbps shown as Gbps
 */
const formatBandwidth = (mbps: number): string => {
  if (mbps >= 1000) {
    return `${(mbps / 1000).toFixed(1)} Gbps`;
  }
  if (mbps >= 1) {
    return `${mbps.toFixed(0)} Mbps`;
  }
  // Sub-Mbps → show in Kbps
  return `${(mbps * 1000).toFixed(0)} Kbps`;
};

const getRankBadgeClass = (rank: number): string => {
  if (rank === 1) return 'rank-badge rank-1';
  if (rank === 2) return 'rank-badge rank-2';
  if (rank === 3) return 'rank-badge rank-3';
  return 'rank-badge';
};

export const TopTalkersTable: React.FC<TopTalkersTableProps> = ({ topTalkers }) => {
  return (
    <div className="table-card">
      <h3>🔥 Top Talkers (Bandwidth)</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>IP Address</th>
            <th>Hostname</th>
            <th>Bandwidth</th>
            <th>Connections</th>
            <th>Location</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {topTalkers.length === 0 ? (
            <tr>
              <td colSpan={7} style={{ textAlign: 'center', padding: '20px', color: '#8891a3' }}>
                No data available for the selected period
              </td>
            </tr>
          ) : (
            topTalkers.map((talker) => (
              <tr key={`${talker.rank}-${talker.ipAddress}`}>
                <td>
                  <span className={getRankBadgeClass(talker.rank)}>
                    {talker.rank}
                  </span>
                </td>
                <td>
                  <code>{talker.ipAddress}</code>
                </td>
                <td>
                  {/* Backend returns IP as hostname when no PTR record — show dash if same */}
                  {talker.hostname && talker.hostname !== talker.ipAddress
                    ? talker.hostname
                    : <span style={{ color: '#8891a3' }}>—</span>}
                </td>
                <td>{formatBandwidth(talker.bandwidth)}</td>
                <td>{talker.connections.toLocaleString()}</td>
                <td>{talker.location || '—'}</td>
                <td>
                  <button className="action-btn">Details</button>
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};
