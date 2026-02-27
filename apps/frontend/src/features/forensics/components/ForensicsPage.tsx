import React, { useState } from 'react';
import { ForensicsDashboard } from './ForensicsDashboard';
import { TimeRange } from '../forensics-types';

export const ForensicsPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');
  const [caseId, setCaseId] = useState<string>('');
  const [evidenceId, setEvidenceId] = useState<string>('');

  return (
    <div className="forensics-page">
      <ForensicsDashboard 
        timeRange={timeRange}
        caseId={caseId}
        evidenceId={evidenceId}
        onTimeRangeChange={setTimeRange}
        onCaseIdChange={setCaseId}
        onEvidenceIdChange={setEvidenceId}
      />
    </div>
  );
};
