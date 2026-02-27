import React, { useState } from 'react';
import type { TopASN } from '../types';

interface TopASNsTableProps {
  topASNs: TopASN[];
}

export const TopASNsTable: React.FC<TopASNsTableProps> = ({ topASNs }) => {
  const [searchTerm, setSearchTerm] = useState('');

  const formatBytes = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const getReputationStyle = (reputation: string): string => {
    const styles: { [key: string]: string } = {
      good: 'rep-good',
      neutral: 'rep-neutral',
      bad: 'rep-bad',
      unknown: 'rep-unknown',
    };
    return styles[reputation] || 'rep-unknown';
  };

  const getRankBadgeClass = (rank: number): string => {
    if (rank === 1) return 'rank-badge rank-1';
    if (rank === 2) return 'rank-badge rank-2';
    if (rank === 3) return 'rank-badge rank-3';
    return '';
  };

  const filteredASNs = topASNs.filter((asn) => {
    if (!searchTerm) return true;
    const search = searchTerm.toLowerCase();
    return (
      asn.asn.toLowerCase().includes(search) ||
      asn.organization.toLowerCase().includes(search) ||
      asn.country.toLowerCase().includes(search)
    );
  });

  return (
    <div className="table-card">
      <h3>🏢 Top ASNs by Traffic</h3>
      <div style={{ marginBottom: '15px' }}>
        <input
          type="text"
          placeholder="Search ASN, organization, or country..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          style={{
            width: '100%',
            padding: '8px 12px',
            background: 'var(--bg-tertiary)',
            border: '1px solid var(--border-color)',
            borderRadius: '6px',
            color: 'var(--text-primary)',
          }}
        />
      </div>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>Rank</th>
              <th>ASN</th>
              <th>Organization</th>
              <th>Country</th>
              <th>Prefixes</th>
              <th>Traffic</th>
              <th>Connections</th>
              <th>Reputation</th>
            </tr>
          </thead>
          <tbody>
            {filteredASNs.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '20px' }}>
                  No ASNs found
                </td>
              </tr>
            ) : (
              filteredASNs.map((asn) => (
                <tr key={asn.asn}>
                  <td>
                    {asn.rank <= 3 ? (
                      <span className={getRankBadgeClass(asn.rank)}>{asn.rank}</span>
                    ) : (
                      asn.rank
                    )}
                  </td>
                  <td>
                    <code>{asn.asn}</code>
                  </td>
                  <td>
                    <strong>{asn.organization}</strong>
                  </td>
                  <td>{asn.countryCode ? `${asn.country} (${asn.countryCode})` : asn.country || 'Unknown'}</td>
                  <td>{asn.prefixes.toLocaleString()}</td>
                  <td>
                    <strong>{formatBytes(asn.totalTraffic)}</strong>
                  </td>
                  <td>{asn.connections.toLocaleString()}</td>
                  <td>
                    <span className={getReputationStyle(asn.reputation)}>
                      {asn.reputation}
                    </span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
