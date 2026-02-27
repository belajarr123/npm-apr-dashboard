import React from 'react';
import { useMemoryUsage } from '../hooks/useMemoryUsage';
import { TimeRange, MemoryOverview, MemoryBreakdown, TopMemoryProcess } from '../memory-usage-types';

interface MemoryUsageDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

function formatNumber(num: number): string {
  return num.toLocaleString();
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(1))} ${sizes[i]}`;
}

const StatsCard: React.FC<{
  title: string;
  value: string;
  change: string;
  icon: string;
  variant: 'warning' | 'success' | 'info' | 'critical';
}> = ({ title, value, change, icon, variant }) => {
  const variantColors = {
    warning: { bg: 'bg-orange-500/10', text: 'text-orange-400', border: 'border-orange-500/30' },
    success: { bg: 'bg-green-500/10', text: 'text-green-400', border: 'border-green-500/30' },
    info: { bg: 'bg-cyan-500/10', text: 'text-cyan-400', border: 'border-cyan-500/30' },
    critical: { bg: 'bg-red-500/10', text: 'text-red-400', border: 'border-red-500/30' },
  };
  const c = variantColors[variant];

  return (
    <div className={`rounded-xl p-5 border ${c.border} ${c.bg} backdrop-blur-sm`}>
      <div className="flex items-center justify-between mb-3">
        <span className="text-gray-400 text-sm font-medium">{title}</span>
        <span className="text-xl">{icon}</span>
      </div>
      <div className={`text-2xl font-bold ${c.text}`}>{value}</div>
      <div className="mt-2 text-xs flex items-center gap-1 text-cyan-400">
        <span>↗️</span>
        <span>{change}</span>
      </div>
    </div>
  );
};

const MemoryOverviewBar: React.FC<{ overview: MemoryOverview }> = ({ overview }) => {
  const total = overview.totalGb;
  const usedPercent = (overview.usedGb / total) * 100;
  const cachePercent = (overview.cacheGb / total) * 100;
  const buffersPercent = (overview.buffersGb / total) * 100;
  const freePercent = (overview.freeGb / total) * 100;

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-purple-500">💾</span> Memory Overview
      </h3>
      <div className="p-5">
        <div className="h-14 flex rounded-full overflow-hidden border-2 border-cyan-500/30">
          <div
            className="flex items-center justify-center text-xs font-semibold text-gray-900"
            style={{
              width: `${usedPercent}%`,
              background: 'linear-gradient(90deg, #ff6600, #ff0066)',
            }}
            title={`Used: ${overview.usedGb.toFixed(1)} GB`}
          >
            {usedPercent > 10 && `Used: ${overview.usedGb.toFixed(1)} GB`}
          </div>
          <div
            className="flex items-center justify-center text-xs font-semibold text-gray-900"
            style={{
              width: `${cachePercent}%`,
              background: 'linear-gradient(90deg, #00ffff, #00ff88)',
            }}
            title={`Cache: ${overview.cacheGb.toFixed(1)} GB`}
          >
            {cachePercent > 10 && `Cache: ${overview.cacheGb.toFixed(1)} GB`}
          </div>
          <div
            className="flex items-center justify-center text-xs font-semibold text-gray-900"
            style={{
              width: `${buffersPercent}%`,
              background: 'linear-gradient(90deg, #00ff88, #ffaa00)',
            }}
            title={`Buffers: ${overview.buffersGb.toFixed(1)} GB`}
          >
            {buffersPercent > 5 && `Buffers: ${overview.buffersGb.toFixed(1)} GB`}
          </div>
          <div
            className="flex items-center justify-center text-xs font-semibold text-gray-900"
            style={{
              width: `${freePercent}%`,
              background: 'linear-gradient(90deg, #8891a3, #e8edf4)',
            }}
            title={`Free: ${overview.freeGb.toFixed(1)} GB`}
          >
            {freePercent > 10 && `Free: ${overview.freeGb.toFixed(1)} GB`}
          </div>
        </div>
        <div className="flex justify-between mt-3 text-sm text-gray-400">
          <span>0 GB</span>
          <span className="text-cyan-400 font-semibold">Total: {total.toFixed(0)} GB</span>
          <span>{total.toFixed(0)} GB</span>
        </div>
      </div>
    </div>
  );
};

const MemoryBreakdownTable: React.FC<{ breakdown: MemoryBreakdown[] }> = ({ breakdown }) => {
  const getStatusColor = (status: string) => {
    if (status === 'excellent') return 'bg-green-500/20 text-green-400';
    if (status === 'good') return 'bg-cyan-500/20 text-cyan-400';
    if (status === 'warning') return 'bg-orange-500/20 text-orange-400';
    return 'bg-red-500/20 text-red-400';
  };

  const getBarColor = (category: string) => {
    if (category.includes('Used')) return '#ff6600';
    if (category.includes('Cache')) return '#00ffff';
    if (category.includes('Buffers')) return '#00ff88';
    if (category.includes('Shared')) return '#aa00ff';
    return '#8891a3';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-green-500">📋</span> Memory Breakdown
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">Category</th>
              <th className="text-right py-3 px-2">Size</th>
              <th className="text-left py-3 px-2 w-1/3">Percentage</th>
              <th className="text-left py-3 px-2">Status</th>
            </tr>
          </thead>
          <tbody>
            {breakdown.map((item, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2 text-gray-200 font-medium">{item.category}</td>
                <td className="py-2 px-2 text-right text-cyan-400">{item.sizeGb.toFixed(1)} GB</td>
                <td className="py-2 px-2">
                  <div className="flex items-center gap-2">
                    <div className="flex-1 h-2 bg-gray-700/30 rounded-full overflow-hidden">
                      <div
                        className="h-full rounded-full transition-all duration-500"
                        style={{
                          width: `${item.percentage}%`,
                          background: getBarColor(item.category),
                        }}
                      />
                    </div>
                    <span className="text-cyan-400 font-mono text-xs min-w-[45px]">
                      {item.percentage.toFixed(1)}%
                    </span>
                  </div>
                </td>
                <td className="py-2 px-2">
                  <span className={`px-2 py-1 rounded-full text-xs font-semibold ${getStatusColor(item.status)}`}>
                    {item.status.charAt(0).toUpperCase() + item.status.slice(1)}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

const TopProcessesTable: React.FC<{ processes: TopMemoryProcess[] }> = ({ processes }) => {
  const getMemColor = (percent: number) => {
    if (percent >= 5) return 'text-red-400';
    if (percent >= 3) return 'text-orange-400';
    return 'text-cyan-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-pink-500">📊</span> Top Memory Consuming Processes
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">PID</th>
              <th className="text-left py-3 px-2">Process Name</th>
              <th className="text-left py-3 px-2">User</th>
              <th className="text-right py-3 px-2">Memory (RSS)</th>
              <th className="text-right py-3 px-2">Virtual Mem</th>
              <th className="text-right py-3 px-2">Shared</th>
              <th className="text-right py-3 px-2">% Memory</th>
            </tr>
          </thead>
          <tbody>
            {processes.map((proc, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2 text-gray-300">{proc.pid}</td>
                <td className="py-2 px-2">
                  <code className="text-cyan-400 text-xs">{proc.processName}</code>
                </td>
                <td className="py-2 px-2 text-gray-400">{proc.user}</td>
                <td className="py-2 px-2 text-right">
                  <span className={`font-bold ${getMemColor(proc.memoryPercent)}`}>
                    {formatBytes(proc.memoryRss)}
                  </span>
                </td>
                <td className="py-2 px-2 text-right text-purple-400">{formatBytes(proc.virtualMemory)}</td>
                <td className="py-2 px-2 text-right text-gray-300">{formatBytes(proc.shared)}</td>
                <td className="py-2 px-2 text-right text-orange-400">{proc.memoryPercent.toFixed(1)}%</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

const SwapDetailsCard: React.FC<{ swap: any }> = ({ swap }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-cyan-500">🔄</span> Swap Usage Details
    </h3>
    <div className="space-y-5">
      <div className="h-12 flex rounded-full overflow-hidden border-2 border-cyan-500/30">
        <div
          className="flex items-center justify-center text-xs font-semibold text-white"
          style={{
            width: `${swap.usedPercent}%`,
            background: 'linear-gradient(90deg, #ff6600, #ff0066)',
          }}
        >
          {swap.usedPercent > 10 && `Used: ${swap.usedGb.toFixed(1)} GB`}
        </div>
        <div
          className="flex items-center justify-center text-xs font-semibold text-gray-900"
          style={{
            width: `${100 - swap.usedPercent}%`,
            background: 'linear-gradient(90deg, #00ff88, #00ffff)',
          }}
        >
          {(100 - swap.usedPercent) > 10 && `Free: ${swap.freeGb.toFixed(1)} GB`}
        </div>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-gray-900/50 rounded-lg p-3 text-center">
          <div className="text-xs text-gray-400 mb-1">Total Swap</div>
          <div className="text-lg font-bold text-cyan-400 font-mono">{swap.totalGb.toFixed(1)} GB</div>
        </div>
        <div className="bg-gray-900/50 rounded-lg p-3 text-center">
          <div className="text-xs text-gray-400 mb-1">Swap In/sec</div>
          <div className="text-lg font-bold text-cyan-400 font-mono">{swap.swapInKb} KB</div>
        </div>
        <div className="bg-gray-900/50 rounded-lg p-3 text-center">
          <div className="text-xs text-gray-400 mb-1">Swap Out/sec</div>
          <div className="text-lg font-bold text-cyan-400 font-mono">{swap.swapOutKb} KB</div>
        </div>
        <div className="bg-gray-900/50 rounded-lg p-3 text-center">
          <div className="text-xs text-gray-400 mb-1">Swappiness</div>
          <div className="text-lg font-bold text-cyan-400 font-mono">{swap.swappiness}</div>
        </div>
      </div>
    </div>
  </div>
);

const MemoryPerformanceCard: React.FC<{ performance: any }> = ({ performance }) => {
  const getPressureColor = (pressure: string) => {
    if (pressure === 'High') return 'text-red-400';
    if (pressure === 'Medium') return 'text-orange-400';
    return 'text-green-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-yellow-500">⚡</span> Memory Performance
      </h3>
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-gray-900/50 rounded-lg p-4 text-center">
          <div className="text-2xl mb-2">📄</div>
          <div className="text-xs text-gray-400 mb-2">Page Faults</div>
          <div className="text-lg font-bold text-cyan-400 font-mono mb-1">
            {formatNumber(performance.pageFaultsPerSec)}/sec
          </div>
          <div className="text-xs text-cyan-400">Normal</div>
        </div>

        <div className="bg-gray-900/50 rounded-lg p-4 text-center">
          <div className="text-2xl mb-2">📄</div>
          <div className="text-xs text-gray-400 mb-2">Major Faults</div>
          <div className="text-lg font-bold text-green-400 font-mono mb-1">
            {formatNumber(performance.majorFaultsPerSec)}/sec
          </div>
          <div className="text-xs text-green-400">Good</div>
        </div>

        <div className="bg-gray-900/50 rounded-lg p-4 text-center">
          <div className="text-2xl mb-2">💨</div>
          <div className="text-xs text-gray-400 mb-2">Cache Hit Rate</div>
          <div className="text-lg font-bold text-green-400 font-mono mb-1">
            {performance.cacheHitRate.toFixed(1)}%
          </div>
          <div className="text-xs text-green-400">Excellent</div>
        </div>

        <div className="bg-gray-900/50 rounded-lg p-4 text-center">
          <div className="text-2xl mb-2">📊</div>
          <div className="text-xs text-gray-400 mb-2">Memory Pressure</div>
          <div className={`text-lg font-bold font-mono mb-1 ${getPressureColor(performance.memoryPressure)}`}>
            {performance.memoryPressure}
          </div>
          <div className={`text-xs ${getPressureColor(performance.memoryPressure)}`}>
            {performance.memoryPressure === 'High' ? 'Warning' : performance.memoryPressure === 'Medium' ? 'Warning' : 'Good'}
          </div>
        </div>
      </div>
    </div>
  );
};

export const MemoryUsageDashboard: React.FC<MemoryUsageDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useMemoryUsage(timeRange);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading memory usage data...</div>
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

  if (!data) return null;

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <h1
            className="text-2xl font-bold mb-2"
            style={{
              background: 'linear-gradient(135deg, #aa00ff, #ff00aa)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
            }}
          >
            Memory Statistics & Usage
          </h1>
          <p className="text-gray-400 mb-2">
            Real-time memory utilization, swap usage, and allocation tracking
          </p>
          <div className="flex items-center gap-2 text-sm text-cyan-400">
            <span>⏱️ Last Update:</span>
            <span>{data.lastUpdate}</span>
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

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatsCard
          title="Memory Usage"
          value={`${data.stats.memoryUsagePercent.toFixed(1)}%`}
          change={`${data.stats.memoryUsedGb.toFixed(1)} GB / ${data.stats.memoryTotalGb.toFixed(0)} GB`}
          icon="💾"
          variant="warning"
        />
        <StatsCard
          title="Available Memory"
          value={`${data.stats.availableGb.toFixed(1)} GB`}
          change={`${data.stats.availablePercent.toFixed(1)}% remaining`}
          icon="✅"
          variant="success"
        />
        <StatsCard
          title="Swap Usage"
          value={`${data.stats.swapUsagePercent.toFixed(1)}%`}
          change={`${data.stats.swapUsedGb.toFixed(1)} GB / ${data.stats.swapTotalGb.toFixed(0)} GB`}
          icon="🔄"
          variant="info"
        />
        <StatsCard
          title="Page Faults/sec"
          value={formatNumber(data.stats.pageFaultsPerSec)}
          change={`${data.stats.pageFaultsChange >= 0 ? '+' : ''}${data.stats.pageFaultsChange} ${data.stats.pageFaultsChange >= 0 ? 'increase' : 'decrease'}`}
          icon="⚠️"
          variant="critical"
        />
      </div>

      <MemoryOverviewBar overview={data.overview} />

      <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
        <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
          <span className="text-cyan-500">📊</span> Real-time Memory Usage (Last {timeRange})
        </h3>
        <div className="h-64 flex items-center justify-center text-gray-400">
          Chart placeholder - Integrate with chart library
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <MemoryBreakdownTable breakdown={data.breakdown} />
        
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-green-500">🥧</span> Memory Distribution
          </h3>
          <div className="h-64 flex items-center justify-center text-gray-400">
            Chart placeholder - Integrate with chart library
          </div>
        </div>
      </div>

      <TopProcessesTable processes={data.topProcesses} />

      <SwapDetailsCard swap={data.swapDetails} />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-green-500">📈</span> Memory Trend (24 Hours)
          </h3>
          <div className="h-64 flex items-center justify-center text-gray-400">
            Chart placeholder - Integrate with chart library
          </div>
        </div>

        <MemoryPerformanceCard performance={data.performance} />
      </div>
    </div>
  );
};
