import { useEffect, useRef, useState } from 'react';

interface GoogleCredentialResponse {
  credential?: string;
}

interface GoogleIdApi {
  initialize: (cfg: {
    client_id: string;
    callback: (res: GoogleCredentialResponse) => void;
    error_callback?: (err: { type?: string; message?: string }) => void;
    ux_mode?: 'popup' | 'redirect';
  }) => void;
  renderButton: (
    el: HTMLElement,
    opts: {
      theme?: 'outline' | 'filled_blue' | 'filled_black';
      size?: 'large' | 'medium' | 'small';
      text?: 'signin_with' | 'signup_with' | 'continue_with';
      width?: number;
    },
  ) => void;
}

declare global {
  interface Window {
    google?: {
      accounts?: {
        id?: GoogleIdApi;
      };
    };
  }
}

const SCRIPT_SRC = 'https://accounts.google.com/gsi/client';

let scriptPromise: Promise<void> | null = null;
function loadGisScript(): Promise<void> {
  if (window.google?.accounts?.id) return Promise.resolve();
  if (scriptPromise) return scriptPromise;
  scriptPromise = new Promise((resolve, reject) => {
    const existing = document.querySelector(`script[src="${SCRIPT_SRC}"]`);
    if (existing) {
      existing.addEventListener('load', () => resolve(), { once: true });
      existing.addEventListener('error', () => reject(new Error('Google Sign-In failed to load.')), { once: true });
      return;
    }
    const s = document.createElement('script');
    s.src = SCRIPT_SRC;
    s.async = true;
    s.defer = true;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error('Google Sign-In failed to load.'));
    document.head.appendChild(s);
  });
  return scriptPromise;
}

export function GoogleSignInButton({
  clientId,
  text = 'continue_with',
  onCredential,
}: {
  clientId: string;
  text?: 'signin_with' | 'signup_with' | 'continue_with';
  onCredential: (idToken: string) => void;
}) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const cbRef = useRef(onCredential);
  cbRef.current = onCredential;
  const [loadErr, setLoadErr] = useState('');

  useEffect(() => {
    let active = true;
    loadGisScript()
      .then(() => {
        if (!active || !hostRef.current || !window.google?.accounts?.id) return;
        window.google.accounts.id.initialize({
          client_id: clientId,
          ux_mode: 'popup',
          callback: (resp) => {
            if (resp.credential) {
              setLoadErr('');
              cbRef.current(resp.credential);
            } else {
              setLoadErr('Google did not return a sign-in token. Please try again.');
            }
          },
          error_callback: (err) => {
            if (err?.type === 'popup_closed') return;
            if (err?.type === 'popup_failed_to_open') {
              setLoadErr('Popup was blocked by your browser. Allow popups for this site and retry.');
            } else {
              setLoadErr('Google Sign-In could not start. Check browser settings or retry.');
            }
          },
        });
        hostRef.current.innerHTML = '';
        window.google.accounts.id.renderButton(hostRef.current, {
          theme: 'outline',
          size: 'large',
          text,
          width: 280,
        });
      })
      .catch(() => {
        if (active) setLoadErr('Could not load Google Sign-In button.');
      });
    return () => {
      active = false;
    };
  }, [clientId, text]);

  return (
    <div className="flex flex-col items-center gap-1.5">
      <div ref={hostRef} className="min-h-[44px] flex justify-center" />
      {loadErr && (
        <p role="alert" className="font-label text-[10px] font-bold uppercase text-poster-red text-center">
          {loadErr}
        </p>
      )}
    </div>
  );
}