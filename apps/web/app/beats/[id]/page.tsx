import { AuthedPage } from "@/components/app-header";
import { BeatDetail } from "./beat-detail";

export default function BeatPage() {
  return (
    <AuthedPage>
      <BeatDetail />
    </AuthedPage>
  );
}
