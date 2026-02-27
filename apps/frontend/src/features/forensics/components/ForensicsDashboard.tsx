import React from 'react';
import { useForensics } from '../hooks/useForensics';
import { TimeRange } from '../forensics-types';
import { ForensicsStatsGrid } from './ForensicsStatsGrid';
import { ActiveInvestigationsTable } from './ActiveInvestigationsTable';
import { EvidenceRepositoryTable } from './EvidenceRepositoryTable';
import { EvidenceTypeChart } from './EvidenceTypeChart';
import { ForensicToolsGrid } from './ForensicToolsGrid';
import { ForensicTimeline } from './ForensicTimeline';
import { ChainOfCustodyTable } from './ChainOfCustodyTable';
import { AnalysisProgressChart } from './AnalysisProgressChart';

interface ForensicsDashboardProps {
  timeRange: TimeRange;
  caseId?: string;
  evidenceId?: string;
  onTimeRangeChange: (range: TimeRange) => void;
  onCaseIdChange?: (caseId: string) => void;
  onEvidenceIdChange?: (evidenceId: string) => void;
}

export const ForensicsDashboard: React.FC<ForensicsDashboardProps> = ({
  timeRange,
  caseId,
  evidenceId,
  onTimeRangeChange,
  onCaseIdChange,
  onEvidenceIdChange,
}) => {
  const { data, loading, error } = useForensics({ timeRange, caseId, evidenceId });

  if (loading) {
    return <div className="loading">Loading forensics data...</div>;
  }

  if (error) {
    return <div className="error">Error: {error.message}</div>;
  }

  if (!data) {
    return <div className="no-data">No data available</div>;
  }

  return (
    <div className="forensics-dashboard">
      <div className="dashboard-header">
        <div className="header-content">
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #aa00ff, #ff0066)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent'
          }}>
            Digital Forensics & Investigation
          </h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
            Evidence collection, analysis, and chain of custody management
          </p>
          <span className="last-update">⏱️ Last Update: {data.lastUpdate}</span>
        </div>
        
        <div className="time-range-selector">
          {(['1h', '6h', '24h', '7d', '30d'] as TimeRange[]).map((range) => (
            <button
              key={range}
              className={`range-btn ${timeRange === range ? 'active' : ''}`}
              onClick={() => onTimeRangeChange(range)}
            >
              {range}
            </button>
          ))}
        </div>
      </div>

      <ForensicsStatsGrid stats={data.stats} />
      
      <ActiveInvestigationsTable 
        investigations={data.activeInvestigations} 
        onCaseSelect={onCaseIdChange}
      />

      <div className="chart-grid">
        <EvidenceRepositoryTable 
          evidence={data.evidenceRepository}
          onEvidenceSelect={onEvidenceIdChange}
        />
        <EvidenceTypeChart distribution={data.evidenceTypeDistribution} />
      </div>

      <ForensicToolsGrid tools={data.forensicTools} />

      <ForensicTimeline 
        timeline={data.timeline} 
        caseId={caseId || (data.activeInvestigations[0]?.caseId || '')}
      />

      <div className="chart-grid">
        <ChainOfCustodyTable 
          records={data.chainOfCustody}
          evidenceId={evidenceId || (data.evidenceRepository[0]?.evidenceId || '')}
        />
        <AnalysisProgressChart progress={data.analysisProgress} />
      </div>
    </div>
  );
};
