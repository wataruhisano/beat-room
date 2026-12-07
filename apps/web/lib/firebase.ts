import { getApp, getApps, initializeApp } from "firebase/app";
import { connectAuthEmulator, getAuth, type Auth } from "firebase/auth";

// browserでだけ使う。build時やserverで初期化しないよう、最初に呼ばれた時点で作る。
let cached: Auth | undefined;

// getFirebaseAuth はFirebase Authenticationの入口を返す（ADR 0011）。
// NEXT_PUBLIC_FIREBASE_AUTH_EMULATOR_HOSTがあれば、本物ではなくlocalのEmulatorへつなぐ。
export function getFirebaseAuth(): Auth {
  if (cached) {
    return cached;
  }

  // Firebaseのweb設定は秘密ではない（browserに配られる前提の識別子）。
  // 誰がloginできるかはFirebase側、何ができるかはGo APIが決める。
  const app =
    getApps().length > 0
      ? getApp()
      : initializeApp({
          apiKey: process.env.NEXT_PUBLIC_FIREBASE_API_KEY,
          authDomain: process.env.NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN,
          projectId: process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID,
        });

  const auth = getAuth(app);
  const emulatorHost = process.env.NEXT_PUBLIC_FIREBASE_AUTH_EMULATOR_HOST;
  if (emulatorHost) {
    connectAuthEmulator(auth, `http://${emulatorHost}`, {
      disableWarnings: true,
    });
  }

  cached = auth;
  return auth;
}
