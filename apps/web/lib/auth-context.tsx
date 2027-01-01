"use client";

import {
  getAdditionalUserInfo,
  GoogleAuthProvider,
  onAuthStateChanged,
  signInWithPopup,
  signOut as firebaseSignOut,
  type User,
} from "firebase/auth";
import { createContext, useContext, useEffect, useState } from "react";
import { getFirebaseAuth } from "./firebase";

// login状態は3通り。最初はFirebaseに確認中なので "loading"
export type AuthState =
  | { status: "loading" }
  | { status: "signed-out" }
  | { status: "signed-in"; user: User };

type AuthContextValue = {
  state: AuthState;
  // loginし、今回初めて作られたaccountなら true を返す（onboardingの判定、ADR 0017）
  signInWithGoogle: () => Promise<boolean>;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

// AuthProvider はlogin状態をFirebaseから受け取り、app全体へ配る。
// root layoutで全画面を包むので、どの画面からでも useAuth() で読める。
export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: "loading" });

  useEffect(() => {
    // login / logoutのたびにFirebaseが呼ぶ。reloadしてもFirebaseがlogin状態を復元する
    const unsubscribe = onAuthStateChanged(getFirebaseAuth(), (user) => {
      setState(user ? { status: "signed-in", user } : { status: "signed-out" });
    });
    // 画面が消えるときに監視をやめる
    return unsubscribe;
  }, []);

  const value: AuthContextValue = {
    state,
    signInWithGoogle: async () => {
      const result = await signInWithPopup(
        getFirebaseAuth(),
        new GoogleAuthProvider(),
      );
      // loginの返事にFirebaseが入れてくれる情報。取れなければ「初めてではない」とする
      return getAdditionalUserInfo(result)?.isNewUser ?? false;
    },
    signOut: async () => {
      await firebaseSignOut(getFirebaseAuth());
    },
  };

  return <AuthContext value={value}>{children}</AuthContext>;
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error("useAuth must be used inside <AuthProvider>");
  }
  return value;
}
