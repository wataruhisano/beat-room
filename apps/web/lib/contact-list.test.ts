import { describe, expect, it } from "vitest";
import type { Contact } from "./artists";
import {
  addContact,
  emptyContact,
  removeContact,
  setPrimary,
  updateContact,
} from "./contact-list";

const insta: Contact = {
  type: "instagram",
  value: "kenji_beats",
  is_primary: true,
};
const discord: Contact = {
  type: "discord",
  value: "kenji.prod",
  is_primary: false,
};
const email: Contact = {
  type: "email",
  value: "k@example.com",
  is_primary: false,
};

// どの関数も、渡された配列を書き換えず、新しい配列を返すこと（Reactのstateの決まり）
function frozen(list: Contact[]): Contact[] {
  return Object.freeze(list.map((c) => Object.freeze({ ...c }))) as Contact[];
}

describe("addContact", () => {
  it("adds an empty contact at the end", () => {
    const list = frozen([insta]);

    const got = addContact(list);

    expect(got).toEqual([insta, emptyContact()]);
    expect(got).not.toBe(list);
  });

  it("makes the first contact primary", () => {
    expect(addContact([])).toEqual([{ ...emptyContact(), is_primary: true }]);
  });
});

describe("updateContact", () => {
  it("changes only the given contact", () => {
    const list = frozen([insta, discord]);

    const got = updateContact(list, 1, { value: "mika.prod" });

    expect(got).toEqual([insta, { ...discord, value: "mika.prod" }]);
  });

  it("can change the type", () => {
    const got = updateContact(frozen([insta]), 0, { type: "other" });

    expect(got).toEqual([{ ...insta, type: "other" }]);
  });
});

describe("setPrimary", () => {
  it("makes exactly one contact primary", () => {
    const list = frozen([insta, discord, email]);

    const got = setPrimary(list, 2);

    expect(got.map((c) => c.is_primary)).toEqual([false, false, true]);
  });
});

describe("removeContact", () => {
  it("removes the given contact", () => {
    const got = removeContact(frozen([insta, discord, email]), 1);

    expect(got).toEqual([insta, email]);
  });

  it("moves primary to the first contact when the primary one is removed", () => {
    const got = removeContact(frozen([insta, discord, email]), 0);

    expect(got).toEqual([{ ...discord, is_primary: true }, email]);
  });

  it("keeps the last contact (at least one is required)", () => {
    const list = frozen([insta]);

    expect(removeContact(list, 0)).toEqual([insta]);
  });
});
