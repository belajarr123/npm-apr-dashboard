import React from 'react';
import { useBandwidthAnalysis } from '../hooks/useBandwidthAnalysis';
import '../styles/bandwidth-analysis.css';
import { TimeRange } from '../bandwidth-analysis-types';

interface BandwidthAnalysisDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(2))} ${sizes[i]}`;
}

//function formatBytesPerSec(bytes: number): string {
  //return `${formatBytes(bytes)}/s`;
//}

function formatMbps(mbps: number): string {
  return `${mbps.toFixed(2)} Mbps`;
}

const StatsCard: React.FC<{
  title: string;
  value: string;
  change: number;
  icon: string;
  variant: 'cyan' | 'green' | 'orange' | 'pink';
}> = ({ title, value, change, icon, variant }) => {
  const colors: Record<string, { bg: string; text: string; border: string }> = {
    cyan:   { bg: 'bg-cyan-500/10',   text: 'text-cyan-400',   border: 'border-cyan-500/30' },
    green:  { bg: 'bg-green-500/10',  text: 'text-green-400',  border: 'border-green-500/30' },
    orange: { bg: 'bg-orange-500/10', text: 'text-orange-400', border: 'border-orange-500/30' },
    pink:   { bg: 'bg-pink-500/10',   text: 'text-pink-400',   border: 'border-pink-500/30' },
  };
  const c = colors[variant];

  return (
    <div className={`rounded-xl p-5 border ${c.border} ${c.bg} backdrop-blur-sm`}>
      <div className="flex items-center justify-between mb-3">
        <span className="text-gray-400 text-sm font-medium">{title}</span>
        <span className="text-xl">{icon}</span>
      </div>
      <div className={`text-2xl font-bold ${c.text}`}>{value}</div>
      <div className={`mt-2 text-xs flex items-center gap-1 ${change < 0 ? 'text-green-400' : 'text-red-400'}`}>
        <span>{change < 0 ? '↘️' : '↗️'}</span>
        <span>{Math.abs(change).toFixed(1)}% vs previous</span>
      </div>
    </div>
  );
};

export const BandwidthAnalysisDashboard: React.FC<BandwidthAnalysisDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useBandwidthAnalysis(timeRange);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading bandwidth analysis data...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-red-400">Error: {error}</div>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">No data available</div>
      </div>
    );
  }

  // Safe defaults for all data
  const stats = data.stats || {
    currentBandwidthMbps: 0,
    capacityMbps: 0,
    utilizationPercent: 0,
    peakBandwidthMbps: 0,
    peakTime: 'N/A',
    avgUtilizationPercent: 0,
    avgChangePercent: 0,
    totalTrafficBytes: 0,
    totalChangePercent: 0,
    uploadMbps: 0,
    downloadMbps: 0,
  };

  const timeline = data.timeline || [];
  const interfaces = data.interfaces || [];
  const topTalkers = data.topTalkers || [];
  const protocolDist = data.protocolDist || [];
  const applicationDist = data.applicationDist || [];
  const hourlyPattern = data.hourlyPattern || [];

  return (
    <div className="p-6 space-y-6">
      {/* Header + time-range selector */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold text-cyan-500 mb-2">
            Bandwidth Analysis & Monitoring
          </h1>
          <p className="text-gray-400 mb-2">
            Real-time network bandwidth utilization and traffic analysis
          </p>
          <div className="flex items-center gap-2 text-sm text-cyan-400">
            <span>⏱️ Last Update:</span>
            <span>{data.lastUpdate || 'N/A'}</span>
          </div>
        </div>

        <div className="flex gap-2 bg-gray-800/50 p-1 rounded-lg">
          {(['1h', '6h', '24h', '7d', '30d'] as TimeRange[]).map((range) => (
            <button
              key={range}
              className={`px-4 py-2 rounded-md text-sm font-medium transition-all ${
                timeRange === range
                  ? 'bg-cyan-500 text-white'
                  : 'text-gray-400 hover:text-white hover:bg-gray-700'
              }`}
              onClick={() => onTimeRangeChange(range)}
            >
              {range}
            </button>
          ))}
        </div>
      </div>

      {/* Stats cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatsCard 
          title="Current Bandwidth" 
          value={formatMbps(stats.currentBandwidthMbps)} 
          change={stats.avgChangePercent} 
          icon="📊" 
          variant="cyan" 
        />
        <StatsCard 
          title="Total Traffic" 
          value={formatBytes(stats.totalTrafficBytes)} 
          change={stats.totalChangePercent} 
          icon="🌐" 
          variant="green" 
        />
        <StatsCard 
          title="Peak Bandwidth" 
          value={formatMbps(stats.peakBandwidthMbps)} 
          change={stats.avgChangePercent} 
          icon="📈" 
          variant="orange" 
        />
        <StatsCard 
          title="Utilization" 
          value={`${stats.utilizationPercent.toFixed(1)}%`}
          change={stats.avgChangePercent} 
          icon="⚡" 
          variant="pink" 
        />
      </div>

      {/* Timeline */}
      {timeline.length > 0 ? (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-cyan-500">📉</span> Bandwidth Timeline
          </h3>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-gray-400 border-b border-gray-700">
                  <th className="text-left py-3 px-2">Timestamp</th>
                  <th className="text-right py-3 px-2">Inbound</th>
                  <th className="text-right py-3 px-2">Outbound</th>
                  <th className="text-right py-3 px-2">Total</th>
                </tr>
              </thead>
              <tbody>
                {timeline.map((point, idx) => (
                  <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                    <td className="py-2 px-2 text-gray-300">{point.timestamp}</td>
                    <td className="py-2 px-2 text-right text-cyan-400">{formatBytes(point.inBytes)}</td>
                    <td className="py-2 px-2 text-right text-green-400">{formatBytes(point.outBytes)}</td>
                    <td className="py-2 px-2 text-right text-gray-300 font-medium">
                      {formatBytes(point.inBytes + point.outBytes)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50 text-center text-gray-400">
          No timeline data available
        </div>
      )}

      {/* Interfaces */}
      {interfaces.length > 0 ? (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-orange-500">🌐</span> Interface Utilization
          </h3>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-gray-400 border-b border-gray-700">
                  <th className="text-left py-3 px-2">Interface</th>
                  <th className="text-right py-3 px-2">Inbound</th>
                  <th className="text-right py-3 px-2">Outbound</th>
                  <th className="text-left py-3 px-2" style={{ minWidth: 140 }}>Utilization</th>
                  <th className="text-left py-3 px-2">Status</th>
                </tr>
              </thead>
              <tbody>
                {interfaces.map((iface, idx) => {
                  const statusColor = iface.status === 'up' ? 'text-green-400' : 'text-red-400';
                  const barColor =
                    iface.utilizationPct > 80 ? 'bg-red-500' :
                    iface.utilizationPct > 60 ? 'bg-orange-500' :
                    'bg-cyan-500';
                  return (
                    <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                      <td className="py-2 px-2">
                        <div className="text-gray-200 font-medium">{iface.name}</div>
                        <div className="text-gray-500 text-xs">{iface.label}</div>
                      </td>
                      <td className="py-2 px-2 text-right text-cyan-400">{formatBytes(iface.inTrafficBytes)}</td>
                      <td className="py-2 px-2 text-right text-green-400">{formatBytes(iface.outTrafficBytes)}</td>
                      <td className="py-2 px-2">
                        <div className="flex items-center gap-2">
                          <div className="flex-1 h-2 bg-gray-700 rounded-full overflow-hidden">
                            <div className={`h-full rounded-full ${barColor}`} style={{ width: `${iface.utilizationPct}%` }} />
                          </div>
                          <span className="text-gray-300 text-xs w-12 text-right">{iface.utilizationPct.toFixed(1)}%</span>
                        </div>
                      </td>
                      <td className="py-2 px-2">
                        <span className={`text-xs font-semibold ${statusColor}`}>
                          {iface.status.toUpperCase()}
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      ) : (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50 text-center text-gray-400">
          No interface data available
        </div>
      )}

      {/* Top talkers + Protocol distribution */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {topTalkers.length > 0 ? (
          <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
            <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
              <span className="text-pink-500">🏆</span> Top Bandwidth Consumers
            </h3>
            <div className="space-y-3">
              {topTalkers.map((talker, idx) => (
                <div key={idx} className="flex justify-between items-center p-3 bg-gray-700/30 rounded-lg">
                  <div>
                    <div className="text-gray-200 font-medium font-mono text-sm">{talker.ip}</div>
                    <div className="text-xs text-gray-400">{talker.hostname || 'Unknown'} • {talker.sessions} sessions</div>
                  </div>
                  <div className="text-right">
                    <div className="text-cyan-400 font-medium">{formatBytes(talker.totalBytes)}</div>
                    <div className="text-xs text-gray-400">
                      ↑ {formatBytes(talker.uploadBytes)} ↓ {formatBytes(talker.downloadBytes)}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        ) : (
          <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50 text-center text-gray-400">
            No consumer data available
          </div>
        )}

        {protocolDist.length > 0 ? (
          <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
            <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
              <span className="text-green-500">📊</span> Protocol Distribution
            </h3>
            <div className="space-y-4">
              {protocolDist.map((proto, idx) => {
                const total = protocolDist.reduce((sum, p) => sum + p.bytes, 0);
                const percent = total > 0 ? (proto.bytes / total * 100) : 0;
                const barColors = ['bg-cyan-500', 'bg-green-500', 'bg-orange-500', 'bg-pink-500', 'bg-purple-500'];
                return (
                  <div key={idx} className="space-y-2">
                    <div className="flex justify-between text-sm">
                      <span className="text-gray-300">{proto.protocol}</span>
                      <span className="text-cyan-400 font-medium">{percent.toFixed(1)}%</span>
                    </div>
                    <div className="h-2 bg-gray-700 rounded-full overflow-hidden">
                      <div 
                        className={`h-full rounded-full transition-all ${barColors[idx % barColors.length]}`} 
                        style={{ width: `${percent}%` }} 
                      />
                    </div>
                    <div className="text-xs text-gray-500">{formatBytes(proto.bytes)}</div>
                  </div>
                );
              })}
            </div>
          </div>
        ) : (
          <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50 text-center text-gray-400">
            No distribution data available
          </div>
        )}
      </div>

      {/* Application distribution */}
      {applicationDist.length > 0 && (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-purple-500">📱</span> Application Distribution
          </h3>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {applicationDist.map((app, idx) => {
              const total = applicationDist.reduce((sum, a) => sum + a.bytes, 0);
              const percent = total > 0 ? (app.bytes / total * 100) : 0;
              return (
                <div key={idx} className="p-4 bg-gray-700/30 rounded-lg">
                  <div className="text-gray-300 font-medium mb-2">{app.application}</div>
                  <div className="text-cyan-400 text-xl font-bold mb-1">{percent.toFixed(1)}%</div>
                  <div className="text-xs text-gray-500">{formatBytes(app.bytes)}</div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Hourly pattern */}
      {hourlyPattern.length > 0 && (
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-purple-500">🕐</span> Hourly Pattern
          </h3>
          <div className="space-y-2">
            {hourlyPattern.map((h) => {
              const label = `${String(h.hour).padStart(2, '0')}:00`;
              const maxVal = Math.max(...hourlyPattern.map(x => x.bytes));
              const widthPct = maxVal > 0 ? (h.bytes / maxVal) * 100 : 0;
              return (
                <div key={h.hour} className="flex items-center gap-3">
                  <span className="text-gray-400 text-xs w-12 text-right">{label}</span>
                  <div className="flex-1 h-3 bg-gray-700 rounded-full overflow-hidden">
                    <div 
                      className="h-full rounded-full bg-gradient-to-r from-cyan-500 to-green-500" 
                      style={{ width: `${widthPct}%` }} 
                    />
                  </div>
                  <span className="text-gray-300 text-xs w-24 text-right">{formatBytes(h.bytes)}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
};