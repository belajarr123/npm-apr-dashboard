import React, { useState } from 'react';

interface QueryDetail {
  timestamp: string;
  sourceIp: string;
  sourcePort: number;
  destIp: string;
  destPort: number;
  databaseType: string;
  duration: number;
  status: string;
  bytesSent: number;
  bytesReceived: number;
  query?: string; // Optional: SQL/NoSQL query text or connection description
}

interface RecentQueriesWidgetProps {
  queries: QueryDetail[];
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
};

const formatTimestamp = (ts: string): string => {
  const date = new Date(ts);
  return date.toLocaleTimeString('en-US', { 
    hour12: false, 
    hour: '2-digit', 
    minute: '2-digit',
    second: '2-digit'
  });
};

const getDurationColor = (duration: number): string => {
  if (duration < 10) return 'text-green-400';
  if (duration < 50) return 'text-yellow-400';
  if (duration < 100) return 'text-orange-400';
  return 'text-red-400';
};

const getStatusBadge = (status: string): JSX.Element => {
  if (status === 'Success') {
    return (
      <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-green-500/10 text-green-400 border border-green-500/20">
        ✓ {status}
      </span>
    );
  }
  return (
    <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-red-500/10 text-red-400 border border-red-500/20">
      ✗ {status}
    </span>
  );
};

const getDbTypeIcon = (dbType: string): string => {
  const icons: Record<string, string> = {
    'MySQL': '🐬',
    'PostgreSQL': '🐘',
    'SQL Server': '💾',
    'MongoDB': '🍃',
    'Redis': '🔴',
  };
  return icons[dbType] || '💿';
};

// NEW: Truncate query text for display
const truncateQuery = (query: string | undefined, maxLength: number = 80): string => {
  if (!query) return 'N/A';
  if (query.length <= maxLength) return query;
  return query.substring(0, maxLength) + '...';
};

// NEW: Component for expandable query detail
const QueryDetailRow: React.FC<{ query: QueryDetail; isExpanded: boolean }> = ({ query, isExpanded }) => {
  if (!isExpanded || !query.query) return null;

  return (
    <tr className="bg-gray-900/70 border-t border-blue-500/20">
      <td colSpan={7} className="px-3 py-4">
        <div className="space-y-3">
          <div className="flex items-start gap-3">
            <span className="text-xs font-bold text-blue-400 uppercase tracking-wider min-w-[100px]">
              Query Detail:
            </span>
            <div className="flex-1 bg-black/40 rounded-lg p-3 border border-gray-700">
              <code className="text-xs text-green-300 font-mono whitespace-pre-wrap break-all">
                {query.query}
              </code>
            </div>
          </div>
          
          <div className="grid grid-cols-4 gap-4 pt-2 border-t border-gray-700/50">
            <div>
              <p className="text-[10px] text-gray-500 uppercase font-bold mb-1">Connection Info</p>
              <p className="text-xs text-gray-300 font-mono">
                {query.sourceIp}:{query.sourcePort} → {query.destIp}:{query.destPort}
              </p>
            </div>
            <div>
              <p className="text-[10px] text-gray-500 uppercase font-bold mb-1">Execution Time</p>
              <p className={`text-xs font-mono font-bold ${getDurationColor(query.duration)}`}>
                {query.duration.toFixed(3)}ms
              </p>
            </div>
            <div>
              <p className="text-[10px] text-gray-500 uppercase font-bold mb-1">Data Sent</p>
              <p className="text-xs text-gray-300 font-mono">{formatBytes(query.bytesSent)}</p>
            </div>
            <div>
              <p className="text-[10px] text-gray-500 uppercase font-bold mb-1">Data Received</p>
              <p className="text-xs text-gray-300 font-mono">{formatBytes(query.bytesReceived)}</p>
            </div>
          </div>
        </div>
      </td>
    </tr>
  );
};

export const RecentQueriesWidget: React.FC<RecentQueriesWidgetProps> = ({ queries }) => {
  const [expandedRows, setExpandedRows] = useState<Set<number>>(new Set());

  const toggleRow = (idx: number) => {
    const newExpanded = new Set(expandedRows);
    if (newExpanded.has(idx)) {
      newExpanded.delete(idx);
    } else {
      newExpanded.add(idx);
    }
    setExpandedRows(newExpanded);
  };

  if (!queries || queries.length === 0) {
    return (
      <div className="bg-gray-800 p-5 rounded-xl border border-gray-700">
        <h3 className="font-bold mb-4 text-sm text-gray-300">Recent Database Queries</h3>
        <div className="text-center py-8 text-gray-500">
          <div className="text-4xl mb-2">📊</div>
          <p>No recent queries</p>
        </div>
      </div>
    );
  }

  return (
    <div className="bg-gray-800 p-5 rounded-xl border border-gray-700 shadow-xl">
      <div className="flex justify-between items-center mb-4">
        <h3 className="font-bold uppercase text-xs tracking-widest text-gray-400 flex items-center gap-2">
          <span className="w-2 h-2 bg-green-500 rounded-full animate-pulse"></span>
          Recent Database Queries
        </h3>
        <span className="text-[10px] bg-blue-500/10 text-blue-400 px-2 py-0.5 rounded">
          Live Feed
        </span>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs">
          <thead className="bg-gray-900/50 text-gray-400 uppercase tracking-wider">
            <tr>
              <th className="px-3 py-3 w-8"></th>
              <th className="px-3 py-3">Time</th>
              <th className="px-3 py-3">Database</th>
              <th className="px-3 py-3">Query Preview</th>
              <th className="px-3 py-3 text-right">Duration</th>
              <th className="px-3 py-3 text-right">Data Transfer</th>
              <th className="px-3 py-3 text-center">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-700">
            {queries.map((query, idx) => (
              <React.Fragment key={idx}>
                <tr 
                  className="hover:bg-gray-750 transition-colors group cursor-pointer"
                  onClick={() => toggleRow(idx)}
                >
                  <td className="px-3 py-3 text-center">
                    <button 
                      className="text-gray-400 hover:text-blue-400 transition-colors focus:outline-none"
                      onClick={(e) => {
                        e.stopPropagation();
                        toggleRow(idx);
                      }}
                    >
                      <svg 
                        className={`w-4 h-4 transition-transform ${expandedRows.has(idx) ? 'rotate-90' : ''}`}
                        fill="none" 
                        stroke="currentColor" 
                        viewBox="0 0 24 24"
                      >
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                      </svg>
                    </button>
                  </td>
                  <td className="px-3 py-3 font-mono text-gray-400 text-[11px]">
                    {formatTimestamp(query.timestamp)}
                  </td>
                  <td className="px-3 py-3">
                    <div className="flex items-center gap-2">
                      <span className="text-lg">{getDbTypeIcon(query.databaseType)}</span>
                      <div>
                        <div className="font-semibold text-blue-400">{query.databaseType}</div>
                        <div className="text-[10px] text-gray-500">
                          {query.destIp}:{query.destPort}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td className="px-3 py-3 max-w-md">
                    <code className="text-[11px] text-gray-300 font-mono bg-gray-900/50 px-2 py-1 rounded block truncate">
                      {truncateQuery(query.query)}
                    </code>
                    {query.query && query.query.length > 80 && (
                      <span className="text-[9px] text-blue-400 mt-1 block">
                        Click to expand full query
                      </span>
                    )}
                  </td>
                  <td className={`px-3 py-3 text-right font-mono font-bold ${getDurationColor(query.duration)}`}>
                    {query.duration.toFixed(2)}ms
                  </td>
                  <td className="px-3 py-3 text-right text-gray-400 font-mono text-[11px]">
                    <div>↑ {formatBytes(query.bytesSent)}</div>
                    <div className="text-gray-600">↓ {formatBytes(query.bytesReceived)}</div>
                  </td>
                  <td className="px-3 py-3 text-center">
                    {getStatusBadge(query.status)}
                  </td>
                </tr>
                <QueryDetailRow query={query} isExpanded={expandedRows.has(idx)} />
              </React.Fragment>
            ))}
          </tbody>
        </table>
      </div>

      {queries.length > 0 && (
        <div className="mt-4 pt-3 border-t border-gray-700 flex justify-between items-center text-[11px]">
          <span className="text-gray-500">
            Showing {queries.length} most recent queries
            {expandedRows.size > 0 && (
              <span className="ml-2 text-blue-400">
                ({expandedRows.size} expanded)
              </span>
            )}
          </span>
          <div className="flex gap-4">
            <span className="text-gray-500">
              Avg Duration: <span className={getDurationColor(
                queries.reduce((sum, q) => sum + q.duration, 0) / queries.length
              )}>
                {(queries.reduce((sum, q) => sum + q.duration, 0) / queries.length).toFixed(2)}ms
              </span>
            </span>
            <span className="text-gray-500">
              Success Rate: <span className="text-green-400">
                {((queries.filter(q => q.status === 'Success').length / queries.length) * 100).toFixed(1)}%
              </span>
            </span>
          </div>
        </div>
      )}
    </div>
  );
};