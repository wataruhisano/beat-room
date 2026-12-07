import { Suspense } from "react";
import { ApiStatusText } from "@/components/api-status-text";
import { LoginButton } from "./login-button";

export default function LoginPage() {
  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-6 px-4">
      <h1 className="text-3xl font-semibold">Beatroom</h1>
      <p className="text-muted">
        Artistごとに、privateなBeat packを送るためのapp
      </p>
      <LoginButton />
      <Suspense
        fallback={<p className="text-sm text-muted">API: checking...</p>}
      >
        <ApiStatusText />
      </Suspense>
    </main>
  );
}
