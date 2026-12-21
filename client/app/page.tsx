
import Link from "next/link";
import DiagramViewer from "@/components/DiagramViewer";

const failures = [
  ["Destination down", "Retried with exponential backoff and jitter."],
  ["Permanent error", "4xx responses go straight to the dead-letter queue."],
  ["Worker crash", "Stuck jobs are reclaimed automatically."],
  ["Redis down", "Events wait safely in the Postgres outbox."],
];

function PulseMark() {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 22 22"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M2 11h4l2-5 4 10 2-5h6"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

function GithubMark() {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="currentColor"
      aria-hidden="true"
    >
      <path d="M12 .7a12 12 0 0 0-3.8 23.4c.6.1.8-.3.8-.6v-2.2c-3.3.7-4-1.4-4-1.4-.6-1.4-1.3-1.7-1.3-1.7-1.1-.8.1-.8.1-.8 1.2.1 1.8 1.2 1.8 1.2 1.1 1.8 2.8 1.3 3.5 1 .1-.8.4-1.3.8-1.6-2.7-.3-5.5-1.4-5.5-6A4.7 4.7 0 0 1 5 9.5c-.1-.3-.5-1.6.1-3.3 0 0 1-.3 3.4 1.3a11.8 11.8 0 0 1 6.2 0c2.4-1.6 3.4-1.3 3.4-1.3.6 1.7.2 3 .1 3.3a4.7 4.7 0 0 1 1.3 3.3c0 4.6-2.8 5.7-5.5 6 .4.3.8 1 .8 2v2.9c0 .3.2.7.8.6A12 12 0 0 0 12 .7Z" />
    </svg>
  );
}

// Landing page
export default function Home() {
  return (
    <div className="min-h-screen bg-[radial-gradient(circle_at_50%_0%,rgba(219,234,254,0.7),transparent_35%),linear-gradient(to_bottom,#eff6ff,white_42%)]">
      <header className="sticky top-0 z-40 border-b border-slate-200/80 bg-white/80 backdrop-blur-md">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-5 lg:px-8">
          <Link
            href="/"
            className="flex items-center gap-2 text-slate-950 focus-ring"
          >
            <span className="text-blue-600">
              <PulseMark />
            </span>
            <span className="font-heading text-lg font-bold tracking-tight">
              HookFlow
            </span>
          </Link>

          <nav className="flex items-center gap-5 text-sm font-medium text-slate-600">
            <a
              href="https://www.chaitanyaraj.in/"
              target="_blank"
              rel="noopener noreferrer"
              className="hover:text-blue-600 focus-ring"
            >
              Portfolio
            </a>

            <a
              href="https://github.com/chaitanraj/HookFlow-Webhook"
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center gap-1.5 hover:text-blue-600 focus-ring"
            >
              <GithubMark />
              GitHub
            </a>
          </nav>
        </div>
      </header>

      <main>
        <section className="mx-auto flex max-w-4xl flex-col items-center px-5 pb-28 text-center md:pt-6">
          <h1 className="mt-8 font-heading text-6xl font-extrabold leading-none tracking-[-0.07em] text-slate-950 sm:text-7xl md:text-8xl">
            HookFlow
          </h1>

          <p className="mt-7 max-w-2xl text-base leading-7 text-slate-600 md:text-lg md:leading-8">
            A webhook relay that accepts events in milliseconds, stores them
            safely, and delivers them in the background — with signed requests,
            retries with backoff, and a dead-letter queue. Nothing accepted is
            ever silently lost.
          </p>

          <div className="mt-9 flex w-full flex-col justify-center gap-3 sm:w-auto sm:flex-row">
            <Link
              href="/dashboard"
              className="rounded-lg bg-blue-600 px-5 py-3 text-sm font-semibold text-white shadow-sm shadow-blue-600/20 transition hover:bg-blue-700 focus-ring"
            >
              See it in action →
            </Link>

            <a
              href="#architecture"
              className="rounded-lg border border-slate-300 bg-white px-5 py-3 text-sm font-semibold text-slate-700 transition hover:border-blue-300 hover:text-blue-700 focus-ring"
            >
              How it works
            </a>
          </div>
        </section>

        <section
          id="architecture"
          className="mx-auto max-w-6xl scroll-mt-24 px-5 pb-24 lg:px-8"
        >
          <div className="mb-8">
            <p className="font-mono text-xs font-semibold uppercase tracking-[0.2em] text-blue-600">
              System design
            </p>

            <h2 className="mt-3 font-heading text-3xl font-bold tracking-tight text-slate-950 md:text-4xl">
              Architecture
            </h2>

            <p className="mt-3 text-slate-600">
              API, transactional outbox, dispatcher, Redis Stream, worker pool,
              retries and crash recovery.
            </p>
          </div>

          <DiagramViewer />
        </section>

        <section className="mx-auto max-w-6xl px-5 pb-24 lg:px-8">
          <div className="mb-6">
            <h2 className="font-heading text-2xl font-bold tracking-tight text-slate-950">
              What happens when things fail
            </h2>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {failures.map(([title, copy]) => (
              <article
                key={title}
                className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
              >
                <div className="mb-4 flex h-9 w-9 items-center justify-center rounded-lg bg-blue-50 text-lg text-blue-600">
                  ↗
                </div>

                <h3 className="font-heading text-base font-bold text-slate-900">
                  {title}
                </h3>

                <p className="mt-2 text-sm leading-6 text-slate-600">
                  {copy}
                </p>
              </article>
            ))}
          </div>
        </section>
      </main>

      <footer className="border-t border-slate-200 bg-white/60">
        <div className="mx-auto flex max-w-6xl flex-col gap-3 px-5 py-7 text-sm text-slate-500 sm:flex-row sm:items-center sm:justify-between lg:px-8">
          <span>
            Built with Go, PostgreSQL and Redis by Chaitanya Raj
          </span>

          <div className="flex gap-4">
            <a
              href="https://github.com/chaitanraj/HookFlow-Webhook"
              target="_blank"
              rel="noopener noreferrer"
              className="hover:text-blue-600 focus-ring"
            >
              GitHub
            </a>

            <a
              href="https://www.chaitanyaraj.in/"
              target="_blank"
              rel="noopener noreferrer"
              className="hover:text-blue-600 focus-ring"
            >
              Portfolio
            </a>
          </div>
        </div>
      </footer>
    </div>
  );
}
