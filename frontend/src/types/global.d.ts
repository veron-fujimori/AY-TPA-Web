interface GReCaptchaV2 {
  ready(callback: () => void): void;
  render(
    container: string | HTMLElement,
    parameters: {
      sitekey: string;
      theme?: "light" | "dark";
      size?: "normal" | "compact";
      type?: "image" | "audio";
      tabindex?: number;
      callback?: (token: string) => void;
      "expired-callback"?: () => void;
      "error-callback"?: () => void;
    }
  ): number;
  getResponse(widgetId?: number): string;
  reset(widgetId?: number): void;
}

declare global {
  interface Window {
    grecaptcha: GReCaptchaV2;
    onRecaptchaLoadCallback?: () => void;
  }
}
export {};
