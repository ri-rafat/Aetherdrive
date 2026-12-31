// AppAuthGate (extracted from App.tsx for the 300-line budget): signed-out
// entry — ResetLinkPage for /reset/{token}, ForgotPasswordPage for the
// recovery flows, RegisterPage when requested, else LoginPage.
import { useEffect, useState } from "react";
import LoginPage from "../features/auth/LoginPage";
import RegisterPage from "../features/auth/RegisterPage";
import ForgotPasswordPage from "../features/auth/ForgotPasswordPage";
import ResetLinkPage from "../features/auth/ResetLinkPage";
import type { AuthStatus } from "../api/types";

interface Props {
  mode: "login" | "register";
  status: AuthStatus | null;
  onRegister: () => void;
  onBackToLogin: () => void;
}

function resetTokenFromPath(): string {
  if (typeof window === "undefined") return "";
  const p = window.location.pathname || "";
  if (!p.startsWith("/reset/")) return "";
  return decodeURIComponent(p.slice("/reset/".length)).replace(/\/+$/, "");
}

export default function AppAuthGate({ mode, status, onRegister, onBackToLogin }: Props) {
  const [view, setView] = useState<"login" | "register" | "forgot">(mode);
  useEffect(() => setView(mode), [mode]);

  const siteName = status?.site_name ?? "AetherDrive";
  const token = resetTokenFromPath();
  if (token) {
    return <ResetLinkPage token={token} siteName={siteName} policy={status?.policy} />;
  }
  if (view === "forgot") {
    return (
      <ForgotPasswordPage
        siteName={siteName}
        policy={status?.policy}
        smtpEnabled={!!status?.smtp_enabled}
        onBackToLogin={() => {
          setView("login");
          onBackToLogin();
        }}
      />
    );
  }
  if (view === "register" && status?.allow_registration) {
    return (
      <RegisterPage
        siteName={siteName}
        requireApproval={status.require_admin_approval ?? false}
        policy={status.policy}
        onBackToLogin={onBackToLogin}
      />
    );
  }
  return (
    <LoginPage
      siteName={siteName}
      allowRegistration={status?.allow_registration ?? false}
      onRegister={onRegister}
      onForgot={() => setView("forgot")}
    />
  );
}
