import React from 'react';
import { PacketLossStats, LossDistribution } from '../types';

interface PacketStatsCardsProps {
  stats: PacketLossStats;
  distribution: LossDistribution[];
}

export const PacketStatsCards: React.FC<PacketStatsCardsProps> = ({ stats: _stats, distribution }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const delivered = distribution.find(d => d.category === 'Delivered Successfully');
  const lost = distribution.find(d => d.category === 'Lost Packets');
  const retrans = distribution.find(d => d.category === 'Retransmitted');
  const outOrder = distribution.find(d => d.category === 'Out of Order');

  const statsData = [
    {
      icon: '✅',
      label: 'Delivered Successfully',
      count: delivered?.count ?? 0,
      percent: delivered?.percent ?? 0,
      bgColor: 'bg-green-500/10',
      borderColor: 'border-green-500/30',
      iconBg: 'bg-green-500/20',
      textColor: 'text-green-400',
    },
    {
      icon: '❌',
      label: 'Lost Packets',
      count: lost?.count ?? 0,
      percent: lost?.percent ?? 0,
      bgColor: 'bg-red-500/10',
      borderColor: 'border-red-500/30',
      iconBg: 'bg-red-500/20',
      textColor: 'text-red-400',
    },
    {
      icon: '🔄',
      label: 'Retransmitted',
      count: retrans?.count ?? 0,
      percent: retrans?.percent ?? 0,
      bgColor: 'bg-blue-500/10',
      borderColor: 'border-blue-500/30',
      iconBg: 'bg-blue-500/20',
      textColor: 'text-blue-400',
    },
    {
      icon: '⏱️',
      label: 'Out of Order',
      count: outOrder?.count ?? 0,
      percent: outOrder?.percent ?? 0,
      bgColor: 'bg-purple-500/10',
      borderColor: 'border-purple-500/30',
      iconBg: 'bg-purple-500/20',
      textColor: 'text-purple-400',
    },
  ];

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-green-500">📦</span>
        Packet Statistics (Last Hour)
      </h3>
      
      <div className="grid grid-cols-2 gap-4">
        {statsData.map((stat, index) => (
          <div
            key={index}
            className={`${stat.bgColor} border ${stat.borderColor} rounded-lg p-4 hover:shadow-lg transition-all`}
          >
            <div className="flex items-start gap-3">
              {/* Icon */}
              <div className={`${stat.iconBg} w-12 h-12 rounded-lg flex items-center justify-center text-2xl flex-shrink-0`}>
                {stat.icon}
              </div>
              
              {/* Content */}
              <div className="flex-1 min-w-0">
                <div className="text-sm text-gray-400 mb-1">
                  {stat.label}
                </div>
                <div className={`text-2xl font-bold ${stat.textColor} mb-1`}>
                  {formatNumber(stat.count)}
                </div>
                <div className="text-xs text-gray-500">
                  {(stat.percent ?? 0).toFixed(2)}%
                </div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};