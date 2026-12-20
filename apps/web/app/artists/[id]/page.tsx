import { AuthedPage } from "@/components/app-header";
import { ArtistDetail } from "./artist-detail";

export default function ArtistPage() {
  return (
    <AuthedPage>
      <ArtistDetail />
    </AuthedPage>
  );
}
