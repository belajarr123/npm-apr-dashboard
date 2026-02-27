import React, { useState } from 'react';
import { useThreatIntelligence } from '../hooks/useThreatIntelligence';
import { ThreatCampaign, ThreatFeed, IOC, CVE } from '../threat-intelligence-types';

function formatNumber(num: number): string {
  if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
  if (num >= 1000) return `${(num / 1000).toFixed(0)}K`;
  return num.toString();
}

const StatsCard: React.FC<{
  title: string;
  value: string;
  change: string;
  icon: string;
  variant: 'info' | 'warning' | 'critical' | 'success';
}> = ({ title, value, change, icon, variant }) => {
  const variantColors = {
    info: { bg: 'bg-cyan-500/10', text: 'text-cyan-400', border: 'border-cyan-500/30' },
    warning: { bg: 'bg-orange-500/10', text: 'text-orange-400', border: 'border-orange-500/30' },
    critical: { bg: 'bg-red-500/10', text: 'text-red-400', border: 'border-red-500/30' },
    success: { bg: 'bg-green-500/10', text: 'text-green-400', border: 'border-green-500/30' },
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

const ThreatFeedsTable: React.FC = () => {
  const feeds: ThreatFeed[] = [
    { feedName: 'AlienVault OTX', type: 'Community', status: 'Online', lastUpdate: '2 min ago', iocs: 47234, confidence: 'High' },
    { feedName: 'Abuse.ch', type: 'Malware', status: 'Online', lastUpdate: '5 min ago', iocs: 23567, confidence: 'High' },
    { feedName: 'MISP Threat Sharing', type: 'Community', status: 'Online', lastUpdate: '1 min ago', iocs: 18934, confidence: 'Critical' },
    { feedName: 'Recorded Future', type: 'Commercial', status: 'Online', lastUpdate: '3 min ago', iocs: 12445, confidence: 'Critical' },
    { feedName: 'ThreatConnect', type: 'Commercial', status: 'Online', lastUpdate: '4 min ago', iocs: 9823, confidence: 'High' },
    { feedName: 'VirusTotal', type: 'Malware', status: 'Online', lastUpdate: '1 min ago', iocs: 8712, confidence: 'High' },
    { feedName: 'Spamhaus', type: 'IP Reputation', status: 'Online', lastUpdate: '6 min ago', iocs: 6234, confidence: 'Medium' },
  ];

  const getConfidenceColor = (confidence: string) => {
    if (confidence === 'Critical') return 'bg-red-500/20 text-red-400';
    if (confidence === 'High') return 'bg-orange-500/20 text-orange-400';
    return 'bg-yellow-500/20 text-yellow-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-cyan-500">📡</span> Active Threat Intelligence Feeds
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">Feed Name</th>
              <th className="text-left py-3 px-2">Type</th>
              <th className="text-left py-3 px-2">Status</th>
              <th className="text-left py-3 px-2">Last Update</th>
              <th className="text-right py-3 px-2">IOCs</th>
              <th className="text-left py-3 px-2">Confidence</th>
            </tr>
          </thead>
          <tbody>
            {feeds.map((feed, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2 text-gray-200 font-medium">{feed.feedName}</td>
                <td className="py-2 px-2 text-gray-400">{feed.type}</td>
                <td className="py-2 px-2">
                  <span className="text-green-400 font-semibold">{feed.status}</span>
                </td>
                <td className="py-2 px-2 text-gray-400 text-xs">{feed.lastUpdate}</td>
                <td className="py-2 px-2 text-right text-cyan-400">{formatNumber(feed.iocs)}</td>
                <td className="py-2 px-2">
                  <span className={`px-2 py-1 rounded-full text-xs font-semibold ${getConfidenceColor(feed.confidence)}`}>
                    {feed.confidence}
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

const IOCsTable: React.FC = () => {
  const [filter, setFilter] = useState<string>('all');

  const iocs: IOC[] = [
    { indicator: '185.220.101.45', type: 'IP Address', threat: 'Cobalt Strike C2', confidence: 98, firstSeen: '2026-01-20', lastSeen: '2026-01-23', source: 'MISP' },
    { indicator: 'malicious-domain.xyz', type: 'Domain', threat: 'Phishing Campaign', confidence: 96, firstSeen: '2026-01-22', lastSeen: '2026-01-23', source: 'AlienVault' },
    { indicator: 'd41d8cd98f00b204e9800998ecf8427e', type: 'MD5 Hash', threat: 'Emotet Malware', confidence: 99, firstSeen: '2026-01-21', lastSeen: '2026-01-23', source: 'VirusTotal' },
    { indicator: '61.177.172.140', type: 'IP Address', threat: 'SSH Brute Force', confidence: 92, firstSeen: '2026-01-19', lastSeen: '2026-01-23', source: 'Abuse.ch' },
    { indicator: 'http://evil-site.com/payload.exe', type: 'URL', threat: 'Malware Distribution', confidence: 97, firstSeen: '2026-01-23', lastSeen: '2026-01-23', source: 'Recorded Future' },
    { indicator: 'suspicious-cdn.net', type: 'Domain', threat: 'Cryptomining', confidence: 89, firstSeen: '2026-01-22', lastSeen: '2026-01-23', source: 'ThreatConnect' },
  ];

  const getTypeClass = (type: string) => {
    if (type.includes('IP')) return 'ip';
    if (type.includes('Domain')) return 'domain';
    if (type.includes('Hash')) return 'hash';
    if (type.includes('URL')) return 'url';
    return 'all';
  };

  const filteredIOCs = filter === 'all' ? iocs : iocs.filter(ioc => getTypeClass(ioc.type) === filter);

  const getConfidenceColor = (confidence: number) => {
    if (confidence >= 95) return 'bg-red-500/20 text-red-400';
    if (confidence >= 90) return 'bg-orange-500/20 text-orange-400';
    return 'bg-yellow-500/20 text-yellow-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-pink-500">🎯</span> Recent High-Confidence Indicators of Compromise
      </h3>
      
      <div className="flex gap-2 mb-4 flex-wrap">
        {['all', 'ip', 'domain', 'hash', 'url'].map((f) => (
          <button
            key={f}
            onClick={() => setFilter(f)}
            className={`px-4 py-2 rounded-md text-xs font-medium transition-all ${
              filter === f
                ? 'bg-cyan-500 text-white'
                : 'bg-gray-700 text-gray-400 hover:bg-gray-600'
            }`}
          >
            {f === 'all' ? 'All IOCs' : f === 'ip' ? 'IP Addresses' : f === 'domain' ? 'Domains' : f === 'hash' ? 'File Hashes' : 'URLs'}
          </button>
        ))}
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">Indicator</th>
              <th className="text-left py-3 px-2">Type</th>
              <th className="text-left py-3 px-2">Threat</th>
              <th className="text-left py-3 px-2">Confidence</th>
              <th className="text-left py-3 px-2">First Seen</th>
              <th className="text-left py-3 px-2">Last Seen</th>
              <th className="text-left py-3 px-2">Source</th>
            </tr>
          </thead>
          <tbody>
            {filteredIOCs.map((ioc, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2">
                  <code className="text-cyan-400 text-xs">{ioc.indicator}</code>
                </td>
                <td className="py-2 px-2 text-gray-300">{ioc.type}</td>
                <td className="py-2 px-2 text-gray-300">{ioc.threat}</td>
                <td className="py-2 px-2">
                  <span className={`px-2 py-1 rounded-full text-xs font-semibold ${getConfidenceColor(ioc.confidence)}`}>
                    {ioc.confidence}%
                  </span>
                </td>
                <td className="py-2 px-2 text-gray-400 text-xs">{ioc.firstSeen}</td>
                <td className="py-2 px-2 text-gray-400 text-xs">{ioc.lastSeen}</td>
                <td className="py-2 px-2 text-gray-400">{ioc.source}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

const CampaignsGrid: React.FC<{ campaigns: ThreatCampaign[] }> = ({ campaigns }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-purple-500">⚔️</span> Active Threat Campaigns
    </h3>
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      {campaigns.map((campaign, idx) => {
        const severityColors = {
          critical: 'border-red-500',
          high: 'border-orange-500',
          medium: 'border-yellow-500',
          low: 'border-green-500',
        };
        const borderColor = severityColors[campaign.severity.toLowerCase() as keyof typeof severityColors] || 'border-gray-500';

        return (
          <div
            key={idx}
            className={`bg-gray-900/50 rounded-lg p-5 border-l-4 ${borderColor} hover:transform hover:-translate-y-1 transition-all`}
          >
            <div className="flex justify-between items-start mb-3">
              <span className="text-xs font-semibold text-orange-400">
                {campaign.severity === 'critical' ? '🔴' : campaign.severity === 'high' ? '🟠' : '🟡'} {campaign.severity.toUpperCase()}
              </span>
              <span className="text-xs text-gray-500">{campaign.date}</span>
            </div>
            
            <h4 className="text-lg font-bold text-cyan-400 mb-2">{campaign.title}</h4>
            <p className="text-sm text-gray-300 mb-3 line-clamp-2">{campaign.description}</p>
            
            <div className="flex gap-2 flex-wrap mb-3">
              {campaign.tags.map((tag, tidx) => (
                <span key={tidx} className="bg-cyan-500/10 border border-cyan-500/30 text-cyan-400 px-2 py-1 rounded-full text-xs">
                  {tag}
                </span>
              ))}
            </div>
            
            <div className="flex justify-between pt-3 border-t border-gray-700">
              <div className="text-center">
                <div className="text-xs text-gray-500">IOCs</div>
                <div className="text-sm font-bold text-cyan-400">{campaign.iocs}</div>
              </div>
              <div className="text-center">
                <div className="text-xs text-gray-500">Victims</div>
                <div className="text-sm font-bold text-cyan-400">{campaign.victims}</div>
              </div>
              <div className="text-center">
                <div className="text-xs text-gray-500">Confidence</div>
                <div className="text-sm font-bold text-cyan-400">{campaign.confidence}%</div>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  </div>
);

const CVEsTable: React.FC = () => {
  const cves: CVE[] = [
    { cveId: 'CVE-2024-1234', published: '2026-01-22', cvssScore: 9.8, affectedProduct: 'Apache Log4j 2.x', exploitAvailable: 'Yes - Public', status: 'Monitoring' },
    { cveId: 'CVE-2024-5678', published: '2026-01-20', cvssScore: 9.1, affectedProduct: 'Microsoft Exchange Server', exploitAvailable: 'Yes - PoC', status: 'Patched' },
    { cveId: 'CVE-2024-9012', published: '2026-01-19', cvssScore: 8.6, affectedProduct: 'Cisco IOS', exploitAvailable: 'No', status: 'Assessing' },
    { cveId: 'CVE-2024-3456', published: '2026-01-18', cvssScore: 8.2, affectedProduct: 'VMware vCenter', exploitAvailable: 'Yes - Private', status: 'Patched' },
  ];

  const getCVSSColor = (score: number) => {
    if (score >= 9.0) return 'bg-red-500/20 text-red-400';
    if (score >= 7.0) return 'bg-orange-500/20 text-orange-400';
    return 'bg-yellow-500/20 text-yellow-400';
  };

  const getStatusColor = (status: string) => {
    if (status === 'Patched') return 'text-green-400';
    if (status === 'Monitoring') return 'text-cyan-400';
    return 'text-orange-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-red-500">🔒</span> Recent Critical Vulnerabilities (CVEs)
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">CVE ID</th>
              <th className="text-left py-3 px-2">Published</th>
              <th className="text-left py-3 px-2">CVSS Score</th>
              <th className="text-left py-3 px-2">Affected Product</th>
              <th className="text-left py-3 px-2">Exploit Available</th>
              <th className="text-left py-3 px-2">Status</th>
            </tr>
          </thead>
          <tbody>
            {cves.map((cve, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2 text-cyan-400 font-bold">{cve.cveId}</td>
                <td className="py-2 px-2 text-gray-400 text-xs">{cve.published}</td>
                <td className="py-2 px-2">
                  <span className={`px-2 py-1 rounded-full text-xs font-semibold ${getCVSSColor(cve.cvssScore)}`}>
                    {cve.cvssScore}
                  </span>
                </td>
                <td className="py-2 px-2 text-gray-300">{cve.affectedProduct}</td>
                <td className="py-2 px-2 text-gray-400">{cve.exploitAvailable}</td>
                <td className="py-2 px-2">
                  <span className={`font-semibold ${getStatusColor(cve.status)}`}>{cve.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export const ThreatIntelligenceDashboard: React.FC = () => {
  const { data, loading, error } = useThreatIntelligence();

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading threat intelligence data...</div>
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
      <div>
        <h1 className="text-2xl font-bold mb-2" style={{
          background: 'linear-gradient(135deg, #aa00ff, #00ffff)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent',
        }}>
          Threat Intelligence Hub
        </h1>
        <p className="text-gray-400 mb-2">
          Comprehensive threat intelligence aggregation and analysis
        </p>
        <div className="flex items-center gap-2 text-sm text-cyan-400">
          <span>⏱️ Last Update:</span>
          <span>{data.lastUpdate}</span>
        </div>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatsCard
          title="IOC Database"
          value={formatNumber(data.stats.iocCount)}
          change={`+${formatNumber(data.stats.iocToday)} indicators today`}
          icon="🎯"
          variant="info"
        />
        <StatsCard
          title="Active Feeds"
          value={data.stats.activeFeeds.toString()}
          change="All feeds operational"
          icon="📡"
          variant="warning"
        />
        <StatsCard
          title="High Confidence IOCs"
          value={formatNumber(data.stats.highConfidence)}
          change={`+${data.stats.highConfidenceToday} in last 24h`}
          icon="⚠️"
          variant="critical"
        />
        <StatsCard
          title="Matched IOCs"
          value="847"
          change="Detected in network"
          icon="✅"
          variant="success"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ThreatFeedsTable />
        <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <span className="text-green-500">📊</span> IOC Types Distribution
          </h3>
          <div className="h-64 flex items-center justify-center text-gray-400">
            Chart placeholder - Integrate with chart library
          </div>
        </div>
      </div>

      <IOCsTable />

      <CampaignsGrid campaigns={data.campaigns} />

      <CVEsTable />
    </div>
  );
};
