import React from 'react';
import { TimelineEvent } from '../forensics-types';

interface ForensicTimelineProps {
  timeline: TimelineEvent[];
  caseId: string;
}

export const ForensicTimeline: React.FC<ForensicTimelineProps> = ({ timeline, caseId }) => {
  const getMarkerClass = (type: string) => {
    const typeMap: Record<string, string> = {
      'artifact': 'artifact',
      'network': 'network',
      'file': 'file',
      'registry': 'registry',
      'process': 'artifact',
      'malware': 'artifact',
    };
    return typeMap[type.toLowerCase()] || 'artifact';
  };

  return (
    <div className="table-card">
      <h3>⏰ Forensic Timeline - Case {caseId}</h3>
      <div className="timeline-forensic">
        {timeline.map((event, index) => (
          <div key={index} className="timeline-entry">
            <div className="timeline-time">{event.time}</div>
            <div className={`timeline-marker ${getMarkerClass(event.type)}`}></div>
            <div className="timeline-content">
              <div className="timeline-event">{event.event}</div>
              <div className="timeline-detail">{event.detail}</div>
              <div className="timeline-evidence">Evidence: {event.evidenceRef}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
