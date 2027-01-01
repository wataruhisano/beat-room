import { AuthedPage } from "@/components/app-header";
import { Onboarding } from "./onboarding";

export default function OnboardingPage() {
  return (
    <AuthedPage>
      <Onboarding />
    </AuthedPage>
  );
}
