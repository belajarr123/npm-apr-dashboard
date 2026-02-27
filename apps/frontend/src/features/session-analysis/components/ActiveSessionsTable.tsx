import React, { useState } from 'react';
import type { NetworkSession } from '../types';

interface ActiveSessionsTableProps {
  sessions: NetworkSession[];
}

export const ActiveSessionsTable: React.FC<ActiveSessionsTableProps> = ({ sessions }) => {
  const [searchTerm, setSearchTerm] = useState('');

  const formatDuration = (seconds: number): string => {
    const m = Math.floor(seconds / 60);
    const s = Math.floor(seconds % 60);
    return `${m}m ${s}s`;
  };

  const formatBytes = (bytes: number): string => {
    const k = 1024;
    if (bytes < k) return bytes + ' B';
    if (bytes < k * k) return (bytes / k).toFixed(1) + ' KB';
    if (bytes < k * k * k) return (bytes / k / k).toFixed(1) + ' MB';
    return (bytes / k / k / k).toFixed(1) + ' GB';
  };

  const getStateStyle = (state: string): string => {
    const styles: { [key: string]: string } = {
      established: 'session-established',
      suspicious: 'session-suspicious',
      closed: 'session-closed',
      failed: 'session-failed',
    };
    return styles[state] || 'session-closed';
  };

  const filteredSessions = sessions.filter((session) => {
    if (!searchTerm) return true;
    const search = searchTerm.toLowerCase();
    return (
      session.sessionId.toLowerCase().includes(search) ||
      session.sourceIp.toLowerCase().includes(search) ||
      session.destIp.toLowerCase().includes(search)
    );
  });

  return (
    <div className="table-card">
      <h3>🔗 Active Network Sessions</h3>
      <div style={{ marginBottom: '15px' }}>
        <input
          type="text"
          placeholder="Search by session ID or IP address..."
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
              <th>Session ID</th>
              <th>Source</th>
              <th>Destination</th>
              <th>Protocol</th>
              <th>Duration</th>
              <th>Bytes TX/RX</th>
              <th>State</th>
            </tr>
          </thead>
          <tbody>
            {filteredSessions.length === 0 ? (
              <tr>
                <td colSpan={7} style={{ textAlign: 'center', padding: '20px' }}>
                  No sessions found
                </td>
              </tr>
            ) : (
              filteredSessions.map((session) => (
                <tr key={session.sessionId}>
                  <td><code>{session.sessionId}</code></td>
                  <td><code>{session.sourceIp}:{session.sourcePort}</code></td>
                  <td><code>{session.destIp}:{session.destPort}</code></td>
                  <td><strong>{session.protocol.toUpperCase()}</strong></td>
                  <td>{formatDuration(session.duration)}</td>
                  <td>
                    <div style={{ fontSize: '0.85rem' }}>
                      <div>↑ {formatBytes(session.bytesSent)}</div>
                      <div>↓ {formatBytes(session.bytesReceived)}</div>
                    </div>
                  </td>
                  <td>
                    <span className={getStateStyle(session.state)}>
                      {session.state}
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
