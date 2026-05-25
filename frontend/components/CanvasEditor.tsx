"use client";

import React, { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react';

type CanvasHandle = {
  toDataUrl: () => string;
  clear: () => void;
};

type Props = {
  width?: number;
  height?: number;
};

const CanvasEditor = forwardRef<CanvasHandle, Props>(({ width = 800, height = 500 }, ref) => {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const [color, setColor] = useState('#1d4ed8');
  const [brush, setBrush] = useState(4);
  const [isDrawing, setIsDrawing] = useState(false);
  const [lastPoint, setLastPoint] = useState<{ x: number; y: number } | null>(null);

  useImperativeHandle(ref, () => ({
    toDataUrl() {
      return canvasRef.current?.toDataURL('image/png') ?? '';
    },
    clear() {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const context = canvas.getContext('2d');
      if (!context) return;
      context.clearRect(0, 0, canvas.width, canvas.height);
      context.fillStyle = '#ffffff';
      context.fillRect(0, 0, canvas.width, canvas.height);
    },
  }));

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const context = canvas.getContext('2d');
    if (!context) return;
    context.fillStyle = '#ffffff';
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.lineCap = 'round';
    context.lineJoin = 'round';
  }, []);

  const pointerPosition = (event: React.PointerEvent<HTMLCanvasElement>) => {
    const rect = event.currentTarget.getBoundingClientRect();
    return {
      x: event.clientX - rect.left,
      y: event.clientY - rect.top,
    };
  };

  const startDrawing = (event: React.PointerEvent<HTMLCanvasElement>) => {
    const point = pointerPosition(event);
    setLastPoint(point);
    setIsDrawing(true);
  };

  const stopDrawing = () => {
    setIsDrawing(false);
    setLastPoint(null);
  };

  const draw = (event: React.PointerEvent<HTMLCanvasElement>) => {
    if (!isDrawing || !lastPoint) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const context = canvas.getContext('2d');
    if (!context) return;
    const point = pointerPosition(event);
    context.strokeStyle = color;
    context.lineWidth = brush;
    context.beginPath();
    context.moveTo(lastPoint.x, lastPoint.y);
    context.lineTo(point.x, point.y);
    context.stroke();
    setLastPoint(point);
  };

  const clearCanvas = () => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const context = canvas.getContext('2d');
    if (!context) return;
    context.clearRect(0, 0, canvas.width, canvas.height);
    context.fillStyle = '#ffffff';
    context.fillRect(0, 0, canvas.width, canvas.height);
  };

  return (
    <section className="canvas-shell">
      <div className="canvas-controls">
        <div className="control-row">
          <label>
            Brush
            <input
              type="range"
              min="1"
              max="30"
              value={brush}
              onChange={(event) => setBrush(Number(event.target.value))}
            />
          </label>
          <label>
            Color
            <input type="color" value={color} onChange={(event) => setColor(event.target.value)} />
          </label>
          <button type="button" onClick={clearCanvas}>
            Clear Canvas
          </button>
        </div>
      </div>
      <canvas
        ref={canvasRef}
        width={width}
        height={height}
        className="drawing-canvas"
        onPointerDown={startDrawing}
        onPointerMove={draw}
        onPointerUp={stopDrawing}
        onPointerLeave={stopDrawing}
      />
    </section>
  );
});

CanvasEditor.displayName = 'CanvasEditor';

export type { CanvasHandle };
export default CanvasEditor;
