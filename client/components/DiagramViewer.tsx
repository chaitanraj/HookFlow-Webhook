
"use client";

import Image from "next/image";
import {
  useEffect,
  useRef,
  useState,
  type PointerEvent,
} from "react";

const diagramPath = "/hookflow-architecture.png";

// Icons
function Icon({
  name,
}: {
  name: "zoom-in" | "zoom-out" | "reset" | "close";
}) {
  const common = {
    width: 18,
    height: 18,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.8,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true,
  };

  if (name === "zoom-in") {
    return (
      <svg {...common}>
        <circle cx="10.5" cy="10.5" r="6.5" />
        <path d="M10.5 7v7M7 10.5h7M15.5 15.5 21 21" />
      </svg>
    );
  }

  if (name === "zoom-out") {
    return (
      <svg {...common}>
        <circle cx="10.5" cy="10.5" r="6.5" />
        <path d="M7 10.5h7M15.5 15.5 21 21" />
      </svg>
    );
  }

  if (name === "reset") {
    return (
      <svg {...common}>
        <path d="M3 12a9 9 0 1 0 3-6.7" />
        <path d="M3 4v5h5" />
      </svg>
    );
  }

  return (
    <svg {...common}>
      <path d="m6 6 12 12M18 6 6 18" />
    </svg>
  );
}

// Diagram controls
function DiagramControls({
  zoom,
  onZoom,
  onReset,
}: {
  zoom: number;
  onZoom: (next: number) => void;
  onReset: () => void;
}) {
  return (
    <div
      className="absolute right-3 top-3 z-20 flex items-center gap-1 rounded-lg border border-white/15 bg-black/80 p-1.5 text-white shadow-lg backdrop-blur-sm"
      onPointerDown={(event) => event.stopPropagation()}
      onClick={(event) => event.stopPropagation()}
    >
      <button
        type="button"
        aria-label="Zoom out"
        onClick={() => onZoom(Math.max(50, zoom - 15))}
        className="icon-button text-white hover:bg-white/15"
      >
        <Icon name="zoom-out" />
      </button>

      <button
        type="button"
        aria-label="Zoom in"
        onClick={() => onZoom(Math.min(200, zoom + 15))}
        className="icon-button text-white hover:bg-white/15"
      >
        <Icon name="zoom-in" />
      </button>

      <div className="mx-1 h-5 w-px bg-white/20" />

      {/* <button
        type="button"
        aria-label="Reset zoom and position"
        onClick={onReset}
        className="icon-button text-white hover:bg-white/15"
      >
        <Icon name="reset" />
      </button> */}
    </div>
  );
}

// Diagram preview
function DiagramCanvas({
  zoom,
  position,
  onZoom,
  onReset,
  onPositionChange,
  onOpen,
}: {
  zoom: number;
  position: { x: number; y: number };
  onZoom: (next: number) => void;
  onReset: () => void;
  onPositionChange: (next: { x: number; y: number }) => void;
  onOpen: () => void;
}) {
  const dragRef = useRef<{
    startX: number;
    startY: number;
    initialX: number;
    initialY: number;
    moved: boolean;
  } | null>(null);

  const didDragRef = useRef(false);

  const [isDragging, setIsDragging] = useState(false);

  const handlePointerDown = (
    event: PointerEvent<HTMLDivElement>
  ) => {
    if (event.button !== 0) return;

    dragRef.current = {
      startX: event.clientX,
      startY: event.clientY,
      initialX: position.x,
      initialY: position.y,
      moved: false,
    };

    event.currentTarget.setPointerCapture(event.pointerId);
    setIsDragging(true);
  };

  const handlePointerMove = (
    event: PointerEvent<HTMLDivElement>
  ) => {
    if (!dragRef.current) return;

    const drag = dragRef.current;

    const deltaX = event.clientX - drag.startX;
    const deltaY = event.clientY - drag.startY;

    if (Math.abs(deltaX) > 4 || Math.abs(deltaY) > 4) {
      drag.moved = true;
    }

    if (drag.moved) {
      didDragRef.current = true;

      onPositionChange({
        x: drag.initialX + deltaX,
        y: drag.initialY + deltaY,
      });
    }
  };

  const handlePointerUp = (
    event: PointerEvent<HTMLDivElement>
  ) => {
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }

    dragRef.current = null;
    setIsDragging(false);
  };

  const handleClick = () => {
    if (didDragRef.current) {
      didDragRef.current = false;
      return;
    }

    onOpen();
  };

  return (
    <div className="group relative overflow-hidden rounded-xl bg-black">
      <div
        className={`relative aspect-[1656/895] w-full touch-none overflow-hidden ${
          isDragging ? "cursor-grabbing" : "cursor-grab"
        }`}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerUp}
        onClick={handleClick}
      >
        {/* Architecture image */}
        <div
          className="absolute inset-0"
          style={{
            transform: `translate(${position.x}px, ${position.y}px) scale(${zoom / 100})`,
            transformOrigin: "center",
            transition: isDragging ? "none" : "transform 150ms ease-out",
          }}
        >
          <Image
            src={diagramPath}
            alt="HookFlow system architecture diagram"
            fill
            priority
            unoptimized
            draggable={false}
            className="pointer-events-none select-none object-contain"
            sizes="(max-width: 768px) 100vw, 1000px"
          />
        </div>

        {/* Zoom controls */}
        <DiagramControls
          zoom={zoom}
          onZoom={onZoom}
          onReset={onReset}
        />

        {/* Hover message */}
        <div className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center bg-black/0 opacity-0 transition-all duration-200 group-hover:bg-black/35 group-hover:opacity-100">
          <span className="text-sm font-medium text-white drop-shadow-lg">
            Click to view full screen
          </span>
        </div>
      </div>
    </div>
  );
}

// Fullscreen diagram viewer
export default function DiagramViewer() {
  const [zoom, setZoom] = useState(95);

  const [position, setPosition] = useState({
    x: 0,
    y: 0,
  });

  const [isOpen, setIsOpen] = useState(false);

  const closeRef = useRef<HTMLButtonElement>(null);

  // Reset preview
  const resetView = () => {
    setZoom(95);
    setPosition({ x: 0, y: 0 });
  };

  // Modal lifecycle
  useEffect(() => {
    if (!isOpen) return;

    const previousOverflow = document.body.style.overflow;

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setIsOpen(false);
        resetView();
      }
    };

    document.body.style.overflow = "hidden";
    closeRef.current?.focus();

    document.addEventListener("keydown", onKeyDown);

    return () => {
      document.body.style.overflow = previousOverflow;
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [isOpen]);

  // Close modal
  const close = () => {
    setIsOpen(false);
    resetView();
  };

  return (
    <>
      {/* Normal architecture preview */}
      <div className="mx-auto max-w-5xl overflow-hidden rounded-2xl border border-slate-100 bg-white p-3 shadow-[0_18px_50px_-30px_rgba(15,23,42,0.35)] md:p-4">
        <DiagramCanvas
          zoom={zoom}
          position={position}
          onZoom={setZoom}
          onReset={resetView}
          onPositionChange={setPosition}
          onOpen={() => setIsOpen(true)}
        />
      </div>

      {/* Fullscreen modal */}
      {isOpen && (
        <div
          role="dialog"
          aria-modal="true"
          aria-label="HookFlow architecture diagram"
          className="fixed inset-0 z-[100] flex items-center justify-center bg-black/80 backdrop-blur-sm"
          onMouseDown={(event) => {
            if (event.target === event.currentTarget) {
              close();
            }
          }}
        >
          {/* Close button */}
          <button
            ref={closeRef}
            type="button"
            aria-label="Close architecture viewer"
            onClick={close}
            className="absolute right-5 top-5 z-20 flex h-10 w-10 items-center justify-center rounded-full border border-white/20 bg-white/10 text-white transition hover:bg-white/20"
          >
            <Icon name="close" />
          </button>

          {/* Fullscreen image with 10% margins */}
          <div className="absolute inset-[10%]">
            <div className="relative h-full w-full">
              <Image
                src={diagramPath}
                alt="HookFlow system architecture diagram"
                fill
                priority
                unoptimized
                className="object-contain"
                sizes="80vw"
              />
            </div>
          </div>
        </div>
      )}
    </>
  );
}
