import React from 'react';
import type { TopTalker } from '../bandwidth-analysis-types';

interface Props {
  topTalkers: TopTalker[];
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return `${(bytes / 1_073_741_824).toFixed(1)} GB`;
  if (bytes >= 1_048_576)     return `${(bytes / 1_048_576).toFixed(1)} MB`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

const RANK_STYLES: Record<number, React.CSSProperties> = {
  0: { background: 'linear-gradient(135deg, #FFD700, #FFA500)', color: '#000' },
  1: { background: 'linear-gradient(135deg, #C0C0C0, #A9A9A9)', color: '#000' },
  2: { background: 'linear-gradient(135deg, #CD7F32, #8B4513)', color: '#fff' },
};

const TopTalkersTable: React.FC<Props> = ({ topTalkers }) => {
  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(0, 255, 255, 0.2)',
    borderRadius: '12px',
    padding: '20px',
    marginBottom: '20px',
    overflowX: 'auto',
  };

  const thStyle: React.CSSProperties = {
    padding: '12px 16px',
    fontSize: '0.8rem',
    color: '#8891a3',
    background: 'rgba(0, 240, 255, 0.05)',
    fontWeight: 600,
    textAlign: 'left',
    borderBottom: '1px solid rgba(0, 255, 255, 0.15)',
    textTransform: 'uppercase',
    letterSpacing: '0.5px',
    whiteSpace: 'nowrap',
  };

  const tdStyle: React.CSSProperties = {
    padding: '14px 16px',
    fontSize: '0.9rem',
    color: '#e8edf4',
    borderBottom: '1px solid rgba(0, 255, 255, 0.07)',
    whiteSpace: 'nowrap',
  };

  return (
    <div style={cardStyle}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '18px', color: '#e8edf4' }}>
        👥 Top Bandwidth Consumers
      </h3>

      <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: '800px' }}>
        <thead>
          <tr>
            <th style={{ ...thStyle, textAlign: 'center', width: '60px' }}>Rank</th>
            <th style={thStyle}>IP Address</th>
            <th style={thStyle}>Hostname</th>
            <th style={thStyle}>Total Traffic</th>
            <th style={thStyle}>Upload</th>
            <th style={thStyle}>Download</th>
            <th style={thStyle}>Sessions</th>
            <th style={{ ...thStyle, textAlign: 'center' }}>Action</th>
          </tr>
        </thead>
        <tbody>
          {topTalkers.map((talker, idx) => {
            const rankStyle = RANK_STYLES[idx];
            return (
              <tr key={talker.ip}>
                {/* Rank badge */}
                <td style={{ ...tdStyle, textAlign: 'center' }}>
                  {rankStyle ? (
                    <span style={{
                      display: 'inline-flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      width: '30px',
                      height: '30px',
                      borderRadius: '50%',
                      fontWeight: 700,
                      fontFamily: "'JetBrains Mono', monospace",
                      fontSize: '0.85rem',
                      ...rankStyle,
                    }}>
                      {idx + 1}
                    </span>
                  ) : (
                    <span style={{ color: '#8891a3', fontFamily: "'JetBrains Mono', monospace" }}>{idx + 1}</span>
                  )}
                </td>

                {/* IP */}
                <td style={tdStyle}>
                  <code style={{
                    background: 'rgba(0, 255, 255, 0.08)',
                    padding: '3px 8px',
                    borderRadius: '4px',
                    fontFamily: "'JetBrains Mono', monospace",
                    fontSize: '0.82rem',
                    color: '#00ffff',
                  }}>
                    {talker.ip}
                  </code>
                </td>

                {/* Hostname */}
                <td style={{ ...tdStyle, color: '#e8edf4' }}>{talker.hostname}</td>

                {/* Total */}
                <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem', fontWeight: 600 }}>
                  {formatBytes(talker.totalBytes)}
                </td>

                {/* Upload */}
                <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem', color: '#ff6600' }}>
                  {formatBytes(talker.uploadBytes)}
                </td>

                {/* Download */}
                <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem', color: '#00ffff' }}>
                  {formatBytes(talker.downloadBytes)}
                </td>

                {/* Sessions */}
                <td style={{ ...tdStyle, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.85rem' }}>
                  {talker.sessions.toLocaleString()}
                </td>

                {/* Action */}
                <td style={{ ...tdStyle, textAlign: 'center' }}>
                  <button style={{
                    background: 'rgba(0, 255, 255, 0.1)',
                    border: '1px solid rgba(0, 255, 255, 0.3)',
                    color: '#00ffff',
                    padding: '6px 14px',
                    borderRadius: '6px',
                    cursor: 'pointer',
                    fontSize: '0.8rem',
                    fontWeight: 600,
                    transition: 'all 0.2s',
                  }}>
                    Details
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};

export default TopTalkersTable;
