// Go APIをID token付きで呼ぶ。仕様はapi-client.test.ts

// loginしていない（tokenがない）ときに投げるerror
export class NotSignedInError extends Error {
  constructor() {
    super("not signed in");
    this.name = "NotSignedInError";
  }
}

// 今loginしている人のID tokenを返す関数の型。loginしていなければnull
export type GetIdToken = () => Promise<string | null>;

// createApiFetch は「Go APIを、ID token付きで呼ぶ関数」を作って返す。
// Goの withAuth(verifier, users, next) と同じく、部品を先に受け取り、
// 実際の処理（requestのたびに呼ばれる関数）を返す形にしている。
//
//   baseURL    : APIの住所（例: "http://localhost:8080"）
//   getIdToken : tokenを取り出す関数（本番はFirebase、testでは偽物）
export function createApiFetch(baseURL: string, getIdToken: GetIdToken) {
  return async function apiFetch(
    path: string,
    init: RequestInit = {},
  ): Promise<Response> {
    const token = await getIdToken();
    // loginしていなければ、APIを呼んでも401になるだけなので、送る前に止める
    if (token === null) {
      throw new NotSignedInError();
    }

    // 呼び出す側のheader（Content-Typeなど）を残したまま、Authorizationを足す
    const headers = new Headers(init.headers);
    headers.set("Authorization", `Bearer ${token}`);

    // 401や500も含めて、Responseの判定は呼び出す側に任せる
    return fetch(`${baseURL}${path}`, {
      ...init,
      headers,
    });
  };
}
