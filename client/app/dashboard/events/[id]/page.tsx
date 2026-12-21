"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useMemo, useState } from "react";
import {
  ApiError,
  getEvent,
  replayEvent,
  type Attempt,
  type EventDetail,
  type EventStatus,
} from "@/lib/api";
import { formatDate } from "@/lib/format";
import StatusBadge from "@/components/dashboard/StatusBadge";
import {
  EmptyState,
  ErrorState,
  LoadingSkeleton,
} from "@/components/dashboard/States";

// Explain the current event status.
function statusExplanation(status: EventStatus, attemptCount: number): string {
  switch (status) {
    case "delivered":
      return `Delivered on attempt ${attemptCount}.`;
    case "retrying":
      return "Last attempt failed. HookFlow will retry automatically with backoff.";
    case "dead_letter":
      return "Failed all attempts. Fix the destination, then replay.";
    case "queued":
    case "processing":
      return "Waiting for a worker to pick it up.";
  }
}

// Convert API failures to readable text.
function errorMessage(error: unknown): string {
  return error instanceof ApiError
    ? error.message
    : "Unable to load this event. Please try again.";
}

// Format an attempt timestamp as time only.
function formatTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";

  return new Intl.DateTimeFormat(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).format(date);
}

// Render a response status code.
function ResponseCode({ attempt }: { attempt: Attempt }) {
  if (attempt.status_code === null) {
    return (
      <span className="text-slate-400">
        — <span className="text-xs">no response</span>
      </span>
    );
  }

  const color = attempt.status_code >= 200 && attempt.status_code < 300
    ? "text-emerald-700"
    : "text-red-700";

  return <span className={`font-mono font-semibold ${color}`}>{attempt.status_code}</span>;
}

// Render the attempts table.
function AttemptsTable({ attempts }: { attempts: Attempt[] }) {
  if (attempts.length === 0) {
    return <EmptyState message="No delivery attempts yet." />;
  }

  return (
    <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-sm">
      <table className="min-w-[780px] w-full divide-y divide-slate-200 text-left text-sm">
        <thead className="bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
          <tr>
            {['#', 'Response', 'Result', 'Duration', 'Error', 'Time'].map((heading) => (
              <th key={heading} scope="col" className="px-4 py-3.5 font-semibold">
                {heading}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {attempts.map((attempt) => (
            <tr key={attempt.attempt_number} className="text-slate-700">
              <td className="whitespace-nowrap px-4 py-4 font-mono text-xs">
                {attempt.attempt_number}
              </td>
              <td className="whitespace-nowrap px-4 py-4">
                <ResponseCode attempt={attempt} />
              </td>
              <td className="whitespace-nowrap px-4 py-4">
                <span className={attempt.succeeded ? "font-semibold text-emerald-700" : "font-semibold text-red-700"}>
                  {attempt.succeeded ? "delivered" : "failed"}
                </span>
              </td>
              <td className="whitespace-nowrap px-4 py-4 font-mono text-xs">
                {attempt.duration_ms} ms
              </td>
              <td
                className="max-w-64 truncate px-4 py-4 font-mono text-xs text-slate-500"
                title={attempt.error ?? undefined}
              >
                {attempt.error ?? "—"}
              </td>
              <td className="whitespace-nowrap px-4 py-4 text-slate-500">
                {formatTime(attempt.created_at)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// Render a compact event detail card.
function InfoCard({ label, value, mono = false }: { label: string; value: string | number; mono?: boolean }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">{label}</p>
      <p className={`mt-2 truncate text-sm font-semibold text-slate-800 ${mono ? "font-mono" : ""}`} title={String(value)}>
        {value}
      </p>
    </div>
  );
}

// Render the event delivery inspector.
function EventDetailContent() {
  const params = useParams<{ id: string }>();
  const id = Array.isArray(params.id) ? params.id[0] : params.id;
  const [event, setEvent] = useState<EventDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notFound, setNotFound] = useState(false);
  const [copied, setCopied] = useState(false);
  const [payloadCopied, setPayloadCopied] = useState(false);
  const [replaying, setReplaying] = useState(false);
  const [replayMessage, setReplayMessage] = useState<{ type: "success" | "error"; text: string } | null>(null);

  const payloadText = useMemo(
    () => JSON.stringify(event?.payload ?? null, null, 2),
    [event?.payload],
  );

  // Fetch the event detail.
  const loadEvent = useCallback(async (initial = false) => {
    if (!id) return;
    if (initial) setLoading(true);

    try {
      const nextEvent = await getEvent(id);
      setEvent(nextEvent);
      setError(null);
      setNotFound(false);
    } catch (reason) {
      setError(errorMessage(reason));
      setNotFound(reason instanceof ApiError && reason.status === 404);
    } finally {
      if (initial) setLoading(false);
    }
  }, [id]);

  // Load when the route becomes available.
  useEffect(() => {
    void loadEvent(true);
  }, [loadEvent]);

  // Refresh active delivery states while visible.
  useEffect(() => {
    if (!event || !["queued", "processing", "retrying"].includes(event.status)) return;

    const refresh = () => {
      if (document.visibilityState === "visible") void loadEvent();
    };
    const timer = window.setInterval(refresh, 3_000);
    document.addEventListener("visibilitychange", refresh);

    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [event, loadEvent]);

  // Copy text without assuming clipboard support.
  const copyText = async (text: string, onCopied: (value: boolean) => void) => {
    if (!navigator.clipboard) return;
    try {
      await navigator.clipboard.writeText(text);
      onCopied(true);
      window.setTimeout(() => onCopied(false), 1_500);
    } catch {}
  };

  // Replay a dead-letter event.
  const handleReplay = async () => {
    if (!id) return;
    setReplaying(true);
    setReplayMessage(null);

    try {
      const result = await replayEvent(id);
      setReplayMessage({ type: "success", text: `Queued as attempt ${result.attempt}` });
      await loadEvent();
    } catch (reason) {
      setReplayMessage({ type: "error", text: errorMessage(reason) });
    } finally {
      setReplaying(false);
    }
  };

  if (loading) return <LoadingSkeleton />;

  if (!event) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white px-6 py-14 text-center shadow-sm">
        <h1 className="font-heading text-xl font-bold text-slate-900">{notFound ? "Event not found" : "Unable to load event"}</h1>
        <p className="mt-2 text-sm text-slate-600">{notFound ? "This event may have been removed or the link is incorrect." : error}</p>
        {notFound ? (
          <Link href="/dashboard" className="mt-5 inline-flex rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700 focus-ring">
            Back to all events
          </Link>
        ) : (
          <div className="mx-auto mt-5 max-w-md"><ErrorState message={error ?? "Unable to load this event."} onRetry={() => void loadEvent(true)} /></div>
        )}
      </div>
    );
  }

  return (
    <div>
      <Link href="/dashboard" className="inline-flex items-center text-sm font-semibold text-blue-600 hover:text-blue-800 focus-ring">
        <span aria-hidden="true">←</span>&nbsp;All events
      </Link>

      <header className="mt-5 flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="break-all font-mono text-xl font-bold tracking-tight text-slate-950 sm:text-2xl">{event.id}</h1>
            <button type="button" onClick={() => void copyText(event.id, setCopied)} className="icon-button h-8 w-8" aria-label="Copy event ID" title="Copy event ID">
              {copied ? <span className="text-xs font-semibold text-emerald-700">Copied</span> : <span aria-hidden="true">⧉</span>}
            </button>
            <StatusBadge status={event.status} />
          </div>
          <p className="mt-2 text-sm text-slate-600">{statusExplanation(event.status, event.attempt_count)}</p>
        </div>
        {event.status === "dead_letter" ? (
          <div className="flex shrink-0 flex-col items-start gap-2 lg:items-end">
            <button type="button" onClick={() => void handleReplay()} disabled={replaying} className="inline-flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60 focus-ring">
              <span aria-hidden="true">↻</span>{replaying ? "Replaying…" : "Replay event"}
            </button>
            <p aria-live="polite" className={`min-h-5 text-sm ${replayMessage?.type === "success" ? "text-emerald-700" : "text-red-700"}`}>
              {replayMessage?.text}
            </p>
          </div>
        ) : null}
      </header>

      <section aria-label="Event information" className="mt-7 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <InfoCard label="Event type" value={event.event_type} />
        <InfoCard label="Endpoint" value={event.endpoint_id} mono />
        <InfoCard label="Attempts" value={event.attempt_count} />
        <InfoCard label="Created" value={formatDate(event.created_at)} />
      </section>

      <div className="mt-8 grid gap-8 xl:grid-cols-[minmax(0,1.55fr)_minmax(280px,0.85fr)]">
        <section>
          <h2 className="font-heading text-lg font-bold text-slate-950">Delivery attempts</h2>
          <div className="mt-3"><AttemptsTable attempts={event.attempts} /></div>
          <p className="mt-3 text-xs leading-5 text-slate-500">Retries use exponential backoff with jitter (≈2s, 4s, 8s, 16s). After 5 failed attempts an event moves to dead letter.</p>
        </section>

        <section>
          <div className="flex items-center justify-between gap-3">
            <h2 className="font-heading text-lg font-bold text-slate-950">Payload</h2>
            <button type="button" onClick={() => void copyText(payloadText, setPayloadCopied)} className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:border-blue-300 hover:text-blue-700 focus-ring">
              {payloadCopied ? "Copied" : "Copy"}
            </button>
          </div>
          <pre className="mt-3 max-h-[520px] overflow-auto rounded-xl bg-slate-50 p-4 font-mono text-xs leading-5 text-slate-700"><code>{payloadText}</code></pre>
        </section>
      </div>
    </div>
  );
}

// Provide a dynamic route fallback.
export default function EventDetailPage() {
  return (
    <Suspense fallback={<LoadingSkeleton />}>
      <EventDetailContent />
    </Suspense>
  );
}
