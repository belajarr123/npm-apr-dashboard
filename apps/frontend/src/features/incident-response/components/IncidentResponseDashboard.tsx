import React from 'react';
import { useIncidentResponse } from '../hooks/useIncidentResponse';
import {
  WorkflowPhase,
  ActivePlaybook,
  QuickAction,
  PlaybookLibrary,
  CommunicationLog,
  EscalationLevel,
} from '../incident-response-types';

function formatNumber(num: number): string {
  return num.toLocaleString();
}

const StatsCard: React.FC<{
  title: string;
  value: string;
  change: string;
  icon: string;
  variant: 'info' | 'success' | 'warning' | 'critical';
}> = ({ title, value, change, icon, variant }) => {
  const variantColors = {
    info: { bg: 'bg-cyan-500/10', text: 'text-cyan-400', border: 'border-cyan-500/30' },
    success: { bg: 'bg-green-500/10', text: 'text-green-400', border: 'border-green-500/30' },
    warning: { bg: 'bg-orange-500/10', text: 'text-orange-400', border: 'border-orange-500/30' },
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

const WorkflowPhases: React.FC<{ phases: WorkflowPhase[] }> = ({ phases }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-cyan-500">🔄</span> NIST Incident Response Lifecycle
    </h3>
    <div className="flex items-center gap-4 overflow-x-auto pb-4">
      {phases.map((phase, index) => (
        <React.Fragment key={phase.number}>
          <div
            className={`flex-shrink-0 rounded-lg p-4 border-2 min-w-[200px] transition-all ${
              phase.isActive
                ? 'border-cyan-500 bg-cyan-500/10'
                : 'border-gray-700 bg-gray-900/50'
            }`}
          >
            <div className="flex items-center gap-2 mb-2">
              <div
                className={`w-8 h-8 rounded-full flex items-center justify-center font-bold ${
                  phase.isActive ? 'bg-cyan-500 text-white' : 'bg-gray-700 text-gray-400'
                }`}
              >
                {phase.number}
              </div>
              <div className="text-sm font-semibold text-white">{phase.title}</div>
            </div>
            <div className="text-xs text-gray-400 mb-2">{phase.description}</div>
            <div className="text-xs">
              <span className="text-cyan-400">{phase.status}</span>
              {phase.activeCases > 0 && (
                <span className="ml-2 text-orange-400">• {phase.activeCases} cases</span>
              )}
            </div>
          </div>
          {index < phases.length - 1 && (
            <div className="text-2xl text-gray-600 flex-shrink-0">→</div>
          )}
        </React.Fragment>
      ))}
    </div>
  </div>
);

const ActivePlaybooksTable: React.FC<{ playbooks: ActivePlaybook[] }> = ({ playbooks }) => {
  const getPhaseBadgeColor = (phase: string) => {
    const phaseColors: { [key: string]: string } = {
      detection: 'bg-cyan-500/20 text-cyan-400',
      analysis: 'bg-blue-500/20 text-blue-400',
      containment: 'bg-orange-500/20 text-orange-400',
      eradication: 'bg-red-500/20 text-red-400',
      recovery: 'bg-green-500/20 text-green-400',
    };
    return phaseColors[phase.toLowerCase()] || 'bg-gray-500/20 text-gray-400';
  };

  return (
    <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
      <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
        <span className="text-purple-500">📖</span> Active Response Playbooks
      </h3>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-gray-400 border-b border-gray-700">
              <th className="text-left py-3 px-2">Playbook</th>
              <th className="text-left py-3 px-2">Incident</th>
              <th className="text-left py-3 px-2">Phase</th>
              <th className="text-left py-3 px-2 w-1/4">Progress</th>
              <th className="text-left py-3 px-2">Assigned To</th>
              <th className="text-left py-3 px-2">Time Elapsed</th>
            </tr>
          </thead>
          <tbody>
            {playbooks.map((playbook, idx) => (
              <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
                <td className="py-2 px-2 text-gray-200 font-medium">{playbook.playbookName}</td>
                <td className="py-2 px-2 text-cyan-400">{playbook.incidentId}</td>
                <td className="py-2 px-2">
                  <span className={`px-2 py-1 rounded-full text-xs font-semibold ${getPhaseBadgeColor(playbook.phase)}`}>
                    {playbook.phase}
                  </span>
                </td>
                <td className="py-2 px-2">
                  <div className="flex items-center gap-2">
                    <div className="flex-1 h-2 bg-gray-700/30 rounded-full overflow-hidden">
                      <div
                        className="h-full bg-cyan-500 rounded-full transition-all duration-500"
                        style={{ width: `${playbook.progress}%` }}
                      />
                    </div>
                    <span className="text-cyan-400 text-xs min-w-[80px]">
                      {playbook.progress.toFixed(0)}% ({playbook.stepsComplete}/{playbook.totalSteps})
                    </span>
                  </div>
                </td>
                <td className="py-2 px-2 text-gray-300">{playbook.assignedTo}</td>
                <td className="py-2 px-2 text-gray-400 text-xs">{playbook.timeElapsed}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

const QuickActionsGrid: React.FC<{ actions: QuickAction[] }> = ({ actions }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-yellow-500">⚡</span> Quick Response Actions
    </h3>
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {actions.map((action, idx) => (
        <div
          key={idx}
          className="bg-gray-900/50 rounded-lg p-4 border border-cyan-500/20 hover:border-cyan-500/50 transition-all cursor-pointer"
        >
          <div className="text-3xl mb-2">{action.icon}</div>
          <div className="text-sm font-semibold text-white mb-1">{action.title}</div>
          <div className="text-xs text-gray-400 mb-3">{action.description}</div>
          <button className="w-full bg-cyan-500 hover:bg-cyan-600 text-white text-xs py-1 px-3 rounded-md transition-colors">
            Execute
          </button>
        </div>
      ))}
    </div>
  </div>
);

const PlaybookLibraryTable: React.FC<{ library: PlaybookLibrary[] }> = ({ library }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-pink-500">📚</span> Playbook Library
    </h3>
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="text-gray-400 border-b border-gray-700">
            <th className="text-left py-3 px-2">Playbook Name</th>
            <th className="text-left py-3 px-2">Category</th>
            <th className="text-right py-3 px-2">Usage Count</th>
            <th className="text-left py-3 px-2">Last Used</th>
          </tr>
        </thead>
        <tbody>
          {library.map((item, idx) => (
            <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
              <td className="py-2 px-2 text-gray-200 font-medium">{item.name}</td>
              <td className="py-2 px-2 text-cyan-400">{item.category}</td>
              <td className="py-2 px-2 text-right text-orange-400">{item.usageCount} times</td>
              <td className="py-2 px-2 text-gray-400 text-xs">{item.lastUsed}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  </div>
);

const CommunicationLogCard: React.FC<{ logs: CommunicationLog[] }> = ({ logs }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-green-500">📞</span> Communication Log
    </h3>
    <div className="space-y-3 max-h-[400px] overflow-y-auto">
      {logs.map((log, idx) => (
        <div key={idx} className="flex gap-3 p-3 bg-gray-900/50 rounded-lg">
          <div className="text-xs text-gray-500 min-w-[50px]">{log.time}</div>
          <div className="flex-1">
            <div className="text-sm font-semibold text-cyan-400 mb-1">{log.user}</div>
            <div className="text-sm text-gray-300">{log.message}</div>
          </div>
        </div>
      ))}
    </div>
  </div>
);

const EscalationMatrixTable: React.FC<{ matrix: EscalationLevel[] }> = ({ matrix }) => (
  <div className="bg-gray-800/50 backdrop-blur-sm rounded-xl p-6 border border-gray-700/50">
    <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
      <span className="text-red-500">⬆️</span> Escalation Matrix
    </h3>
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="text-gray-400 border-b border-gray-700">
            <th className="text-left py-3 px-2">Level</th>
            <th className="text-left py-3 px-2">Severity</th>
            <th className="text-left py-3 px-2">Notify</th>
            <th className="text-left py-3 px-2">Timeframe</th>
          </tr>
        </thead>
        <tbody>
          {matrix.map((level, idx) => (
            <tr key={idx} className="border-b border-gray-700/50 hover:bg-gray-700/30 transition-colors">
              <td className="py-2 px-2 text-gray-200 font-medium">{level.level}</td>
              <td className="py-2 px-2">
                <span className={`px-2 py-1 rounded-full text-xs font-semibold ${
                  level.severity === 'Critical' ? 'bg-red-500/20 text-red-400' :
                  level.severity === 'High' ? 'bg-orange-500/20 text-orange-400' :
                  'bg-yellow-500/20 text-yellow-400'
                }`}>
                  {level.severity}
                </span>
              </td>
              <td className="py-2 px-2 text-cyan-400">{level.notify}</td>
              <td className="py-2 px-2 text-gray-400">{level.timeframe}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  </div>
);

export const IncidentResponseDashboard: React.FC = () => {
  const { data, loading, error } = useIncidentResponse();

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <div className="text-gray-400">Loading incident response data...</div>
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
        <h1
          className="text-2xl font-bold mb-2"
          style={{
            background: 'linear-gradient(135deg, #ff6600, #aa00ff)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}
        >
          Incident Response Management
        </h1>
        <p className="text-gray-400 mb-2">
          Structured incident response workflows and playbook execution
        </p>
        <div className="flex items-center gap-2 text-sm text-cyan-400">
          <span>⏱️ Last Update:</span>
          <span>{data.lastUpdate}</span>
        </div>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatsCard
          title="Active Playbooks"
          value={formatNumber(data.stats.activePlaybooks)}
          change={`${data.stats.runningPlaybooks} running now`}
          icon="📖"
          variant="info"
        />
        <StatsCard
          title="Response Success Rate"
          value={`${data.stats.successRate.toFixed(1)}%`}
          change={`+${data.stats.successRateChange.toFixed(1)}% this month`}
          icon="✅"
          variant="success"
        />
        <StatsCard
          title="Avg Containment Time"
          value={data.stats.avgContainmentTime}
          change={`${data.stats.containmentImprovement} improvement`}
          icon="⏱️"
          variant="warning"
        />
        <StatsCard
          title="Escalated Cases"
          value={formatNumber(data.stats.escalatedCases)}
          change="Requires attention"
          icon="⬆️"
          variant="critical"
        />
      </div>

      <WorkflowPhases phases={data.workflowPhases} />

      <ActivePlaybooksTable playbooks={data.activePlaybooks} />

      <QuickActionsGrid actions={data.quickActions} />

      <PlaybookLibraryTable library={data.playbookLibrary} />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <CommunicationLogCard logs={data.communicationLog} />
        <EscalationMatrixTable matrix={data.escalationMatrix} />
      </div>
    </div>
  );
};
