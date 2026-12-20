import { AuthedPage } from "@/components/app-header";
import { NewArtist } from "./new-artist";

export default function NewArtistPage() {
  return (
    <AuthedPage>
      <NewArtist />
    </AuthedPage>
  );
}
