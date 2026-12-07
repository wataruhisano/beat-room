import { RequireAuth } from "@/components/require-auth";
import { MeCard } from "./me-card";

export default function Home() {
  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-6 px-4">
      <h1 className="text-3xl font-semibold">Beatroom</h1>
      <RequireAuth>
        <MeCard />
      </RequireAuth>
    </main>
  );
}
