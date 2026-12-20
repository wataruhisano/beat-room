import { AuthedPage } from "@/components/app-header";
import { EditArtist } from "./edit-artist";

export default function EditArtistPage() {
  return (
    <AuthedPage>
      <EditArtist />
    </AuthedPage>
  );
}
