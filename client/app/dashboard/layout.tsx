import Link from "next/link";
import { Suspense } from "react";
import SidebarNav from "@/components/dashboard/SidebarNav";

// Render dashboard navigation shell.
export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <div className="min-h-screen bg-slate-50">
      <aside className="border-b border-slate-200 bg-white sm:fixed sm:inset-y-0 sm:left-0 sm:w-60 sm:border-b-0 sm:border-r">
        <div className="flex h-full flex-col px-4 py-4 sm:px-5 sm:py-6">
          <Link
            href="/"
            className="mb-5 flex items-center gap-2 px-3 text-slate-950 focus-ring sm:mb-10"
          >
            <span className="text-2xl font-bold leading-none text-blue-600" aria-hidden="true">
              ⌁
            </span>
            <span className="font-heading text-lg font-bold tracking-tight">HookFlow</span>
          </Link>
          <Suspense fallback={null}>
            <SidebarNav />
          </Suspense>
        </div>
      </aside>
      <main className="min-h-screen sm:pl-60">
        <div className="mx-auto max-w-7xl px-4 py-8 sm:px-8 sm:py-10">{children}</div>
      </main>
    </div>
  );
}
