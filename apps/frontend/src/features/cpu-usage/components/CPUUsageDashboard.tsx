import React from 'react';
import { useCPUUsage } from '../hooks/useCPUUsage';
import { TimeRange, CPUCore, TopProcess } from '../cpu-usage-types';

interface CPUUsageDashboardProps {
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
  variant: 'warning' | 'info' | 'success' | 'critical';
}> = ({ title, value, change, icon, variant }) => {
  const variantColors = {
    warning: { bg: 'bg-orange-500/10', text: 'text-orange-400', border: 'border-orange-500/30' },
    info: { bg: 'bg-cyan-500/10', text: 'text-cyan-400', border: 'border-cyan-500/30' },
    success: { bg: 'bg-green-500/10', text: 'text-green-400', border: 'border-green-500/30' },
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

const CPUCoresGrid: React.FC<{ cores: CPUCore[] }> = ({ cores }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-cyan-500">🔢</span> CPU Core Utilization
    </h3>
    <div className="grid grid-cols-4 sm:grid-cols-8 lg:grid-cols-16 gap-4">
      {cores.map((core) => {
        const gradients = {
          low: 'linear-gradient(180deg, #00ffff, #00ff88)',
          medium: 'linear-gradient(180deg, #ffaa00, #00ffff)',
          high: 'linear-gradient(180deg, #ff0066, #ff6600)',
        };

        return (
          <div key={core.coreId} className="flex flex-col items-center gap-2">
            <div className="text-xs text-gray-400 font-semibold">Core {core.coreId}</div>
            <div className="w-10 h-28 bg-cyan-500/10 rounded-md flex items-end overflow-hidden">
              <div
                className="w-full rounded-t-md transition-all duration-500"
                style={{
                  height: `${core.usage}%`,
                  background: gradients[core.status],
                }}
              />
            </div>
            <div className="text-xs font-bold text-cyan-400">{core.usage}%</div>
          </div>
        );
      })}
    </div>
  </div>
);

const TopProcessesTable: React.FC<{ processes: TopProcess[] }> = ({ processes }) => {
  const getCPUColor = (cpu: number) => {
    if (cpu >= 15) return 'text-red-400';
    if (cpu >= 8) return 'text-orange-400';
    return 'text-cyan-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-orange-500">🔝</span> Top CPU Consuming Processes
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">PID</th>
              <th className="text-left py-3 px-2">Process Name</th>
              <th className="text-left py-3 px-2">User</th>
              <th className="text-right py-3 px-2">CPU %</th>
              <th className="text-right py-3 px-2">Memory</th>
              <th className="text-right py-3 px-2">Threads</th>
              <th className="text-left py-3 px-2">Uptime</th>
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
                  <span className={`font-bold ${getCPUColor(proc.cpuPercent)}`}>
                    {proc.cpuPercent}%
                  </span>
                </td>
                <td className="py-2 px-2 text-right text-purple-400">{formatBytes(proc.memory)}</td>
                <td className="py-2 px-2 text-right text-gray-300">{proc.threads}</td>
                <td className="py-2 px-2 text-gray-400 text-xs">{proc.uptime}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

const CPUBreakdownCard: React.FC<{ breakdown: any }> = ({ breakdown }) => {
  const breakdownItems = [
    { label: 'User Space', value: breakdown.userSpace, color: '#00ffff' },
    { label: 'System (Kernel)', value: breakdown.system, color: '#ff6600' },
    { label: 'I/O Wait', value: breakdown.ioWait, color: '#ffaa00' },
    { label: 'IRQ/SoftIRQ', value: breakdown.irq, color: '#aa00ff' },
    { label: 'Steal', value: breakdown.steal, color: '#ff0066' },
    { label: 'Idle', value: breakdown.idle, color: '#00ff88' },
  ];

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-purple-500">⚙️</span> CPU Breakdown
      </h3>
      <div className="space-y-4">
        {breakdownItems.map((item, idx) => (
          <div key={idx} className="flex items-center gap-4">
            <div className="min-w-[140px] text-sm text-gray-300">{item.label}</div>
            <div className="flex-1 h-6 bg-gray-700/30 rounded-full overflow-hidden">
              <div
                className="h-full rounded-full transition-all duration-500"
                style={{
                  width: `${item.value}%`,
                  background: item.color,
                }}
              />
            </div>
            <div className="min-w-[60px] text-right text-sm font-bold text-cyan-400">
              {item.value.toFixed(1)}%
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

const SystemActivityGrid: React.FC<{ activity: any }> = ({ activity }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-green-500">🔄</span> System Activity
    </h3>
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div className="bg-gray-900/50 rounded-lg p-4 text-center border border-cyan-500/20">
        <div className="text-2xl mb-2">🔄</div>
        <div className="text-xs text-gray-400 mb-2">Context Switches/sec</div>
        <div className="text-xl font-bold text-cyan-400 font-mono mb-1">
          {formatNumber(activity.contextSwitches)}
        </div>
        <div className="text-xs text-cyan-400">Normal</div>
      </div>

      <div className="bg-gray-900/50 rounded-lg p-4 text-center border border-cyan-500/20">
        <div className="text-2xl mb-2">⚡</div>
        <div className="text-xs text-gray-400 mb-2">Interrupts/sec</div>
        <div className="text-xl font-bold text-cyan-400 font-mono mb-1">
          {formatNumber(activity.interrupts)}
        </div>
        <div className="text-xs text-cyan-400">Normal</div>
      </div>

      <div className="bg-gray-900/50 rounded-lg p-4 text-center border border-green-500/20">
        <div className="text-2xl mb-2">🔢</div>
        <div className="text-xs text-gray-400 mb-2">Running Processes</div>
        <div className="text-xl font-bold text-green-400 font-mono mb-1">
          {activity.runningProcesses}
        </div>
        <div className="text-xs text-green-400">Good</div>
      </div>

      <div className="bg-gray-900/50 rounded-lg p-4 text-center border border-green-500/20">
        <div className="text-2xl mb-2">💤</div>
        <div className="text-xs text-gray-400 mb-2">Blocked Processes</div>
        <div className="text-xl font-bold text-green-400 font-mono mb-1">
          {activity.blockedProcesses}
        </div>
        <div className="text-xs text-green-400">Good</div>
      </div>
    </div>
  </div>
);

export const CPUUsageDashboard: React.FC<CPUUsageDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useCPUUsage(timeRange);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading CPU usage data...</div>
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
              background: 'linear-gradient(135deg, #ff6600, #ff0066)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
            }}
          >
            CPU Usage Monitoring
          </h1>
          <p className="text-gray-400 mb-2">
            Real-time CPU utilization, process tracking, and load analysis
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
          title="Overall CPU Usage"
          value={`${data.stats.overallUsage.toFixed(1)}%`}
          change={`${data.stats.usageChange >= 0 ? '+' : ''}${data.stats.usageChange.toFixed(1)}% ${data.stats.usageChange >= 0 ? 'increase' : 'decrease'}`}
          icon="💻"
          variant="warning"
        />
        <StatsCard
          title="System Load (1m)"
          value={data.stats.systemLoad1m.toFixed(2)}
          change={`${data.stats.coresAvailable} cores available`}
          icon="⚖️"
          variant="info"
        />
        <StatsCard
          title="User CPU"
          value={`${data.stats.userCpu.toFixed(1)}%`}
          change="Application load"
          icon="👤"
          variant="success"
        />
        <StatsCard
          title="System CPU"
          value={`${data.stats.systemCpu.toFixed(1)}%`}
          change="Kernel overhead"
          icon="⚙️"
          variant="critical"
        />
      </div>

      <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
        <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
          <span className="text-cyan-500">📊</span> Real-time CPU Usage (Last {timeRange})
        </h3>
        <div className="h-64 flex items-center justify-center text-gray-400">
          Chart placeholder - Integrate with chart library
        </div>
      </div>

      <CPUCoresGrid cores={data.cores} />

      <TopProcessesTable processes={data.topProcesses} />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-green-500">📈</span> CPU Load Average
          </h3>
          <div className="h-64 flex items-center justify-center text-gray-400">
            Chart placeholder - Integrate with chart library
          </div>
        </div>

        <CPUBreakdownCard breakdown={data.breakdown} />
      </div>

      <SystemActivityGrid activity={data.systemActivity} />
    </div>
  );
};
