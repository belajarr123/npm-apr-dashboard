import React, { useEffect, useRef, useState, useCallback } from 'react';
import { NetworkGraph, GraphNode } from '../types';

interface NetworkVisualizationProps {
  graph: NetworkGraph;
}

interface PositionedNode extends GraphNode {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

const WIDTH = 900;
const HEIGHT = 620;
const MAX_NODES = 60; // cap agar tidak overload

const NODE_RADIUS: Record<string, number> = {
  router: 22, switch: 18, firewall: 18,
  server: 14, workstation: 10, iot: 8, unknown: 10,
};
const NODE_COLOR: Record<string, string> = {
  router: '#00ffff', switch: '#00ff88', firewall: '#ff0066',
  server: '#ffaa00', workstation: '#aa88ff', iot: '#ff66cc', unknown: '#666888',
};

function getRadius(type: string) { return NODE_RADIUS[type] ?? 10; }
function getColor(type: string)  { return NODE_COLOR[type]  ?? '#666888'; }

// Prioritas node: infrastructure lebih penting dari end-device
const TYPE_PRIORITY: Record<string, number> = {
  router: 1, firewall: 2, switch: 3, server: 4,
  workstation: 5, iot: 6, unknown: 7,
};

function prioritize(nodes: GraphNode[]): GraphNode[] {
  return [...nodes]
    .sort((a, b) => (TYPE_PRIORITY[a.type] ?? 9) - (TYPE_PRIORITY[b.type] ?? 9))
    .slice(0, MAX_NODES);
}

// Inisialisasi posisi berdasarkan layer + subnet cluster
function initPositions(nodes: GraphNode[]): PositionedNode[] {
  const layerBand: Record<string, number> = { core: 0.15, distribution: 0.45, access: 0.75 };

  // Kelompokkan per layer
  const byLayer: Record<string, GraphNode[]> = {};
  nodes.forEach(n => {
    const l = n.layer || 'access';
    if (!byLayer[l]) byLayer[l] = [];
    byLayer[l].push(n);
  });

  return nodes.map(n => {
    const layer = n.layer || 'access';
    const layerNodes = byLayer[layer];
    const idx = layerNodes.indexOf(n);
    const total = layerNodes.length;

    // Spread merata horizontal per layer + jitter kecil
    const xFrac = total <= 1 ? 0.5 : idx / (total - 1);
    const padding = 0.1;
    const x = (padding + xFrac * (1 - 2 * padding)) * WIDTH + (Math.random() - 0.5) * 30;
    const y = (layerBand[layer] ?? 0.5) * HEIGHT + (Math.random() - 0.5) * 40;

    return { ...n, x, y, vx: 0, vy: 0 };
  });
}

// Force-directed simulation (tanpa library)
function runSimulation(nodes: PositionedNode[], edges: { source: string; target: string }[]): PositionedNode[] {
  const ITERATIONS = 120;
  const REPULSION  = 3500;
  const ATTRACTION = 0.04;
  const DAMPING    = 0.82;
  const LAYER_PULL = 0.06;

  const layerTargetY: Record<string, number> = {
    core: HEIGHT * 0.15, distribution: HEIGHT * 0.45, access: HEIGHT * 0.75,
  };

  const nodeMap: Record<string, PositionedNode> = {};
  nodes.forEach(n => { nodeMap[n.id] = n; });

  for (let iter = 0; iter < ITERATIONS; iter++) {
    const alpha = 1 - iter / ITERATIONS; // cooling

    // Repulsion antar semua pasang node
    for (let i = 0; i < nodes.length; i++) {
      for (let j = i + 1; j < nodes.length; j++) {
        const a = nodes[i], b = nodes[j];
        const dx = b.x - a.x || 0.01;
        const dy = b.y - a.y || 0.01;
        const dist2 = dx * dx + dy * dy;
        const dist  = Math.sqrt(dist2);
        const force = (REPULSION / dist2) * alpha;
        const fx = (dx / dist) * force;
        const fy = (dy / dist) * force;
        a.vx -= fx; a.vy -= fy;
        b.vx += fx; b.vy += fy;
      }
    }

    // Attraction sepanjang edge
    edges.forEach(e => {
      const a = nodeMap[e.source], b = nodeMap[e.target];
      if (!a || !b) return;
      const dx = b.x - a.x;
      const dy = b.y - a.y;
      const f  = ATTRACTION * alpha;
      a.vx += dx * f; a.vy += dy * f;
      b.vx -= dx * f; b.vy -= dy * f;
    });

    // Layer gravity pull — tarik node kembali ke row layer-nya
    nodes.forEach(n => {
      const targetY = layerTargetY[n.layer || 'access'] ?? HEIGHT * 0.5;
      n.vy += (targetY - n.y) * LAYER_PULL * alpha;
    });

    // Apply velocity + damping + boundary clamp
    nodes.forEach(n => {
      n.vx *= DAMPING; n.vy *= DAMPING;
      n.x  += n.vx;   n.y  += n.vy;
      const r = getRadius(n.type) + 4;
      n.x = Math.max(r, Math.min(WIDTH - r, n.x));
      n.y = Math.max(r, Math.min(HEIGHT - r, n.y));
    });
  }

  return nodes;
}

export const NetworkVisualization: React.FC<NetworkVisualizationProps> = ({ graph }) => {
  const svgRef    = useRef<SVGSVGElement>(null);
  const groupRef  = useRef<SVGGElement | null>(null);

  // Zoom & pan state
  const [zoom, setZoom] = useState(1);
  const [pan,  setPan]  = useState({ x: 0, y: 0 });
  const dragging = useRef(false);
  const lastPos  = useRef({ x: 0, y: 0 });

  // Tooltip state
  const [tooltip, setTooltip] = useState<{
    visible: boolean; x: number; y: number;
    label: string; ip: string; type: string; layer: string; status: string;
  }>({ visible: false, x: 0, y: 0, label: '', ip: '', type: '', layer: '', status: '' });

  // ── Render graph ────────────────────────────────────────────────────────────
  useEffect(() => {
    const svg = svgRef.current;
    if (!svg) return;

    // Hapus semua konten lama
    while (svg.firstChild) svg.removeChild(svg.firstChild);

    if (!graph?.nodes?.length) {
      const t = document.createElementNS('http://www.w3.org/2000/svg', 'text');
      t.setAttribute('x', String(WIDTH / 2));
      t.setAttribute('y', String(HEIGHT / 2));
      t.setAttribute('text-anchor', 'middle');
      t.setAttribute('fill', '#666');
      t.setAttribute('font-size', '14');
      t.textContent = 'No network data available';
      svg.appendChild(t);
      return;
    }

    // Root group untuk zoom/pan
    const g = document.createElementNS('http://www.w3.org/2000/svg', 'g');
    g.setAttribute('class', 'zoom-group');
    svg.appendChild(g);
    groupRef.current = g;

    // Pilih & posisikan node
    const selected = prioritize(graph.nodes);
    const selectedIds = new Set(selected.map(n => n.id));
    const visibleEdges = (graph.edges || []).filter(
      e => selectedIds.has(e.source) && selectedIds.has(e.target)
    );

    let positioned = initPositions(selected);
    positioned = runSimulation(positioned, visibleEdges);

    const nodeById: Record<string, PositionedNode> = {};
    positioned.forEach(n => { nodeById[n.id] = n; });

    // ── Defs: arrow marker ──
    const defs = document.createElementNS('http://www.w3.org/2000/svg', 'defs');
    const marker = document.createElementNS('http://www.w3.org/2000/svg', 'marker');
    marker.setAttribute('id', 'arrow');
    marker.setAttribute('markerWidth', '6');
    marker.setAttribute('markerHeight', '6');
    marker.setAttribute('refX', '5');
    marker.setAttribute('refY', '3');
    marker.setAttribute('orient', 'auto');
    const arrowPath = document.createElementNS('http://www.w3.org/2000/svg', 'path');
    arrowPath.setAttribute('d', 'M0,0 L0,6 L6,3 z');
    arrowPath.setAttribute('fill', '#00ffff44');
    marker.appendChild(arrowPath);
    defs.appendChild(marker);
    g.appendChild(defs);

    // ── Layer labels ──
    const layers = [
      { label: 'Core',         y: HEIGHT * 0.15 },
      { label: 'Distribution', y: HEIGHT * 0.45 },
      { label: 'Access',       y: HEIGHT * 0.75 },
    ];
    layers.forEach(l => {
      const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
      line.setAttribute('x1', '0');
      line.setAttribute('y1', String(l.y));
      line.setAttribute('x2', String(WIDTH));
      line.setAttribute('y2', String(l.y));
      line.setAttribute('stroke', '#ffffff08');
      line.setAttribute('stroke-width', '1');
      line.setAttribute('stroke-dasharray', '4,8');
      g.appendChild(line);

      const lbl = document.createElementNS('http://www.w3.org/2000/svg', 'text');
      lbl.setAttribute('x', '8');
      lbl.setAttribute('y', String(l.y - 6));
      lbl.setAttribute('fill', '#ffffff22');
      lbl.setAttribute('font-size', '10');
      lbl.setAttribute('font-family', 'monospace');
      lbl.textContent = l.label.toUpperCase();
      g.appendChild(lbl);
    });

    // ── Edges ──
    visibleEdges.forEach(edge => {
      const src = nodeById[edge.source];
      const dst = nodeById[edge.target];
      if (!src || !dst) return;

      const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
      line.setAttribute('x1', String(src.x));
      line.setAttribute('y1', String(src.y));
      line.setAttribute('x2', String(dst.x));
      line.setAttribute('y2', String(dst.y));
      line.setAttribute('stroke', '#00ffff');
      line.setAttribute('stroke-width', '1');
      line.setAttribute('opacity', '0.18');
      line.setAttribute('marker-end', 'url(#arrow)');
      g.appendChild(line);
    });

    // ── Nodes ──
    positioned.forEach(node => {
      const color  = getColor(node.type);
      const radius = getRadius(node.type);
      const ng     = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      ng.setAttribute('transform', `translate(${node.x},${node.y})`);
      ng.style.cursor = 'pointer';

      // Glow halo
      const halo = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
      halo.setAttribute('r', String(radius + 6));
      halo.setAttribute('fill', color);
      halo.setAttribute('opacity', '0.08');
      ng.appendChild(halo);

      // Main circle
      const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
      circle.setAttribute('r', String(radius));
      circle.setAttribute('fill', color);
      circle.setAttribute('opacity', node.status === 'online' ? '0.9' : '0.3');
      circle.setAttribute('stroke', color);
      circle.setAttribute('stroke-width', '1.5');
      circle.setAttribute('stroke-opacity', '0.6');
      ng.appendChild(circle);

      // Status dot
      const dot = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
      dot.setAttribute('cx', String(radius - 2));
      dot.setAttribute('cy', String(-radius + 2));
      dot.setAttribute('r', '3.5');
      dot.setAttribute('fill',
        node.status === 'online'  ? '#00ff88' :
        node.status === 'warning' ? '#ffaa00' : '#ff4466'
      );
      ng.appendChild(dot);

      // Label — hanya untuk router/switch/firewall agar tidak crowded
      if (['router', 'switch', 'firewall', 'server'].includes(node.type)) {
        const txt = document.createElementNS('http://www.w3.org/2000/svg', 'text');
        txt.setAttribute('text-anchor', 'middle');
        txt.setAttribute('fill', color);
        txt.setAttribute('font-size', '9');
        txt.setAttribute('font-family', 'monospace');
        txt.setAttribute('dy', String(radius + 13));
        txt.textContent = node.ip;
        ng.appendChild(txt);
      }

      // Tooltip on hover
      ng.addEventListener('mouseenter', (e: MouseEvent) => {
        const svgRect = svg.getBoundingClientRect();
        setTooltip({
          visible: true,
          x: e.clientX - svgRect.left + 12,
          y: e.clientY - svgRect.top - 10,
          label: node.label,
          ip:    node.ip,
          type:  node.type,
          layer: node.layer,
          status: node.status,
        });
      });
      ng.addEventListener('mousemove', (e: MouseEvent) => {
        const svgRect = svg.getBoundingClientRect();
        setTooltip(prev => ({
          ...prev,
          x: e.clientX - svgRect.left + 12,
          y: e.clientY - svgRect.top - 10,
        }));
      });
      ng.addEventListener('mouseleave', () => {
        setTooltip(prev => ({ ...prev, visible: false }));
      });

      g.appendChild(ng);
    });

    // ── Legend ──
    const legendItems = [
      'router', 'switch', 'firewall', 'server', 'workstation', 'iot',
    ];
    legendItems.forEach((type, i) => {
      const lg = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      lg.setAttribute('transform', `translate(${8 + i * 105}, ${HEIGHT - 18})`);

      const dot = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
      dot.setAttribute('r', '5');
      dot.setAttribute('fill', getColor(type));
      lg.appendChild(dot);

      const lbl = document.createElementNS('http://www.w3.org/2000/svg', 'text');
      lbl.setAttribute('x', '9');
      lbl.setAttribute('fill', '#aaa');
      lbl.setAttribute('font-size', '9');
      lbl.setAttribute('dy', '4');
      lbl.setAttribute('font-family', 'monospace');
      lbl.textContent = type.charAt(0).toUpperCase() + type.slice(1);
      lg.appendChild(lbl);

      g.appendChild(lg);
    });

    applyTransform();
  }, [graph]);

  // ── Apply zoom/pan ke group ──────────────────────────────────────────────────
  const applyTransform = useCallback(() => {
    const g = groupRef.current;
    if (!g) return;
    g.setAttribute('transform', `translate(${pan.x},${pan.y}) scale(${zoom})`);
  }, [zoom, pan]);

  useEffect(() => { applyTransform(); }, [zoom, pan, applyTransform]);

  // ── Zoom controls ────────────────────────────────────────────────────────────
  const handleZoomIn  = () => setZoom(z => Math.min(z * 1.3, 4));
  const handleZoomOut = () => setZoom(z => Math.max(z / 1.3, 0.25));
  const handleReset   = () => { setZoom(1); setPan({ x: 0, y: 0 }); };

  // Scroll wheel zoom
  const handleWheel = (e: React.WheelEvent) => {
    e.preventDefault();
    const factor = e.deltaY < 0 ? 1.1 : 0.9;
    setZoom(z => Math.min(4, Math.max(0.25, z * factor)));
  };

  // Drag to pan
  const handleMouseDown = (e: React.MouseEvent) => {
    dragging.current = true;
    lastPos.current = { x: e.clientX, y: e.clientY };
  };
  const handleMouseMove = (e: React.MouseEvent) => {
    if (!dragging.current) return;
    const dx = e.clientX - lastPos.current.x;
    const dy = e.clientY - lastPos.current.y;
    lastPos.current = { x: e.clientX, y: e.clientY };
    setPan(p => ({ x: p.x + dx, y: p.y + dy }));
  };
  const handleMouseUp = () => { dragging.current = false; };

  const nodeCount = graph?.nodes?.length ?? 0;
  const edgeCount = graph?.edges?.length ?? 0;
  const shownCount = Math.min(nodeCount, MAX_NODES);

  return (
    <div className="table-card">
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
        <h3 style={{ margin: 0 }}>🗺️ Interactive Network Map</h3>
        <span style={{ color: '#666', fontSize: '11px', fontFamily: 'monospace' }}>
          {shownCount}/{nodeCount} nodes · {edgeCount} edges
          {nodeCount > MAX_NODES && (
            <span style={{ color: '#ffaa00', marginLeft: '6px' }}>
              (top {MAX_NODES} shown)
            </span>
          )}
        </span>
      </div>

      {/* Toolbar */}
      <div style={{ marginBottom: '12px', display: 'flex', gap: '8px', alignItems: 'center' }}>
        <button className="filter-btn primary">🔄 Run Discovery</button>
        <button className="filter-btn">📥 Export Map</button>
        <div style={{ display: 'flex', gap: '4px', marginLeft: 'auto' }}>
          <button className="filter-btn" onClick={handleZoomIn}>＋</button>
          <button className="filter-btn" onClick={handleZoomOut}>－</button>
          <button className="filter-btn" onClick={handleReset}>⊙ Reset</button>
        </div>
      </div>

      {/* Map container */}
      <div className="network-map-container" style={{ position: 'relative', userSelect: 'none' }}>
        <svg
          ref={svgRef}
          className="network-map"
          viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
          style={{ cursor: dragging.current ? 'grabbing' : 'grab', display: 'block', width: '100%' }}
          onWheel={handleWheel}
          onMouseDown={handleMouseDown}
          onMouseMove={handleMouseMove}
          onMouseUp={handleMouseUp}
          onMouseLeave={handleMouseUp}
        />

        {/* Tooltip */}
        {tooltip.visible && (
          <div style={{
            position: 'absolute',
            left: tooltip.x,
            top: tooltip.y,
            background: '#0d1117',
            border: '1px solid #00ffff44',
            borderRadius: '6px',
            padding: '8px 12px',
            fontSize: '11px',
            fontFamily: 'monospace',
            color: '#ddd',
            pointerEvents: 'none',
            zIndex: 10,
            whiteSpace: 'nowrap',
          }}>
            <div style={{ color: getColor(tooltip.type), fontWeight: 'bold', marginBottom: '4px' }}>
              {tooltip.label}
            </div>
            <div>IP: {tooltip.ip}</div>
            <div>Type: {tooltip.type} · Layer: {tooltip.layer}</div>
            <div style={{
              color: tooltip.status === 'online'  ? '#00ff88' :
                     tooltip.status === 'warning' ? '#ffaa00' : '#ff4466'
            }}>
              ● {tooltip.status}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};