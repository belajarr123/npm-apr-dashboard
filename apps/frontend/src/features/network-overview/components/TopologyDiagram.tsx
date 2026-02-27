import React from 'react';
import { TopologyHealth, TopologyNode, NodeStatus } from '../types';

interface TopologyDiagramProps {
  topology: TopologyHealth;
}

type NodeType = 'gateway' | 'core' | 'dist' | 'access';

interface TopologyNodeProps {
  node: TopologyNode;
  nodeType: NodeType;
}

const TopologyNodeComponent: React.FC<TopologyNodeProps> = ({ node, nodeType }) => {
  const getStatusClass = (status: NodeStatus): string => {
    switch (status) {
      case 'online':   return 'online';
      case 'degraded': return 'warning';
      case 'offline':  return 'offline';
      default:         return 'online';
    }
  };

  const getStatusText = (status: NodeStatus): string => {
    switch (status) {
      case 'online':   return 'Online';
      case 'degraded': return 'Degraded';
      case 'offline':  return 'Offline';
      default:         return 'Unknown';
    }
  };

  // FIX: Cek nilai > 0, bukan hanya !== undefined.
  // TypeScript: nilai 0 lolos cek !== undefined tapi tidak boleh ditampilkan.
  const getNodeStatusLabel = (): string => {
    if (typeof node.ports === 'number' && node.ports > 0) {
      return `${node.ports} Ports`;
    }
    if (typeof node.clients === 'number' && node.clients > 0) {
      return `${node.clients} Clients`;
    }
    if (typeof node.devices === 'number' && node.devices > 0) {
      return `${node.devices} Devices`;
    }
    return getStatusText(node.status);
  };

  return (
    <div className={`topo-node ${nodeType}`}>
      <div className="node-icon">{node.icon}</div>
      <div className="node-label">{node.name}</div>
      <div className={`node-status ${getStatusClass(node.status)}`}>
        {getNodeStatusLabel()}
      </div>
    </div>
  );
};

export const TopologyDiagram: React.FC<TopologyDiagramProps> = ({ topology }) => {
  return (
    <div className="table-card">
      <h3>🗺️ Network Topology</h3>
      <div className="topology-container">

        <div className="topology-layer">
          <div className="layer-title">Internet Gateway</div>
          <div className="topology-nodes">
            {topology.gateway.map((node, idx) => (
              <TopologyNodeComponent key={idx} node={node} nodeType="gateway" />
            ))}
          </div>
        </div>

        <div className="topology-connector">↓</div>

        <div className="topology-layer">
          <div className="layer-title">Core Network</div>
          <div className="topology-nodes">
            {topology.core.map((node, idx) => (
              <TopologyNodeComponent key={idx} node={node} nodeType="core" />
            ))}
          </div>
        </div>

        <div className="topology-connector">↓</div>

        <div className="topology-layer">
          <div className="layer-title">Distribution Layer</div>
          <div className="topology-nodes">
            {topology.distribution.map((node, idx) => (
              <TopologyNodeComponent key={idx} node={node} nodeType="dist" />
            ))}
          </div>
        </div>

        <div className="topology-connector">↓</div>

        <div className="topology-layer">
          <div className="layer-title">Access Layer</div>
          <div className="topology-nodes">
            {topology.access.map((node, idx) => (
              <TopologyNodeComponent key={idx} node={node} nodeType="access" />
            ))}
          </div>
        </div>

      </div>
    </div>
  );
};