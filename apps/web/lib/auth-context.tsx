"use client";

import {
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
  signInWithGoogle: () => Promise<void>;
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
      await signInWithPopup(getFirebaseAuth(), new GoogleAuthProvider());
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
