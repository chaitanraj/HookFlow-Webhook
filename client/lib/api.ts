const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

// Event delivery status
export type EventStatus =
  | "queued"
  | "processing"
  | "delivered"
  | "retrying"
  | "dead_letter";

// Event list item
export interface EventSummary {
  id: string;
  endpoint_id: string;
  event_type: string;
  status: EventStatus;
  attempt_count: number;
  created_at: string;
  updated_at: string;
}

// Single delivery attempt
export interface Attempt {
  attempt_number: number;
  status_code: number | null;
  succeeded: boolean;
  duration_ms: number;
  error: string | null;
  created_at: string;
}

// Event with attempts
export type EventDetail = EventSummary & {
  payload: unknown;
  attempts: Attempt[];
};

// Replay response body
export interface ReplayResult {
  id: string;
  status: EventStatus;
  attempt: number;
}

// API request error
export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

// Shared fetch wrapper
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, { ...init, cache: "no-store" });

  if (!res.ok) {
    let message = `Request failed with status ${res.status}`;
    try {
      const body = (await res.json()) as { error?: unknown };
      if (typeof body.error === "string" && body.error) {
        message = body.error;
      }
    } catch {}
    throw new ApiError(res.status, message);
  }

  return (await res.json()) as T;
}

// List recent events
export function listEvents(
  status?: EventStatus,
  limit = 50,
): Promise<EventSummary[]> {
  const params = new URLSearchParams();
  if (status !== undefined) {
    params.set("status", status);
  }
  params.set("limit", String(limit));
  return request<EventSummary[]>(`/api/v1/events?${params.toString()}`);
}

// Fetch one event
export function getEvent(id: string): Promise<EventDetail> {
  return request<EventDetail>(`/api/v1/events/${encodeURIComponent(id)}`);
}

export async function sendDemoEvent(
  kind: "success" | "failure",
): Promise<string | undefined> {
  const ok = kind === "success";
  const result = await request<{ id?: string }>("/api/v1/events", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      endpoint_id: ok ? "demo-ok" : "demo-fail",
      event_type: ok ? "demo.success" : "demo.failure",
      payload: { demo: true, sent_at: new Date().toISOString() },
    }),
  });
  return result.id;
}

// Replay an event
export function replayEvent(id: string): Promise<ReplayResult> {
  return request<ReplayResult>(
    `/api/v1/events/${encodeURIComponent(id)}/replay`,
    { method: "POST" },
  );
}
