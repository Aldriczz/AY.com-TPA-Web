// Type definitions for Google reCAPTCHA
interface Window {
  grecaptcha: {
    ready: (callback: () => void) => void;
    render: (container: string | HTMLElement, parameters: any) => number;
    reset: (widgetId?: number) => void;
    execute: (widgetId?: number) => void;
  };
  onRecaptchaLoaded?: () => void;
}
