"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Suspense } from "react";
import { RequireAuth } from "@/components/require-auth";
import { useAuth } from "@/lib/auth-context";

const links = [
  { href: "/", label: "Home" },
  { href: "/beats", label: "Library" },
  { href: "/artists", label: "Artists" },
];

// login後の画面に共通のheader（Phase 1「initial responsive navigation」の最初の形）
export function AppHeader() {
  const pathname = usePathname();
  const { signOut } = useAuth();

  return (
    <header className="border-b border-surface">
      <nav className="mx-auto flex max-w-3xl items-center gap-4 px-4 py-3">
        <span className="font-semibold">Beatroom</span>
        <ul className="flex flex-1 gap-3 text-sm">
          {links.map((link) => {
            const active =
              link.href === "/"
                ? pathname === "/"
                : pathname.startsWith(link.href);
            return (
              <li key={link.href}>
                <Link
                  href={link.href}
                  className={active ? "text-accent" : "text-muted"}
                  aria-current={active ? "page" : undefined}
                >
                  {link.label}
                </Link>
              </li>
            );
          })}
        </ul>
        <button type="button" onClick={signOut} className="text-sm text-muted">
          logout
        </button>
      </nav>
    </header>
  );
}

// AuthedPage はlogin後の画面の外枠。loginしていなければ/loginへ。
// URLを読むhook（usePathname、useParams）は、/artists/[id] のようにbuild時に
// 値が決まらない画面ではSuspenseの内側で使う必要がある（cacheComponents）
export function AuthedPage({ children }: { children: React.ReactNode }) {
  return (
    <Suspense fallback={<p className="p-4 text-muted">読み込み中...</p>}>
      <AppHeader />
      <main className="mx-auto flex max-w-3xl flex-col gap-6 px-4 py-6">
        <RequireAuth>{children}</RequireAuth>
      </main>
    </Suspense>
  );
}
