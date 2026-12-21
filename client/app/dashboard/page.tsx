"use client";

import { Suspense, useCallback, useEffect, useMemo, useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import {
  ApiError,
  listEvents,
  type EventStatus,
  type EventSummary,
} from "@/lib/api";
import EventsTable from "@/components/dashboard/EventsTable";
import TryItCard from "@/components/dashboard/TryItCard";
import {
  EmptyState,
  ErrorState,
  LoadingSkeleton,
} from "@/components/dashboard/States";

const filters: { label: string; value?: EventStatus }[] = [
  { label: "All" },
  { label: "Delivered", value: "delivered" },
  { label: "Retrying", value: "retrying" },
  { label: "Dead letter", value: "dead_letter" },
  { label: "Queued", value: "queued" },
];

// Convert unknown errors to text.
function errorMessage(error: unknown): string {
  return error instanceof ApiError
    ? error.message
    : "Unable to load events. Please try again.";
}

// Render the events dashboard.
function EventsDashboard() {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const rawStatus = searchParams.get("status");
  const selected = filters.some((filter) => filter.value === rawStatus)
    ? (rawStatus as EventStatus)
    : undefined;
  const [events, setEvents] = useState<EventSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadEvents = useCallback(
    async (initial = false) => {
      if (initial) setLoading(true);

      try {
        setError(null);
        setEvents(await listEvents(selected, 200));
      } catch (reason) {
        setError(errorMessage(reason));
      } finally {
        if (initial) setLoading(false);
      }
    },
    [selected],
  );

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadEvents(true);
    }, 0);

    return () => window.clearTimeout(timer);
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

  const stats = useMemo(
    () => ({
      total: events.length,
      delivered: events.filter((event) => event.status === "delivered").length,
      retrying: events.filter((event) => event.status === "retrying").length,
      dead: events.filter((event) => event.status === "dead_letter").length,
    }),
    [events],
  );

  const chooseFilter = (value?: EventStatus) => {
    const query = value ? `?status=${value}` : "";
    router.replace(`${pathname}${query}`);
  };

  return (
    <div>
      <header className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h1 className="font-heading text-3xl font-bold tracking-tight text-slate-950">
            Events
          </h1>
          <p className="mt-2 text-sm text-slate-600">
            Every webhook HookFlow accepted, newest first.
          </p>
        </div>
        <div className="flex items-center gap-3">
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
      </header>

      <TryItCard onSent={() => void loadEvents()} />

      <section
        aria-label="Event statistics"
        className="mt-8 grid grid-cols-2 gap-3 lg:grid-cols-4"
      >
        {[
          ["Total", stats.total, "text-slate-900"],
          ["Delivered", stats.delivered, "text-emerald-700"],
          ["Retrying", stats.retrying, "text-amber-700"],
          ["Dead letter", stats.dead, "text-red-700"],
        ].map(([label, value, color]) => (
          <div
            key={label}
            className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm"
          >
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              {label}
            </p>
            <p className={`mt-2 font-heading text-2xl font-bold ${color}`}>
              {value}
            </p>
          </div>
        ))}
      </section>

      <p className="mt-3 text-xs text-slate-400">
        Based on the latest 200 events
      </p>

      <div className="mt-7 flex flex-wrap gap-2" role="group" aria-label="Filter events">
        {filters.map((filter) => {
          const active = filter.value === selected;

          return (
            <button
              key={filter.label}
              type="button"
              onClick={() => chooseFilter(filter.value)}
              className={`rounded-full px-3.5 py-2 text-sm font-semibold transition focus-ring ${active ? "bg-blue-600 text-white shadow-sm" : "bg-white text-slate-600 ring-1 ring-inset ring-slate-200 hover:text-blue-700"}`}
            >
              {filter.label}
            </button>
          );
        })}
      </div>

      <div className="mt-5">
        {loading ? (
          <LoadingSkeleton />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadEvents(true)} />
        ) : events.length === 0 ? (
          <EmptyState message="No events match this filter." />
        ) : (
          <EventsTable events={events} />
        )}
      </div>
    </div>
  );
}

// Provide search parameter suspense.
export default function EventsPage() {
  return (
    <Suspense fallback={<LoadingSkeleton />}>
      <EventsDashboard />
    </Suspense>
  );
}
