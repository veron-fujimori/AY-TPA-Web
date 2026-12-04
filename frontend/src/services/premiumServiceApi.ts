const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

export interface PremiumVerificationFormData {
  national_identity_number: string;
  reason: string;
  face_picture_url: string;
}

export interface PremiumVerificationSuccessResponse {
  success: true;
  status: string;
  data: string;
  message: string;
  request_id: string;
}

export interface FaceVerificationApiResponse {
  is_human: boolean;
  confidence: number;
  error?: string;
}

export interface ApiErrorResponse {
  success: false;
  message: string;
  error?: string;
  data?: unknown;
}

function getAccessToken(): string | null {
  if (typeof window !== "undefined") {
    return localStorage.getItem("accessToken");
  }
  return null;
}

export const premiumService = {
  verifyFaceWithFlask: async (
    imageFile: File
  ): Promise<FaceVerificationApiResponse | ApiErrorResponse> => {
    const token = getAccessToken();
    if (!token) {
      return {
        success: false,
        message: "Token autentikasi tidak ditemukan untuk verifikasi wajah.",
      } as ApiErrorResponse;
    }
    if (!imageFile) {
      return {
        success: false,
        message: "File gambar tidak ditemukan untuk verifikasi wajah.",
      } as ApiErrorResponse;
    }

    const formData = new FormData();
    formData.append("image", imageFile);

    try {
      const response = await fetch(`${API_BASE_URL}/api/face/verify`, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
        body: formData,
      });

      const responseData = await response.json();

      if (!response.ok) {
        return {
          success: false,
          message:
            responseData?.message ||
            responseData?.error ||
            `Verifikasi wajah gagal (Status: ${response.status})`,
          error: responseData?.error || `HTTP status ${response.status}`,
          data: responseData?.data,
        } as ApiErrorResponse;
      }
      return responseData as FaceVerificationApiResponse;
    } catch (error) {

      const errorMessage =
        error instanceof Error
          ? error.message
          : "Terjadi kesalahan jaringan saat verifikasi wajah.";
      return {
        success: false,
        message: errorMessage,
        error: error instanceof Error ? error.name : "NetworkError",
      } as ApiErrorResponse;
    }
  },

  requestVerification: async (
    data: PremiumVerificationFormData
  ): Promise<PremiumVerificationSuccessResponse | ApiErrorResponse> => {
    const token = getAccessToken();
    if (!token) {
      return {
        success: false,
        message: "Token autentikasi tidak ditemukan. Silakan login ulang.",
      } as ApiErrorResponse;
    }

    try {
      const response = await fetch(`${API_BASE_URL}/users/premium/request`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
        body: JSON.stringify(data),
      });

      const responseData = await response.json();

      if (!response.ok) {
        return {
          success: false,
          message:
            responseData?.message ||
            responseData?.error ||
            `Permintaan verifikasi gagal (Status: ${response.status})`,
          error: responseData?.error || `HTTP status ${response.status}`,
          data: responseData?.data,
        } as ApiErrorResponse;
      }

      if (responseData.success === false) {
        return responseData as ApiErrorResponse;
      }

      return responseData as PremiumVerificationSuccessResponse;
    } catch (error) {
      const errorMessage =
        error instanceof Error
          ? error.message
          : "Terjadi kesalahan jaringan saat mengajukan permintaan verifikasi.";
      return {
        success: false,
        message: errorMessage,
        error: error instanceof Error ? error.name : "NetworkError",
      } as ApiErrorResponse;
    }
  },
};
