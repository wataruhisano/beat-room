import type { Contact } from "./artists";

// フォームの連絡先欄の「操作」を、純粋な関数として集めたfile。
// どの関数も、受け取った list を書き換えず、新しい配列を作って返す（immutable）。
// components/artist-form.tsx が setContacts(addContact(contacts)) のように使う。

// 空の連絡先1件（これは完成済み）
export function emptyContact(): Contact {
  return { type: "instagram", value: "", is_primary: false };
}

// 【1】末尾に空の連絡先を1件足す。
// list が空なら、足した1件を主要（is_primary: true）にする。
// ヒント: [...list, 新しい1件] / { ...emptyContact(), is_primary: ??? }
export function addContact(list: Contact[]): Contact[] {
  const newContact = emptyContact();
  if (list.length === 0) {
    newContact.is_primary = true;
  }
  return [...list, newContact];
}

// 【2】index番目の連絡先だけ、changes の内容で上書きする。他はそのまま。
// 例: updateContact(list, 1, { value: "mika.prod" })
// ヒント: list.map((c, i) => i === index ? { ...c, ...changes } : ???)
export function updateContact(
  list: Contact[],
  index: number,
  changes: Partial<Pick<Contact, "type" | "value">>,
): Contact[] {
  return list.map((c, i) => (i === index ? { ...c, ...changes } : c));
}

// 【3】index番目だけを主要にし、それ以外は主要でなくする（主要はちょうど1件）。
// ヒント: 全員を map して、is_primary を「i === index かどうか」にする
export function setPrimary(list: Contact[], index: number): Contact[] {
  return list.map((c, i) => ({ ...c, is_primary: i === index }));
}

// 【4】index番目の連絡先を消す。ルールは3つ:
//   (a) 残り1件なら消さずに list をそのまま返す（連絡先は1件以上必須）
//   (b) それ以外は filter で index番目を除いた配列を作る
//   (c) 消したものが主要だったら、残りの先頭を主要にする（【3】の setPrimary が使える）
export function removeContact(list: Contact[], index: number): Contact[] {
  if (list.length <= 1) {
    return list;
  }
  const removedContact = list[index];
  const newList = list.filter((_, i) => i !== index);
  if (removedContact.is_primary) {
    return setPrimary(newList, 0);
  }
  return newList;
}
