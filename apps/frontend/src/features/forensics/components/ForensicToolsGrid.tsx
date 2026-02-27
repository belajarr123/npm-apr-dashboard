import React from 'react';
import { ForensicTool } from '../forensics-types';

interface ForensicToolsGridProps {
  tools: ForensicTool[];
}

export const ForensicToolsGrid: React.FC<ForensicToolsGridProps> = ({ tools }) => {
  return (
    <div className="table-card">
      <h3>🛠️ Forensic Analysis Tools</h3>
      <div className="tools-grid">
        {tools.map((tool) => (
          <div key={tool.name} className="tool-card">
            <div className="tool-icon">{tool.icon}</div>
            <div className="tool-name">{tool.name}</div>
            <div className="tool-desc">{tool.description}</div>
            <div className="tool-status">
              <span className={`tool-badge ${tool.status}`}>
                {tool.status === 'active' 
                  ? `Active: ${tool.activeTasks} task${tool.activeTasks !== 1 ? 's' : ''}`
                  : 'Idle'
                }
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
