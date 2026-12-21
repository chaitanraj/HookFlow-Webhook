import type { EventStatus } from "@/lib/api";

const styles: Record<EventStatus, string> = {
  delivered: "bg-emerald-50 text-emerald-700 ring-emerald-600/20",
  retrying: "bg-amber-50 text-amber-700 ring-amber-600/20",
  dead_letter: "bg-red-50 text-red-700 ring-red-600/20",
  queued: "bg-slate-100 text-slate-700 ring-slate-500/20",
  processing: "bg-slate-100 text-slate-700 ring-slate-500/20",
};

// Render a status pill.
export default function StatusBadge({ status }: { status: EventStatus }) {
  return (
    <span
      className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${styles[status]}`}
    >
      {status.replaceAll("_", " ")}
    </span>
  );
}
