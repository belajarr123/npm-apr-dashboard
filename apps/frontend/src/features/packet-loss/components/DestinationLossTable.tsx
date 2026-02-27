import React from 'react';
import { DestinationLoss } from '../types';

interface DestinationLossTableProps {
  destinations: DestinationLoss[];
}

export const DestinationLossTable: React.FC<DestinationLossTableProps> = ({ destinations }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const getLossRateColor = (rate: number): string => {
    if (rate < 0.1) return 'text-green-400';
    if (rate < 0.5) return 'text-yellow-400';
    if (rate < 1.0) return 'text-orange-400';
    return 'text-red-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl border border-gray-700/50 overflow-hidden">
      {/* Header */}
      <div className="p-4 border-b border-gray-700">
        <h3 className="text-lg font-semibold text-white flex items-center gap-2">
          <span className="text-red-500">🎯</span>
          Top Destinations by Packet Loss
        </h3>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead className="bg-gray-900/50">
            <tr>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">
                Destination
              </th>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">
                Type
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Packets Sent
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Lost
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Loss Rate
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-700">
            {destinations.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-4 py-8 text-center text-gray-500">
                  No destination data available
                </td>
              </tr>
            ) : (
              destinations.map((dest, idx) => (
                <tr key={idx} className="hover:bg-gray-700/30 transition-colors">
                  <td className="px-4 py-3">
                    <code className="text-sm text-cyan-400 bg-cyan-500/10 px-2 py-1 rounded">
                      {dest.destination}
                    </code>
                  </td>
                  <td className="px-4 py-3 text-sm text-gray-300">
                    {dest.type}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(dest.packetsSent)}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(dest.packetsLost)}
                  </td>
                  <td className="px-4 py-3 text-right">
                    <span className={`text-sm font-semibold ${getLossRateColor(dest.lossRate)}`}>
                      {dest.lossRate.toFixed(2)}%
                    </span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};