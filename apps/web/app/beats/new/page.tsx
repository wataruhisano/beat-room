import { AuthedPage } from "@/components/app-header";
import { NewBeat } from "./new-beat";

export default function NewBeatPage() {
  return (
    <AuthedPage>
      <NewBeat />
    </AuthedPage>
  );
}
