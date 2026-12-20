"use client";

import { useState } from "react";
import {
  ArtistValidationError,
  contactTypeLabels,
  type ArtistInput,
  type Contact,
  type ContactType,
  type FieldErrors,
} from "@/lib/artists";
import {
  addContact,
  removeContact,
  setPrimary,
  updateContact,
} from "@/lib/contact-list";

// APIの理由コードを、画面に出す文に変える
const errorMessages: Record<string, string> = {
  required: "入力してください",
  too_long: "長すぎます",
  invalid: "形式が正しくありません",
  duplicate: "同じ連絡先がすでにあります",
  multiple_primary: "主要連絡先は1件だけ選んでください",
};

function message(code: string | undefined): string | undefined {
  return code ? (errorMessages[code] ?? "入力を確認してください") : undefined;
}

const placeholders: Record<ContactType, string> = {
  instagram: "@handle またはprofileのURL",
  discord: "username",
  email: "name@example.com",
  other: "例: LINE: kenji",
};

type ArtistFormProps = {
  initial: ArtistInput;
  submitLabel: string;
  // 保存処理。入力に問題があれば ArtistValidationError を投げる
  onSubmit: (input: ArtistInput) => Promise<void>;
};

// ArtistForm はArtistの作成・編集で共通のフォーム（ADR 0016: まとめて1回で保存）
export function ArtistForm({
  initial,
  submitLabel,
  onSubmit,
}: ArtistFormProps) {
  const [displayName, setDisplayName] = useState(initial.display_name);
  const [notes, setNotes] = useState(initial.notes);
  const [contacts, setContacts] = useState<Contact[]>(initial.contacts);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    // browser標準の「pageを読み直して送信」を止め、自分でAPIに送る
    event.preventDefault();
    setSaving(true);
    setFailed(false);
    setErrors({});
    try {
      await onSubmit({ display_name: displayName, notes, contacts });
    } catch (err) {
      if (err instanceof ArtistValidationError) {
        setErrors(err.fields);
      } else {
        console.error(err);
        setFailed(true);
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-6" noValidate>
      <label className="flex flex-col gap-1">
        <span className="text-sm">表示名（必須）</span>
        <input
          value={displayName}
          onChange={(e) => setDisplayName(e.target.value)}
          maxLength={100}
          className="rounded-md bg-surface px-3 py-2"
        />
        <FieldError text={message(errors.display_name)} />
      </label>

      <fieldset className="flex flex-col gap-3">
        <legend className="mb-1 text-sm">連絡先（1件以上）</legend>
        {contacts.map((contact, i) => (
          <div
            key={i}
            className="flex flex-col gap-1 rounded-md bg-surface p-3"
          >
            <div className="flex flex-wrap items-center gap-2">
              <select
                aria-label="連絡先の種類"
                value={contact.type}
                onChange={(e) =>
                  setContacts(
                    updateContact(contacts, i, {
                      type: e.target.value as ContactType,
                    }),
                  )
                }
                className="rounded-md bg-background px-2 py-2"
              >
                {Object.entries(contactTypeLabels).map(([value, label]) => (
                  <option key={value} value={value}>
                    {label}
                  </option>
                ))}
              </select>
              <input
                aria-label="連絡先"
                value={contact.value}
                placeholder={placeholders[contact.type]}
                onChange={(e) =>
                  setContacts(
                    updateContact(contacts, i, { value: e.target.value }),
                  )
                }
                className="min-w-0 flex-1 rounded-md bg-background px-3 py-2"
              />
            </div>
            <div className="flex items-center gap-4 text-sm">
              <label className="flex items-center gap-1">
                <input
                  type="radio"
                  name="primary-contact"
                  checked={contact.is_primary}
                  onChange={() => setContacts(setPrimary(contacts, i))}
                />
                主要連絡先
              </label>
              <button
                type="button"
                onClick={() => setContacts(removeContact(contacts, i))}
                disabled={contacts.length <= 1}
                className="text-muted disabled:opacity-40"
              >
                削除
              </button>
            </div>
            <FieldError
              text={message(
                errors[`contacts.${i}.value`] ?? errors[`contacts.${i}.type`],
              )}
            />
          </div>
        ))}
        <FieldError text={message(errors.contacts)} />
        <button
          type="button"
          onClick={() => setContacts(addContact(contacts))}
          className="self-start text-sm text-accent"
        >
          + 連絡先を追加
        </button>
      </fieldset>

      <label className="flex flex-col gap-1">
        <span className="text-sm">notes（reference artist、好みなど）</span>
        <textarea
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
          maxLength={2000}
          rows={4}
          className="rounded-md bg-surface px-3 py-2"
        />
        <FieldError text={message(errors.notes)} />
      </label>

      {failed && (
        <p className="text-sm text-muted">
          保存できませんでした。もう一度試してください。
        </p>
      )}
      <button
        type="submit"
        disabled={saving}
        className="self-start rounded-md bg-accent px-4 py-2 font-medium text-background disabled:opacity-50"
      >
        {saving ? "保存中..." : submitLabel}
      </button>
    </form>
  );
}

function FieldError({ text }: { text: string | undefined }) {
  if (!text) {
    return null;
  }
  return <span className="text-sm text-accent">{text}</span>;
}
