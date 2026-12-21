"use client";

import { useCallback, useEffect, useState } from "react";
import {
  ApiError,
  listEvents,
  replayEvent,
  type EventSummary,
} from "@/lib/api";
import EventsTable from "@/components/dashboard/EventsTable";
import {
  EmptyState,
  ErrorState,
  LoadingSkeleton,
} from "@/components/dashboard/States";

type ReplayState = { kind: "success" | "error"; message: string };

// Convert unknown errors to text.
function errorMessage(error: unknown): string {
  return error instanceof ApiError
    ? error.message
    : "Unable to load dead letters. Please try again.";
}

// Render the dead-letter queue.
export default function DeadLettersPage() {
  const [events, setEvents] = useState<EventSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [pendingId, setPendingId] = useState<string | null>(null);
  const [replayStates, setReplayStates] = useState<Record<string, ReplayState>>({});

  const loadEvents = useCallback(async (initial = false) => {
    if (initial) setLoading(true);

    try {
      setError(null);
      setEvents(await listEvents("dead_letter", 200));
    } catch (reason) {
      setError(errorMessage(reason));
    } finally {
      if (initial) setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadEvents(true);
  }, [loadEvents]);

  useEffect(() => {
    const refresh = () => {
      if (document.visibilityState === "visible") void loadEvents();
    };
    const timer = window.setInterval(refresh, 5_000);

    document.addEventListener("visibilitychange", refresh);

    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [loadEvents]);

  const replay = async (id: string) => {
    setPendingId(id);
    setReplayStates((current) => {
      const next = { ...current };
      delete next[id];
      return next;
    });

    try {
      const result = await replayEvent(id);

      setReplayStates((current) => ({
        ...current,
        [id]: {
          kind: "success",
          message: `Queued as attempt ${result.attempt}`,
        },
      }));

      window.setTimeout(() => {
        setEvents((current) => current.filter((event) => event.id !== id));
        setReplayStates((current) => {
          const next = { ...current };
          delete next[id];
          return next;
        });
      }, 2_000);
    } catch (reason) {
      setReplayStates((current) => ({
        ...current,
        [id]: { kind: "error", message: errorMessage(reason) },
      }));
    } finally {
      setPendingId(null);
    }
  };

  // Render replay controls.
  const renderAction = (event: EventSummary) => {
    const state = replayStates[event.id];

    return (
      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={() => void replay(event.id)}
          disabled={pendingId === event.id}
          className="rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60 focus-ring"
        >
          {pendingId === event.id ? "Replaying…" : "Replay"}
        </button>
        {state ? (
          <span
            className={
              state.kind === "success"
                ? "text-xs font-medium text-emerald-700"
                : "max-w-48 text-xs text-red-700"
            }
          >
            {state.message}
          </span>
        ) : null}
      </div>
    );
  };

  return (
    <div>
      <header>
        <h1 className="font-heading text-3xl font-bold tracking-tight text-slate-950">
          Dead letters
        </h1>
        <p className="mt-2 max-w-2xl text-sm leading-6 text-slate-600">
          Events HookFlow stopped retrying. Nothing is lost — fix the destination,
          then replay to send them again.
        </p>
      </header>

      <div className="mt-7 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
        A replay gets one fresh attempt. If it fails again, the event comes back here.
      </div>

      <div className="mt-5 flex items-center justify-between">
        <span className="flex items-center gap-2 text-xs font-semibold text-emerald-700">
          <span className="h-2 w-2 rounded-full bg-emerald-500" aria-hidden="true" />
          Live
        </span>
        <button
          type="button"
          onClick={() => void loadEvents()}
          className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold text-slate-700 hover:border-blue-300 hover:text-blue-700 focus-ring"
        >
          Refresh
        </button>
      </div>

      <div className="mt-4" aria-live="polite">
        {loading ? (
          <LoadingSkeleton />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadEvents(true)} />
        ) : events.length === 0 ? (
          <EmptyState message="No dead letters. Every event was delivered." />
        ) : (
          <EventsTable events={events} action={renderAction} />
        )}
      </div>
    </div>
  );
}
