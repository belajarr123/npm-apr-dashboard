import React from 'react';
import { InterfacePacketLoss } from '../types';

interface InterfacePacketLossTableProps {
  interfaces: InterfacePacketLoss[];
}

export const InterfacePacketLossTable: React.FC<InterfacePacketLossTableProps> = ({ interfaces }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const getStatusBadge = (status: string) => {
    const statusStyles: Record<string, string> = {
      'Good': 'bg-green-500/20 text-green-400 border-green-500/30',
      'Healthy': 'bg-green-500/20 text-green-400 border-green-500/30',
      'Warning': 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      'Fair': 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      'Critical': 'bg-red-500/20 text-red-400 border-red-500/30',
      'Down': 'bg-gray-500/20 text-gray-400 border-gray-500/30',
    };

    return (
      <span className={`px-3 py-1 rounded-full text-xs font-medium border ${statusStyles[status] || statusStyles['Good']}`}>
        {status}
      </span>
    );
  };

  const getLossRateColor = (rate: number): string => {
    if (rate === 0) return 'text-green-400';
    if (rate < 0.1) return 'text-cyan-400';
    if (rate < 0.5) return 'text-yellow-400';
    if (rate < 1.0) return 'text-orange-400';
    return 'text-red-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl border border-gray-700/50 overflow-hidden">
      {/* Header */}
      <div className="p-4 border-b border-gray-700">
        <h3 className="text-lg font-semibold text-white flex items-center gap-2">
          <span className="text-cyan-500">🔌</span>
          Interface Packet Loss Statistics
        </h3>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead className="bg-gray-900/50">
            <tr>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">
                Interface
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Packets Sent
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Packets Lost
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Loss Rate
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Retransmits
              </th>
              <th className="px-4 py-3 text-right text-xs font-medium text-gray-400 uppercase tracking-wider">
                Out of Order
              </th>
              <th className="px-4 py-3 text-center text-xs font-medium text-gray-400 uppercase tracking-wider">
                Status
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-700">
            {interfaces.length === 0 ? (
              <tr>
                <td colSpan={7} className="px-4 py-8 text-center text-gray-500">
                  No interface data available
                </td>
              </tr>
            ) : (
              interfaces.map((iface, idx) => (
                <tr key={idx} className="hover:bg-gray-700/30 transition-colors">
                  <td className="px-4 py-3">
                    <div className="flex flex-col">
                      <span className="text-sm font-medium text-white">{iface.interface}</span>
                      <span className="text-xs text-gray-500">{iface.label}</span>
                    </div>
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(iface.packetsSent)}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(iface.packetsLost)}
                  </td>
                  <td className="px-4 py-3 text-right">
                    <span className={`text-sm font-semibold ${getLossRateColor(iface.lossRate)}`}>
                      {iface.lossRate.toFixed(2)}%
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(iface.retransmits)}
                  </td>
                  <td className="px-4 py-3 text-right text-sm text-gray-300">
                    {formatNumber(iface.outOfOrder)}
                  </td>
                  <td className="px-4 py-3 text-center">
                    {getStatusBadge(iface.status)}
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