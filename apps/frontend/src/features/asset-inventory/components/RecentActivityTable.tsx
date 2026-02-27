import React from 'react';
import type { RecentActivity } from '../types';

interface RecentActivityTableProps {
  recentActivity: RecentActivity[];
}

export const RecentActivityTable: React.FC<RecentActivityTableProps> = ({
  recentActivity,
}) => {
  const formatTime = (dateString: string): string => {
    const date = new Date(dateString);
    const now = new Date();
    const diff = Math.floor((now.getTime() - date.getTime()) / 1000); // seconds

    if (diff < 60) return `${diff}s ago`;
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
    return date.toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getActivityIcon = (activityType: string): string => {
    const icons: { [key: string]: string } = {
      http: '🌐',
      https: '🔒',
      dns: '🔍',
      ssh: '🔑',
      ftp: '📁',
      smtp: '📧',
      tcp: '🔗',
      udp: '📡',
    };
    return icons[activityType.toLowerCase()] || '📊';
  };

  return (
    <div className="table-card">
      <h3>🕐 Recent Activity</h3>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>Time</th>
              <th>IP Address</th>
              <th>Hostname</th>
              <th>Activity Type</th>
              <th>Description</th>
            </tr>
          </thead>
          <tbody>
            {recentActivity.length === 0 ? (
              <tr>
                <td colSpan={5} style={{ textAlign: 'center', padding: '20px' }}>
                  No recent activity
                </td>
              </tr>
            ) : (
              recentActivity.map((activity, index) => (
                <tr key={`${activity.ipAddress}-${activity.timestamp}-${index}`}>
                  <td style={{ fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                    {formatTime(activity.timestamp)}
                  </td>
                  <td>
                    <code>{activity.ipAddress}</code>
                  </td>
                  <td>{activity.hostname}</td>
                  <td>
                    <span
                      style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: '6px',
                      }}
                    >
                      <span>{getActivityIcon(activity.activityType)}</span>
                      <span>{activity.activityType.toUpperCase()}</span>
                    </span>
                  </td>
                  <td style={{ fontSize: '0.9rem' }}>{activity.description}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
