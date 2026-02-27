import React from 'react';
import { useDatabasePerformance } from '../hooks/useDatabasePerformance';
import {
  TimeRange,
  DatabaseInstance,
  TopQuery,
} from '../database-performance-types';
import { RecentQueriesWidget } from './RecentQueriesWidget';

interface DatabasePerformanceDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

function formatMs(ms: number | undefined): string {
  return `${(ms || 0).toFixed(1)}ms`;
}

function formatNumber(num: number | undefined): string {
  return (num || 0).toLocaleString();
}

const StatsCard: React.FC<{
  title: string;
  value: string | number;
  change: number | undefined;
  icon: string;
  variant: 'success' | 'info' | 'warning' | 'critical';
}> = ({ title, value, change, icon, variant }) => {
  const colors = {
    success: 'text-green-400',
    info: 'text-blue-400',
    warning: 'text-yellow-400',
    critical: 'text-red-400',
  };

  const isPositive = (change || 0) >= 0;

  return (
    <div className="bg-gray-800 p-5 rounded-xl border border-gray-700 shadow-lg">
      <div className="flex justify-between items-start">
        <div>
          <p className="text-gray-400 text-sm font-medium">{title}</p>
          <h3 className={`text-2xl font-bold mt-1 ${colors[variant]}`}>{value}</h3>
          <p className="text-xs text-gray-500 mt-2">
            <span className={isPositive ? 'text-green-500' : 'text-red-500'}>
              {isPositive ? '↑' : '↓'} {Math.abs(change || 0)}%
            </span> vs last period
          </p>
        </div>
        <div className={`p-3 rounded-lg bg-gray-900 ${colors[variant]}`}>{icon}</div>
      </div>
    </div>
  );
};

export const DatabasePerformanceDashboard: React.FC<DatabasePerformanceDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useDatabasePerformance(timeRange);

  if (loading && !data) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-center">
          <div className="animate-spin rounded-full h-16 w-16 border-t-2 border-b-2 border-blue-500 mx-auto mb-4"></div>
          <div className="text-blue-400 animate-pulse font-mono font-bold text-lg">ANALYZING DATABASE METRICS...</div>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="p-6 m-4 bg-red-900/20 border border-red-500 rounded-lg text-red-400">
        <h3 className="font-bold">⚠️ Connection Error</h3>
        <p className="text-sm opacity-80">{error}</p>
        <p className="mt-2 text-xs italic">Pastikan backend Go berjalan di port 8080</p>
      </div>
    );
  }

  if (!data) return null;

  return (
    <div className="relative p-6 space-y-6 bg-gray-900 text-gray-100 min-h-screen">
      {loading && data && (
        <div className="fixed inset-0 bg-gray-900/70 backdrop-blur-sm z-50 flex items-center justify-center">
          <div className="bg-gray-800 rounded-xl p-8 border-2 border-blue-500 shadow-2xl">
            <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-blue-500 mx-auto mb-4"></div>
            <div className="text-blue-400 font-mono font-bold text-center">
              REFRESHING DATA...
            </div>
            <div className="text-gray-500 text-xs text-center mt-2">
              Loading {timeRange.toUpperCase()} data
            </div>
          </div>
        </div>
      )}

      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Database Performance Insights</h1>
          <p className="text-gray-400 text-sm">Update terakhir: {data.lastUpdate || 'Baru saja'}</p>
        </div>
        
        <div className="flex bg-gray-800 p-1 rounded-lg border border-gray-700">
          {(['1h', '6h', '24h', '7d', '30d'] as TimeRange[]).map((range) => (
            <button
              key={range}
              onClick={() => onTimeRangeChange(range)}
              disabled={loading}
              className={`px-4 py-1.5 rounded-md text-sm font-medium transition-all ${
                timeRange === range 
                  ? 'bg-blue-600 text-white shadow-lg' 
                  : 'text-gray-400 hover:text-white hover:bg-gray-700'
              } ${loading ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'}`}
            >
              {loading && timeRange === range ? (
                <span className="flex items-center gap-2">
                  <svg className="animate-spin h-4 w-4" viewBox="0 0 24 24">
                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" fill="none"></circle>
                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  {range.toUpperCase()}
                </span>
              ) : (
                range.toUpperCase()
              )}
            </button>
          ))}
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatsCard 
          title="Avg Query Latency" 
          value={formatMs(data.stats?.avgQueryTime)} 
          change={data.stats?.avgQueryTimeChange} 
          icon="⏱️" variant="info" 
        />
        <StatsCard 
          title="Throughput (QPS)" 
          value={formatNumber(data.stats?.queriesPerSecond)} 
          change={data.stats?.queriesPerSecondChange} 
          icon="⚡" variant="success" 
        />
        <StatsCard 
          title="Active Connections" 
          value={data.stats?.activeConnections || 0} 
          change={data.stats?.activeConnectionsPercent} 
          icon="🔌" variant="warning" 
        />
        <StatsCard 
          title="Slow Queries Detected" 
          value={data.stats?.slowQueries || 0} 
          change={data.stats?.slowQueriesChange} 
          icon="🐢" variant="critical" 
        />
      </div>

      <div className="bg-gray-800 rounded-xl border border-gray-700 overflow-hidden shadow-xl">
        <div className="p-5 border-b border-gray-700 bg-gray-800/50">
          <h3 className="font-bold flex items-center gap-2">
            <span className="w-2 h-2 bg-blue-500 rounded-full animate-pulse"></span>
            Active Database Instances
          </h3>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left">
            <thead className="bg-gray-900/50 text-gray-400 text-xs uppercase tracking-wider">
              <tr>
                <th className="px-6 py-4">Instance Name</th>
                <th className="px-6 py-4">Health Status</th>
                <th className="px-6 py-4 text-right">QPS</th>
                <th className="px-6 py-4 text-right">Avg Latency</th>
                <th className="px-6 py-4 text-center">Resource Load (CPU/MEM)</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-700">
              {(data.instances || []).map((db: DatabaseInstance, idx: number) => (
                <tr key={idx} className="hover:bg-gray-750 transition-colors group">
                  <td className="px-6 py-4 font-semibold text-blue-400 group-hover:text-blue-300">
                    {db.instance}
                    <span className="block text-[10px] text-gray-500 font-normal uppercase">{db.type}</span>
                  </td>
                  <td className="px-6 py-4">
                    <span className={`px-2 py-1 rounded-md text-[10px] font-bold uppercase ${
                      db.status === 'Online' ? 'bg-green-500/10 text-green-400 border border-green-500/20' : 'bg-red-500/10 text-red-400 border border-red-500/20'
                    }`}>
                      ● {db.status}
                    </span>
                  </td>
                  <td className="px-6 py-4 text-right font-mono">{formatNumber(db.queriesPerSec)}</td>
                  <td className="px-6 py-4 text-right font-mono text-yellow-500/80">{formatMs(db.avgQueryTime)}</td>
                  <td className="px-6 py-4">
                    <div className="flex items-center justify-center gap-2 text-xs text-gray-400">
                      <span className={db.cpu > 80 ? 'text-red-400' : ''}>{db.cpu}% CPU</span>
                      <span className="text-gray-600">|</span>
                      <span className={db.memory > 80 ? 'text-red-400' : ''}>{db.memory}% RAM</span>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 pb-10">
        <div className="bg-gray-800 p-5 rounded-xl border border-gray-700 shadow-xl">
          <div className="flex justify-between items-center mb-4">
            <h3 className="font-bold uppercase text-xs tracking-widest text-gray-400">Top Query Patterns</h3>
            <span className="text-[10px] bg-blue-500/10 text-blue-400 px-2 py-0.5 rounded">High Impact</span>
          </div>
          <div className="space-y-3">
            {(data.topQueries || []).map((query: TopQuery, idx: number) => (
              <div key={idx} className="p-4 bg-gray-900/50 rounded-lg border border-gray-700 hover:border-blue-500/50 transition-all">
                <div className="flex justify-between items-start mb-3">
                  <code className="text-[11px] text-blue-300 font-mono leading-relaxed bg-black/30 p-2 rounded block flex-1 mr-4">
                    {query.queryPattern}
                  </code>
                  <span className="text-lg font-black text-gray-800 italic select-none">#{query.rank}</span>
                </div>
                <div className="grid grid-cols-3 gap-2 text-[10px] uppercase font-bold tracking-tighter">
                  <div className="text-gray-500">Executions: <span className="text-gray-200">{formatNumber(query.count)}</span></div>
                  <div className="text-gray-500">Avg Latency: <span className="text-yellow-500">{formatMs(query.avgTime)}</span></div>
                  <div className="text-gray-500">Load Share: <span className="text-blue-400">{formatMs(query.totalTime)}</span></div>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="space-y-6">
          <div className="bg-gray-800 p-5 rounded-xl border border-gray-700">
            <h3 className="font-bold mb-4 text-sm text-gray-300">Cache Performance</h3>
            <div className="space-y-5">
              {[
                { label: 'Hit Rate', key: 'hitRate', color: 'bg-green-500' },
                { label: 'Miss Rate', key: 'missRate', color: 'bg-orange-500' },
                { label: 'Eviction Rate', key: 'evictionRate', color: 'bg-red-500' }
              ].map((item) => {
                const val = (data.cacheMetrics as any)?.[item.key] || 0;
                return (
                  <div key={item.key}>
                    <div className="flex justify-between text-xs mb-2 uppercase font-medium">
                      <span className="text-gray-500">{item.label}</span>
                      <span className="text-gray-200 font-mono">{val.toFixed(1)}%</span>
                    </div>
                    <div className="h-1.5 bg-gray-900 rounded-full overflow-hidden">
                      <div 
                        className={`h-full rounded-full transition-all duration-1000 ${item.color}`} 
                        style={{ width: `${val}%` }} 
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          <div className="bg-gray-800 p-5 rounded-xl border border-gray-700">
            <h3 className="font-bold mb-4 text-sm text-gray-300">Transaction Lock Status</h3>
            <div className="grid grid-cols-3 gap-4">
              <div className="p-4 bg-gray-900 rounded-lg text-center border border-gray-700">
                <p className="text-[9px] text-gray-500 uppercase font-black mb-1">Active Locks</p>
                <p className="text-xl font-bold text-orange-400 font-mono">{data.lockMetrics?.activeLocks || 0}</p>
              </div>
              <div className="p-4 bg-gray-900 rounded-lg text-center border border-gray-700">
                <p className="text-[9px] text-gray-500 uppercase font-black mb-1">Avg Wait</p>
                <p className="text-xl font-bold text-yellow-400 font-mono">{formatMs(data.lockMetrics?.lockWaitTime)}</p>
              </div>
              <div className="p-4 bg-gray-900 rounded-lg text-center border border-gray-700">
                <p className="text-[9px] text-gray-500 uppercase font-black mb-1">Deadlocks (24h)</p>
                <p className="text-xl font-bold text-red-500 font-mono">{data.lockMetrics?.deadlocks24h || 0}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="pb-10">
        <RecentQueriesWidget queries={data.recentQueries || []} />
      </div>
    </div>
  );
};