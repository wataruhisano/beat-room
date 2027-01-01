import { describe, expect, it } from "vitest";
import {
  buildUploadForm,
  maxTitleLength,
  titleFromFilename,
} from "./upload-form";

describe("titleFromFilename", () => {
  it("removes the extension", () => {
    expect(titleFromFilename("Night Drive.mp3")).toBe("Night Drive");
  });

  it("removes only the last extension", () => {
    expect(titleFromFilename("Night Drive v2.final.mp3")).toBe(
      "Night Drive v2.final",
    );
  });

  it("keeps a name without an extension", () => {
    expect(titleFromFilename("Night Drive")).toBe("Night Drive");
  });

  it("keeps a name that starts with a dot", () => {
    expect(titleFromFilename(".mp3")).toBe(".mp3");
  });

  it("trims spaces", () => {
    expect(titleFromFilename("  Night Drive  .mp3")).toBe("Night Drive");
  });

  it("cuts to the title limit", () => {
    const long = "a".repeat(250) + ".mp3";
    expect(titleFromFilename(long)).toBe("a".repeat(maxTitleLength));
  });
});

describe("buildUploadForm", () => {
  const file = new File(["mp3 bytes"], "Night Drive.mp3", {
    type: "audio/mpeg",
  });

  it("sends the file and all fields", () => {
    const form = buildUploadForm({
      file,
      title: "Night Drive",
      bpm: " 140 ",
      musicalKey: "F#m",
    });

    expect(form.get("file")).toBeInstanceOf(File);
    expect((form.get("file") as File).name).toBe("Night Drive.mp3");
    expect(form.get("title")).toBe("Night Drive");
    expect(form.get("bpm")).toBe("140");
    expect(form.get("musical_key")).toBe("F#m");
  });

  it("leaves out empty optional fields", () => {
    const form = buildUploadForm({
      file,
      title: "Night Drive",
      bpm: "  ",
      musicalKey: "",
    });

    expect(form.has("bpm")).toBe(false);
    expect(form.has("musical_key")).toBe(false);
  });

  it("sends the title as typed (the API trims and checks it)", () => {
    const form = buildUploadForm({
      file,
      title: "",
      bpm: "",
      musicalKey: "",
    });

    expect(form.get("title")).toBe("");
  });
});
