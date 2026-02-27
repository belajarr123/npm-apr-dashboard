import React from 'react';
import { usePacketLoss } from '../hooks/usePacketLoss';
import { PacketLossStatsGrid } from './PacketLossStatsGrid';
import { PacketLossChart } from './PacketLossChart';
import { PacketStatsCards } from './PacketStatsCards';
import { InterfacePacketLossTable } from './InterfacePacketLossTable';
import { LossEventsTimeline } from './LossEventsTimeline';
import { DestinationLossTable } from './DestinationLossTable';
import { LossTimeChart } from './LossTimeChart';
import { QualityMetricsGrid } from './QualityMetricsGrid';
import { TimeRange } from '../types';

interface PacketLossDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

export const PacketLossDashboard: React.FC<PacketLossDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = usePacketLoss({ timeRange });

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading packet loss data...</div>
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
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold text-orange-500 mb-2">
            Packet Loss Analysis & Monitoring
          </h1>
          <p className="text-gray-400 mb-2">
            Real-time packet loss detection and network reliability monitoring
          </p>
          <div className="flex items-center gap-2 text-sm text-cyan-400">
            <span>⏱️ Last Update:</span>
            <span>{data.lastUpdate}</span>
          </div>
        </div>
        
        {/* Time Range Selector */}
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

      {/* Stats Grid */}
      <PacketLossStatsGrid stats={data.stats} />

      {/* Main Chart */}
      <PacketLossChart timeline={data.timeline} />

      {/* Packet Stats and Distribution */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <PacketStatsCards stats={data.stats} distribution={data.lossDistribution} />
        
        {/* Loss Distribution Chart */}
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-pink-500">📊</span>
            Loss Distribution
          </h3>
          <div className="space-y-4">
            {data.lossDistribution.map((item, idx) => (
              <div key={idx} className="space-y-2">
                <div className="flex justify-between text-sm">
                  <span className="text-gray-300">{item.category}</span>
                  <span className="text-cyan-400 font-medium">{item.percent}%</span>
                </div>
                <div className="h-2 bg-gray-700 rounded-full overflow-hidden">
                  <div
                    className={`h-full rounded-full transition-all ${
                      idx === 0 ? 'bg-cyan-500' :
                      idx === 1 ? 'bg-green-500' :
                      idx === 2 ? 'bg-yellow-500' :
                      'bg-orange-500'
                    }`}
                    style={{ width: `${item.percent}%` }}
                  />
                </div>
                <div className="text-xs text-gray-500">
                  {item.count.toLocaleString()} packets
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Interface Statistics Table */}
      <InterfacePacketLossTable interfaces={data.interfaces} />

      {/* Recent Events Timeline */}
      <LossEventsTimeline events={data.recentEvents} />

      {/* Destinations and Time Pattern */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <DestinationLossTable destinations={data.topDestinations} />
        <LossTimeChart hourlyPattern={data.hourlyPattern} />
      </div>

      {/* Quality Metrics */}
      <QualityMetricsGrid metrics={data.qualityMetrics} />
    </div>
  );
};