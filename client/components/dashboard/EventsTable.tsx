import Link from "next/link";
import type { EventSummary } from "@/lib/api";
import { formatDate } from "@/lib/format";
import StatusBadge from "@/components/dashboard/StatusBadge";
import type { ReactNode } from "react";

type EventsTableProps = {
  events: EventSummary[];
  action?: (event: EventSummary) => ReactNode;
};

// Render the event table.
export default function EventsTable({ events, action }: EventsTableProps) {
  return (
    <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-sm">
      <table className="min-w-[760px] w-full divide-y divide-slate-200 text-left text-sm">
        <thead className="bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
          <tr>
            <th scope="col" className="px-5 py-3.5 font-semibold">Event ID</th>
            <th scope="col" className="px-5 py-3.5 font-semibold">Type</th>
            <th scope="col" className="px-5 py-3.5 font-semibold">Endpoint</th>
            <th scope="col" className="px-5 py-3.5 font-semibold">Status</th>
            <th scope="col" className="px-5 py-3.5 font-semibold">Attempts</th>
            <th scope="col" className="px-5 py-3.5 font-semibold">Created</th>
            {action ? <th scope="col" className="px-5 py-3.5 font-semibold">Action</th> : null}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {events.map((event) => (
            <tr key={event.id} className="text-slate-700">
              <td className="whitespace-nowrap px-5 py-4 font-mono text-xs">
                <Link
                  href={`/dashboard/events/${encodeURIComponent(event.id)}`}
                  className="text-blue-600 hover:text-blue-800 focus-ring"
                >
                  {event.id}
                </Link>
              </td>
              <td className="whitespace-nowrap px-5 py-4">{event.event_type}</td>
              <td className="max-w-56 truncate px-5 py-4 font-mono text-xs" title={event.endpoint_id}>
                {event.endpoint_id}
              </td>
              <td className="whitespace-nowrap px-5 py-4">
                <StatusBadge status={event.status} />
              </td>
              <td className="whitespace-nowrap px-5 py-4">{event.attempt_count}</td>
              <td className="whitespace-nowrap px-5 py-4 text-slate-500">
                {formatDate(event.created_at)}
              </td>
              {action ? (
                <td className="whitespace-nowrap px-5 py-4">{action(event)}</td>
              ) : null}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
