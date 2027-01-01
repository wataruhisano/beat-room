import { AuthedPage } from "@/components/app-header";
import { BeatLibrary } from "./beat-library";

export default function BeatsPage() {
  return (
    <AuthedPage>
      <BeatLibrary />
    </AuthedPage>
  );
}
