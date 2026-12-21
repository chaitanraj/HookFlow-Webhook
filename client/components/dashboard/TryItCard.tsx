"use client";

import { useEffect, useRef, useState } from "react";
import { ApiError, sendDemoEvent } from "@/lib/api";

type Kind = "success" | "failure";

export default function TryItCard({ onSent }: { onSent: () => void }) {
  const [sending, setSending] = useState<Kind | null>(null);
  const [cooldown, setCooldown] = useState(false);
  const [message, setMessage] = useState<{ text: string; ok: boolean } | null>(
    null,
  );
  const timer = useRef<number | undefined>(undefined);

  useEffect(() => () => window.clearTimeout(timer.current), []);

  const send = async (kind: Kind) => {
    setSending(kind);
    setMessage(null);
    setCooldown(true);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setCooldown(false), 5_000);

    try {
      await sendDemoEvent(kind);
      setMessage({ text: "Event accepted. It will appear below.", ok: true });
      onSent();
    } catch (reason) {
      setMessage({
        text:
          reason instanceof ApiError
            ? reason.message
            : "Could not send the event. Please try again.",
        ok: false,
      });
    } finally {
      setSending(null);
    }
  };

  const disabled = sending !== null || cooldown;

  return (
    <section
      aria-label="Try it"
      className="mt-8 rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
    >
      <h2 className="font-heading text-lg font-bold text-slate-950">Try it</h2>
      <p className="mt-1 text-sm text-slate-600">
        Send a test webhook and watch it move through HookFlow.
      </p>
      <div className="mt-4 flex flex-wrap gap-3">
        <button
          type="button"
          disabled={disabled}
          onClick={() => void send("success")}
          className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60 focus-ring"
        >
          {sending === "success" ? "Sending..." : "Send successful event"}
        </button>
        <button
          type="button"
          disabled={disabled}
          onClick={() => void send("failure")}
          className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:border-blue-300 hover:text-blue-700 disabled:cursor-not-allowed disabled:opacity-60 focus-ring"
        >
          {sending === "failure" ? "Sending..." : "Send failing event"}
        </button>
      </div>
      <p className="mt-3 text-xs text-slate-500">
        Failing events retry at 2s, 4s, 8s and 16s, then land in Dead letters.
        Open one and hit Replay.
      </p>
      {message && (
        <p
          role="status"
          className={`mt-2 text-sm font-medium ${message.ok ? "text-emerald-700" : "text-red-700"}`}
        >
          {message.text}
        </p>
      )}
    </section>
  );
}
