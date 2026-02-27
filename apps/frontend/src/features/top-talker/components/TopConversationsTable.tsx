import React from 'react';
import { Conversation } from '../top-talker-types';

interface TopConversationsTableProps {
  conversations: Conversation[];
}

export const TopConversationsTable: React.FC<TopConversationsTableProps> = ({ conversations }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(2)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(2)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>💬 Top Conversations</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>Source</th>
            <th>Destination</th>
            <th>Total Traffic</th>
            <th>Packets</th>
            <th>Duration</th>
            <th>Protocol</th>
            <th>% of Total</th>
          </tr>
        </thead>
        <tbody>
          {conversations.map((conv) => (
            <tr key={conv.rank}>
              <td>{conv.rank}</td>
              <td>
                <div><code>{conv.sourceIp}</code></div>
                <div style={{ fontSize: '0.85rem', color: '#8891a3' }}>{conv.sourceHostname}</div>
              </td>
              <td>
                <div><code>{conv.destIp}</code></div>
                <div style={{ fontSize: '0.85rem', color: '#8891a3' }}>{conv.destHostname}</div>
              </td>
              <td><strong>{formatBytes(conv.totalBytes)}</strong></td>
              <td>{conv.packets.toLocaleString()}</td>
              <td>{conv.duration}s</td>
              <td>
                <span className={`protocol-badge ${conv.protocol.toLowerCase()}`}>
                  {conv.protocol}
                </span>
              </td>
              <td>{conv.trafficPercent}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
