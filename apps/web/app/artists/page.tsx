import { AuthedPage } from "@/components/app-header";
import { ArtistList } from "./artist-list";

export default function ArtistsPage() {
  return (
    <AuthedPage>
      <ArtistList />
    </AuthedPage>
  );
}
