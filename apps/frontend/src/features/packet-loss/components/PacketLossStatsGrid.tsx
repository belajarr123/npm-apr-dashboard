import React from 'react';
import { PacketLossStats } from '../types';

interface PacketLossStatsGridProps {
  stats: PacketLossStats;
}

export const PacketLossStatsGrid: React.FC<PacketLossStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const statCards = [
    {
      title: 'PACKET LOSS RATE',
      value: `${stats.packetLossRate}%`,
      icon: '📦',
      change: stats.lossRateChange,
      changeLabel: stats.lossRateChange < 0 ? 'Improvement' : 'Increase',
      bgGradient: 'from-cyan-500/20 to-cyan-600/5',
      borderColor: 'border-cyan-500/30',
      iconBg: 'bg-cyan-500/20',
      valueColor: 'text-cyan-400',
    },
    {
      title: 'PACKETS SENT (1H)',
      value: formatNumber(stats.packetsSent),
      icon: '📤',
      change: stats.packetsSentChange,
      changeLabel: stats.packetsSentChange > 0 ? 'Increase' : 'Decrease',
      bgGradient: 'from-blue-500/20 to-blue-600/5',
      borderColor: 'border-blue-500/30',
      iconBg: 'bg-blue-500/20',
      valueColor: 'text-blue-400',
    },
    {
      title: 'PACKETS LOST (1H)',
      value: formatNumber(stats.packetsLost),
      icon: '❌',
      change: stats.packetsLostChange,
      changeLabel: stats.packetsLostChange < 0 ? 'Decrease' : 'Increase',
      bgGradient: 'from-red-500/20 to-red-600/5',
      borderColor: 'border-red-500/30',
      iconBg: 'bg-red-500/20',
      valueColor: 'text-red-400',
    },
    {
      title: 'NETWORK RELIABILITY',
      value: `${stats.networkReliability}%`,
      icon: '✅',
      change: stats.reliabilityChange,
      changeLabel: stats.reliabilityChange > 0 ? 'Better' : 'Worse',
      bgGradient: 'from-green-500/20 to-green-600/5',
      borderColor: 'border-green-500/30',
      iconBg: 'bg-green-500/20',
      valueColor: 'text-green-400',
    },
  ];

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      {statCards.map((card, index) => (
        <div
          key={index}
          className={`bg-gradient-to-br ${card.bgGradient} backdrop-blur-sm rounded-xl p-6 border ${card.borderColor} hover:shadow-lg hover:shadow-${card.borderColor}/20 transition-all`}
        >
          {/* Header */}
          <div className="flex items-center justify-between mb-4">
            <span className="text-xs font-medium text-gray-400 tracking-wider">
              {card.title}
            </span>
            <div className={`w-8 h-8 rounded-lg ${card.iconBg} flex items-center justify-center text-lg`}>
              {card.icon}
            </div>
          </div>

          {/* Value */}
          <div className={`text-3xl font-bold ${card.valueColor} mb-3`}>
            {card.value}
          </div>

          {/* Change Indicator */}
          <div className="flex items-center gap-2">
            <span className={`text-sm ${
              card.change < 0 ? 'text-green-400' : 'text-red-400'
            }`}>
              {card.change < 0 ? '↘️' : '↗️'} {Math.abs(card.change).toFixed(2)}%
            </span>
            <span className="text-xs text-gray-500">
              {card.changeLabel}
            </span>
          </div>
        </div>
      ))}
    </div>
  );
};