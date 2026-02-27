import React, { useState } from 'react';
import { FlowAnalysisDashboard } from './FlowAnalysisDashboard';
import { TimeRange, FlowFilter } from '../flow-types';
import '../styles/flow-analysis.css';

export const FlowAnalysisPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');
  const [flowFilter, setFlowFilter] = useState<FlowFilter>('all');

  return (
    <div className="flow-analysis-page">
      <FlowAnalysisDashboard 
        timeRange={timeRange}
        flowFilter={flowFilter}
        onTimeRangeChange={setTimeRange}
        onFlowFilterChange={setFlowFilter}
      />
    </div>
  );
};
