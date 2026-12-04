import { getSupabaseClient } from "./supabaseClient";

export async function uploadFile(
  file: File,
  bucketPath: string
): Promise<string | null> {
  const [bucketName, ...folderParts] = bucketPath.split("/");
  const folderPath = folderParts.join("/");

  try {
    const supabase = getSupabaseClient();

    const fileExt = file.name.split(".").pop();
    const uniqueFileName = `${crypto.randomUUID()}.${fileExt}`;
    const filePath = folderPath
      ? `${folderPath}/${uniqueFileName}`
      : uniqueFileName;

    const { data, error: uploadError } = await supabase.storage
      .from(bucketName)
      .upload(filePath, file, {
        cacheControl: "3600",
        upsert: false,
      });

    if (uploadError) {
      throw uploadError;
    }

    const { data: urlData } = supabase.storage
      .from(bucketName)
      .getPublicUrl(filePath);

    if (!urlData || !urlData.publicUrl) {
      console.error(
        "Failed to get public URL after successful upload for path:",
        filePath
      );
      throw new Error("Gagal mendapatkan URL publik setelah upload.");
    }

    return urlData.publicUrl;
  } catch (error: unknown) {
    if (error instanceof Error) {
      console.error(
        `Error uploading file "${file.name}" to bucket "${bucketName}":`,
        error.message
      );
    } else {
      console.error(
        `Unknown error uploading file "${file.name}" to bucket "${bucketName}":`,
        error
      );
    }
    return null;
  }
}
