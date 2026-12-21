"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { listEvents } from "@/lib/api";

// Render dashboard navigation.
export default function SidebarNav() {
  const pathname = usePathname();
  const [deadLetterCount, setDeadLetterCount] = useState(0);

  useEffect(() => {
    let active = true;
    const refreshCount = () => {
      listEvents("dead_letter", 200)
        .then((events) => {
          if (active) setDeadLetterCount(events.length);
        })
        .catch(() => undefined);
    };

    refreshCount();
    const timer = window.setInterval(refreshCount, 10_000);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  const links = [
    { href: "/dashboard", label: "Events" },
    { href: "/dashboard/dead-letters", label: "Dead letters", badge: deadLetterCount },
  ];

  return (
    <nav aria-label="Dashboard" className="flex gap-1 sm:flex-col">
      {links.map((link) => {
        const selected = link.href === "/dashboard"
          ? pathname === link.href
          : pathname.startsWith(link.href);

        return (
          <Link
            key={link.href}
            href={link.href}
            className={`flex items-center justify-between rounded-lg px-3 py-2.5 text-sm font-semibold transition focus-ring ${selected ? "bg-blue-50 text-blue-700" : "text-slate-600 hover:bg-slate-50 hover:text-slate-900"}`}
          >
            <span>{link.label}</span>
            {link.badge ? (
              <span className="ml-3 rounded-full bg-red-100 px-2 py-0.5 text-xs font-bold text-red-700">
                {link.badge}
              </span>
            ) : null}
          </Link>
        );
      })}
    </nav>
  );
}
