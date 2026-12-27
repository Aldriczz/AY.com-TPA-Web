// The part of Google Identity Services this client uses.
interface Window {
  google?: {
    accounts: {
      id: {
        initialize: (config: {
          client_id: string;
          callback: (response: { credential: string }) => void;
          auto_select?: boolean;
          cancel_on_tap_outside?: boolean;
          ux_mode?: "popup" | "redirect";
          context?: "signin" | "signup" | "use";
          origin?: string;
        }) => void;
        renderButton: (container: HTMLElement, options: Record<string, string>) => void;
      };
    };
  };
}
