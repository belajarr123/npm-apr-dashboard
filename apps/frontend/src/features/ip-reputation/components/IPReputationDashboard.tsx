import React, { useRef, useEffect } from 'react';
import Chart from 'chart.js/auto';
import {
  IPReputationData,
  ReputationStats,
  IPReputation,
  ActivityEntry,
  ThreatDistribution,
  TrendPoint,
  GeoLocation,
  BlocklistEntry,
} from '../types';

// ─── Stats Grid ───────────────────────────────────────────────────────────────

const ReputationStatsGrid: React.FC<{ stats: ReputationStats }> = ({ stats }) => (
  <div className="stats-grid">
    <div className="stat-card info">
      <div className="stat-header">
        <span className="stat-title">Total Scanned IPs</span>
        <span className="stat-icon">🔍</span>
      </div>
      <div className="stat-value">{stats.totalScannedIPs.toLocaleString()}</div>
      <div className="stat-change"><span>Last 24h</span></div>
    </div>

    <div className="stat-card critical">
      <div className="stat-header">
        <span className="stat-title">Malicious IPs</span>
        <span className="stat-icon">⚠️</span>
      </div>
      <div className="stat-value">{stats.maliciousIPs.toLocaleString()}</div>
      <div className="stat-change up">
        <span>↗️</span>
        <span>{stats.threatIncrease > 0 ? `+${stats.threatIncrease}%` : `${stats.threatIncrease}%`} vs prev 24h</span>
      </div>
    </div>

    <div className="stat-card warning">
      <div className="stat-header">
        <span className="stat-title">Suspicious IPs</span>
        <span className="stat-icon">⚡</span>
      </div>
      <div className="stat-value">{stats.suspiciousIPs.toLocaleString()}</div>
      <div className="stat-change"><span>Monitoring</span></div>
    </div>

    <div className="stat-card success">
      <div className="stat-header">
        <span className="stat-title">Blocked IPs</span>
        <span className="stat-icon">🛡️</span>
      </div>
      <div className="stat-value">{stats.blockedIPs.toLocaleString()}</div>
      <div className="stat-change up">
        <span>↗️</span><span>{stats.blocklistHits} hits</span>
      </div>
    </div>
  </div>
);

// ─── Risk Score Card ──────────────────────────────────────────────────────────

const RiskScoreCard: React.FC<{ riskScore: number }> = ({ riskScore }) => {
  const color = riskScore >= 70 ? '#ff0066' : riskScore >= 40 ? '#ffaa00' : '#00ff88';
  return (
    <div className="table-card">
      <h3>📊 Overall Network Risk Score</h3>
      <div style={{ padding: '20px 30px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '20px', marginBottom: '16px' }}>
          <div style={{
            fontSize: '3.5rem', fontWeight: 'bold',
            background: 'linear-gradient(135deg, #ff0066, #ffaa00)',
            WebkitBackgroundClip: 'text', WebkitTextFillColor: 'transparent',
          }}>
            {riskScore.toFixed(1)}
          </div>
          <div>
            <div style={{ color, fontWeight: 600, fontSize: '1.1rem' }}>
              {riskScore >= 70 ? '🔴 HIGH RISK' : riskScore >= 40 ? '🟡 MEDIUM RISK' : '🟢 LOW RISK'}
            </div>
            <div style={{ color: 'var(--text-secondary)', fontSize: '0.9rem' }}>Network Risk Level (0–100)</div>
          </div>
        </div>
        <div style={{ width: '100%', height: '14px', background: 'rgba(255,255,255,0.1)', borderRadius: '7px', overflow: 'hidden' }}>
          <div style={{
            width: `${riskScore}%`, height: '100%',
            background: 'linear-gradient(90deg, #00ff88, #ffaa00, #ff0066)',
            transition: 'width 0.5s', borderRadius: '7px',
          }} />
        </div>
      </div>
    </div>
  );
};

// ─── Malicious IPs Table ──────────────────────────────────────────────────────

const MaliciousIPsTable: React.FC<{ ips: IPReputation[] }> = ({ ips }) => {
  const repColor: Record<string, string> = {
    clean: '#00ff88', suspicious: '#ffaa00', malicious: '#ff6600', critical: '#ff0066',
  };
  const getRiskColor = (level: number) =>
    level >= 80 ? '#ff0066' : level >= 50 ? '#ff6600' : level >= 20 ? '#ffaa00' : '#00ff88';

  if (!ips.length) return (
    <div className="table-card">
      <h3>🎯 Top Malicious IPs</h3>
      <p style={{ color: 'var(--text-secondary)', padding: '20px' }}>No malicious IPs detected in last 24h</p>
    </div>
  );

  return (
    <div className="table-card">
      <h3>🎯 Top Malicious IPs</h3>
      <table>
        <thead>
          <tr>
            <th>IP Address</th><th>Reputation</th><th>Risk Level</th>
            <th>Category</th><th>Country</th><th>Connections</th>
            <th>First Seen</th><th>Last Seen</th><th>Status</th>
          </tr>
        </thead>
        <tbody>
          {ips.map((ip) => (
            <tr key={ip.ipAddress}>
              <td><code style={{ color: '#00ffff' }}>{ip.ipAddress}</code></td>
              <td>
                <span style={{ color: repColor[ip.reputationScore] || '#888', fontWeight: 600 }}>
                  {ip.reputationScore.toUpperCase()}
                </span>
              </td>
              <td>
                <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                  <div style={{ width: '80px', height: '6px', background: 'rgba(255,255,255,0.1)', borderRadius: '3px', overflow: 'hidden' }}>
                    <div style={{ width: `${ip.riskLevel}%`, height: '100%', background: getRiskColor(ip.riskLevel) }} />
                  </div>
                  <span style={{ color: getRiskColor(ip.riskLevel), fontWeight: 'bold', fontSize: '0.85rem' }}>
                    {ip.riskLevel}
                  </span>
                </div>
              </td>
              <td style={{ textTransform: 'capitalize' }}>{ip.threatCategory.replace(/_/g, ' ')}</td>
              <td title={ip.country}>{ip.countryCode}</td>
              <td>{ip.totalConnections.toLocaleString()}</td>
              <td style={{ fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
                {new Date(ip.firstSeen).toLocaleString('en-GB', { dateStyle: 'short', timeStyle: 'short' })}
              </td>
              <td style={{ fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
                {new Date(ip.lastSeen).toLocaleString('en-GB', { dateStyle: 'short', timeStyle: 'short' })}
              </td>
              <td>
                <span className={ip.isBlocked ? 'status-offline' : 'status-investigating'}>
                  {ip.isBlocked ? 'BLOCKED' : 'ACTIVE'}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// ─── Activity Feed ────────────────────────────────────────────────────────────

const ActivityFeed: React.FC<{ activities: ActivityEntry[] }> = ({ activities }) => {
  const sevClass: Record<string, string> = {
    critical: 'status-offline', high: 'status-critical',
    medium: 'status-warning', low: 'status-online',
  };

  if (!activities.length) return (
    <div className="table-card">
      <h3>📡 Recent Threat Activity</h3>
      <p style={{ color: 'var(--text-secondary)', padding: '20px' }}>No recent threat activity in last 1h</p>
    </div>
  );

  return (
    <div className="table-card">
      <h3>📡 Recent Threat Activity</h3>
      <table>
        <thead>
          <tr>
            <th>Time</th><th>Source IP</th><th>Activity</th>
            <th>Target</th><th>Protocol</th><th>Severity</th><th>Details</th>
          </tr>
        </thead>
        <tbody>
          {activities.map((a) => (
            <tr key={a.id}>
              <td style={{ fontSize: '0.8rem', whiteSpace: 'nowrap' }}>
                {new Date(a.timestamp).toLocaleTimeString('en-GB', { hour12: false })}
              </td>
              <td><code style={{ color: '#00ffff' }}>{a.ipAddress}</code></td>
              <td style={{ textTransform: 'capitalize' }}>{a.activity || '—'}</td>
              <td><code style={{ color: '#ff6666', fontSize: '0.85rem' }}>{a.targetIp || '—'}</code></td>
              <td style={{ textTransform: 'uppercase', fontSize: '0.8rem' }}>{a.protocol || '—'}</td>
              <td>
                <span className={sevClass[a.severity?.toLowerCase()] || 'status-warning'}>
                  {a.severity?.toUpperCase() || 'UNKNOWN'}
                </span>
              </td>
              <td style={{ maxWidth: '180px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                {a.details || '—'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// ─── Threat Charts ────────────────────────────────────────────────────────────

const ThreatCharts: React.FC<{
  trend: TrendPoint[];
  categories: ThreatDistribution[];
}> = ({ trend, categories }) => {
  const trendRef = useRef<HTMLCanvasElement>(null);
  const categoryRef = useRef<HTMLCanvasElement>(null);
  const trendChart = useRef<Chart | null>(null);
  const categoryChart = useRef<Chart | null>(null);

  useEffect(() => {
    if (trendRef.current && trend.length > 0) {
      if (trendChart.current) trendChart.current.destroy();
      const ctx = trendRef.current.getContext('2d')!;
      trendChart.current = new Chart(ctx, {
        type: 'line',
        data: {
          labels: trend.map(t => {
            const d = new Date(t.timestamp);
            return d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', hour12: false });
          }),
          datasets: [
            {
              label: 'Malicious',
              data: trend.map(t => t.malicious),
              borderColor: '#ff0066', backgroundColor: 'rgba(255,0,102,0.1)',
              borderWidth: 2, fill: true, tension: 0.4, pointRadius: 3,
            },
            {
              label: 'Suspicious',
              data: trend.map(t => t.suspicious),
              borderColor: '#ffaa00', backgroundColor: 'rgba(255,170,0,0.1)',
              borderWidth: 2, fill: true, tension: 0.4, pointRadius: 3,
            },
            {
              label: 'Clean',
              data: trend.map(t => t.clean),
              borderColor: '#00ff88', backgroundColor: 'rgba(0,255,136,0.05)',
              borderWidth: 1, fill: true, tension: 0.4, pointRadius: 2,
            },
          ],
        },
        options: {
          responsive: true, maintainAspectRatio: false,
          interaction: { mode: 'index', intersect: false },
          plugins: {
            legend: { position: 'top', labels: { color: '#8891a3', padding: 12, font: { size: 11 } } },
            tooltip: {
              backgroundColor: 'rgba(10,14,39,0.95)', titleColor: '#00ffff',
              bodyColor: '#fff', borderColor: 'rgba(0,255,255,0.3)', borderWidth: 1,
            },
          },
          scales: {
            x: { grid: { color: 'rgba(136,145,163,0.1)' }, ticks: { color: '#8891a3', maxRotation: 45 } },
            y: {
              grid: { color: 'rgba(136,145,163,0.1)' },
              ticks: {
                color: '#8891a3',
                callback: (v) => typeof v === 'number' && v >= 1000 ? `${(v / 1000).toFixed(1)}K` : v,
              },
            },
          },
        },
      });
    }

    if (categoryRef.current && categories.length > 0) {
      if (categoryChart.current) categoryChart.current.destroy();
      const ctx = categoryRef.current.getContext('2d')!;
      const colors = ['#ff0066', '#ffaa00', '#00ff88', '#00ffff', '#aa00ff', '#ff6600', '#ff66cc', '#0066ff'];
      const top = categories.slice(0, 8);
      categoryChart.current = new Chart(ctx, {
        type: 'doughnut',
        data: {
          labels: top.map(c => c.category.replace(/_/g, ' ').toUpperCase()),
          datasets: [{
            data: top.map(c => c.count),
            backgroundColor: colors.map(c => c + 'cc'),
            borderColor: 'rgba(10,14,39,1)',
            borderWidth: 2,
          }],
        },
        options: {
          responsive: true, maintainAspectRatio: false,
          plugins: {
            legend: { position: 'right', labels: { color: '#8891a3', padding: 10, font: { size: 11 }, boxWidth: 12 } },
            tooltip: {
              backgroundColor: 'rgba(10,14,39,0.95)', titleColor: '#00ffff', bodyColor: '#fff',
              borderColor: 'rgba(0,255,255,0.3)', borderWidth: 1,
              callbacks: {
                label: (ctx) => {
                  const total = (ctx.dataset.data as number[]).reduce((a, b) => a + b, 0);
                  const pct = ((ctx.parsed / total) * 100).toFixed(1);
                  return ` ${ctx.parsed.toLocaleString()} (${pct}%)`;
                },
              },
            },
          },
        },
      });
    }

    return () => {
      trendChart.current?.destroy();
      categoryChart.current?.destroy();
    };
  }, [trend, categories]);

  return (
    <div className="chart-grid">
      <div className="chart-card" style={{ gridColumn: 'span 2' }}>
        <h3>📈 Threat Trend (24h)</h3>
        <div style={{ height: '280px' }}><canvas ref={trendRef} /></div>
      </div>
      <div className="chart-card" style={{ gridColumn: 'span 2' }}>
        <h3>🎯 Threat Category Distribution</h3>
        <div style={{ height: '280px' }}><canvas ref={categoryRef} /></div>
      </div>
    </div>
  );
};

// ─── Geo Distribution Table ───────────────────────────────────────────────────

const GeoDistributionTable: React.FC<{ geoData: GeoLocation[] }> = ({ geoData }) => {
  const getRiskColor = (score: number) =>
    score >= 70 ? '#ff0066' : score >= 40 ? '#ffaa00' : '#00ff88';

  if (!geoData.length) return null;

  return (
    <div className="table-card">
      <h3>🌍 Threat Source by Country</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th><th>Country</th><th>Code</th>
            <th>Unique IPs</th><th>Threat Events</th><th>Risk Score</th>
          </tr>
        </thead>
        <tbody>
          {geoData.slice(0, 15).map((geo, i) => (
            <tr key={geo.countryCode}>
              <td>{i + 1}</td>
              <td>{geo.country}</td>
              <td><code>{geo.countryCode}</code></td>
              <td>{geo.ipCount.toLocaleString()}</td>
              <td>{geo.threatCount.toLocaleString()}</td>
              <td>
                <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                  <div style={{ width: '70px', height: '6px', background: 'rgba(255,255,255,0.1)', borderRadius: '3px', overflow: 'hidden' }}>
                    <div style={{ width: `${Math.min(geo.riskScore, 100)}%`, height: '100%', background: getRiskColor(geo.riskScore) }} />
                  </div>
                  <span style={{ color: getRiskColor(geo.riskScore), fontWeight: 600, fontSize: '0.85rem' }}>
                    {geo.riskScore.toFixed(0)}
                  </span>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// ─── Blocklist Table ──────────────────────────────────────────────────────────

const BlocklistTable: React.FC<{ blocklists: BlocklistEntry[] }> = ({ blocklists }) => {
  if (!blocklists.length) return null;

  return (
    <div className="table-card">
      <h3>🚫 Active Blocklist</h3>
      <table>
        <thead>
          <tr>
            <th>IP Address</th><th>Blocklist</th><th>Category</th>
            <th>Reason</th><th>Added</th><th>Status</th>
          </tr>
        </thead>
        <tbody>
          {blocklists.map((entry) => (
            <tr key={entry.ipAddress}>
              <td><code style={{ color: '#ff6666' }}>{entry.ipAddress}</code></td>
              <td style={{ fontSize: '0.85rem' }}>{entry.blocklistName}</td>
              <td style={{ textTransform: 'capitalize' }}>{entry.category}</td>
              <td style={{ maxWidth: '200px', overflow: 'hidden', textOverflow: 'ellipsis', fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                {entry.reason}
              </td>
              <td style={{ fontSize: '0.8rem', color: 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
                {new Date(entry.addedDate).toLocaleString('en-GB', { dateStyle: 'short', timeStyle: 'short' })}
              </td>
              <td>
                <span className={entry.status === 'active' ? 'status-offline' : 'status-online'}>
                  {entry.status.toUpperCase()}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// ─── Dashboard Props ──────────────────────────────────────────────────────────

interface IPReputationDashboardProps {
  data: IPReputationData;
  filters: { reputationScore: string; threatCategory: string };
  onFilterChange: (filters: { reputationScore: string; threatCategory: string }) => void;
  onRefresh: () => void;
}

// ─── Main Dashboard ───────────────────────────────────────────────────────────

export const IPReputationDashboard: React.FC<IPReputationDashboardProps> = ({
  data,
  filters,
  onFilterChange,
  onRefresh,
}) => {
  const formatLastUpdate = (timestamp: string): string => {
    return new Date(timestamp).toLocaleString('en-GB', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      timeZone: 'Asia/Jakarta',
      hour12: false,
    });
  };

  return (
    <div className="dashboard-container">
      {/* Header */}
      <div className="dashboard-header">
        <div>
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #ff0066, #ffaa00)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}>
            IP Reputation & Threat Intelligence
          </h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
            Real-time IP reputation scoring and threat analysis
          </p>
          <span className="last-update">
            ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)} WIB
          </span>
        </div>
        <div style={{ display: 'flex', gap: '8px', alignItems: 'flex-start' }}>
          <button className="filter-btn primary" onClick={onRefresh}>🔄 Refresh</button>
        </div>
      </div>

      {/* Stats */}
      <ReputationStatsGrid stats={data.stats} />

      {/* Risk Score */}
      <RiskScoreCard riskScore={data.stats.riskScore} />

      {/* Filters */}
      <div className="table-card" style={{ padding: '15px 20px' }}>
        <div style={{ display: 'flex', gap: '12px', alignItems: 'center', flexWrap: 'wrap' }}>
          <span style={{ color: 'var(--text-secondary)', fontSize: '0.9rem' }}>Filter:</span>
          <select
            className="filter-btn"
            value={filters.reputationScore}
            onChange={e => onFilterChange({ ...filters, reputationScore: e.target.value })}
            style={{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', border: '1px solid rgba(255,255,255,0.1)', padding: '6px 12px', borderRadius: '6px' }}
          >
            <option value="all">All Reputation</option>
            <option value="critical">Critical</option>
            <option value="malicious">Malicious</option>
            <option value="suspicious">Suspicious</option>
            <option value="clean">Clean</option>
          </select>
          <select
            className="filter-btn"
            value={filters.threatCategory}
            onChange={e => onFilterChange({ ...filters, threatCategory: e.target.value })}
            style={{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', border: '1px solid rgba(255,255,255,0.1)', padding: '6px 12px', borderRadius: '6px' }}
          >
            <option value="all">All Categories</option>
            <option value="malware">Malware</option>
            <option value="phishing">Phishing</option>
            <option value="botnet">Botnet</option>
            <option value="scanning">Scanning</option>
            <option value="brute_force">Brute Force</option>
            <option value="ddos">DDoS</option>
            <option value="c2">C2</option>
          </select>
        </div>
      </div>

      {/* Tables & Charts */}
      <MaliciousIPsTable ips={data.topMaliciousIPs} />
      <ActivityFeed activities={data.recentActivity} />
      <ThreatCharts trend={data.reputationTrend} categories={data.threatsByCategory} />
      <GeoDistributionTable geoData={data.geoDistribution} />
      <BlocklistTable blocklists={data.blocklists} />
    </div>
  );
};