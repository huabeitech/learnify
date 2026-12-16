import { useEffect, useState, type AriaAttributes } from "react";

import { HtmlEditor } from "./html-editor";
import type { UploadImageHandler } from "./types";
import "./styles.css";

export type ContentEditorProps = {
  value: string;
  onChange: (next: string) => void;
  placeholder?: string;
  disabled?: boolean;
  allowFullscreen?: boolean;
  allowPreview?: boolean;
  onUploadImage?: UploadImageHandler;
  onError?: (error: unknown) => void;
  theme?: "light" | "dark";
  height?: number | string;
  scrollMode?: "editor" | "document";
  className?: string;
  inputAria?: Pick<
    AriaAttributes,
    "aria-label" | "aria-describedby" | "aria-invalid"
  >;
};

export function ContentEditor({
  value,
  onChange,
  placeholder,
  disabled = false,
  allowFullscreen = true,
  allowPreview = true,
  onUploadImage,
  onError,
  theme = "light",
  height = 400,
  scrollMode = "editor",
  className,
  inputAria,
}: ContentEditorProps) {
  const [fullscreen, setFullscreen] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");

  useEffect(() => {
    if (!fullscreen) return;
    const previous = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.body.style.overflow = previous;
    };
  }, [fullscreen]);

  async function uploadImage(file: File) {
    setErrorMessage("");
    try {
      return (await onUploadImage?.(file)) ?? null;
    } catch (error) {
      setErrorMessage("图片上传失败");
      onError?.(error);
      return null;
    }
  }

  const effectiveScrollMode = fullscreen ? "editor" : scrollMode;
  const editorProps = {
    value,
    onChange,
    placeholder,
    inputAria,
    disabled,
    fullscreen,
    allowFullscreen,
    allowPreview,
    onToggleFullscreen: () => setFullscreen((current) => !current),
    onUploadImage: onUploadImage ? uploadImage : undefined,
    height: fullscreen
      ? "100%"
      : typeof height === "number"
        ? `${height}px`
        : height,
    scrollMode: effectiveScrollMode,
  };
  return (
    <div
      className={["content-editor", className].filter(Boolean).join(" ")}
      data-theme={theme}
      data-scroll={effectiveScrollMode}
      data-fullscreen={fullscreen || undefined}
      onKeyDown={(event) => {
        if (
          fullscreen &&
          event.key === "Escape" &&
          !event.nativeEvent.isComposing
        ) {
          event.preventDefault();
          event.stopPropagation();
          setFullscreen(false);
        }
      }}
    >
      <HtmlEditor {...editorProps} />
      {errorMessage && (
        <div className="content-editor-error" role="alert">
          {errorMessage}
        </div>
      )}
    </div>
  );
}

export type { UploadImageHandler, UploadImageResult } from "./types";
