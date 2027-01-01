import Link from "next/link";
import { AuthedPage } from "@/components/app-header";
import { MeCard } from "./me-card";

export default function Home() {
  return (
    <AuthedPage>
      <h1 className="text-3xl font-semibold">Beatroom</h1>
      <Link href="/beats" className="self-start text-accent">
        Libraryへ →
      </Link>
      <Link href="/artists" className="self-start text-accent">
        Artists一覧へ →
      </Link>
      <MeCard />
    </AuthedPage>
  );
}
