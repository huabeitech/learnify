export type UploadImageResult = {
  url: string
  alt?: string
  title?: string
}

export type UploadImageHandler = (
  file: File
) => Promise<UploadImageResult | null>
