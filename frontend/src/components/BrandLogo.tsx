// AetherDrive brand mark. When the administrator uploaded a custom logo
// (GET /auth/status → has_custom_logo + logo_url) it renders that image and
// falls back to the built-in two-color geometric emblem on load error.
import { useEffect, useState } from "react";
import { useAuth } from "../stores/auth";

interface BrandLogoProps {
  size?: number;
  className?: string;
}

export default function BrandLogo({ size = 32, className = "" }: BrandLogoProps) {
  const { status } = useAuth();
  const url = status?.has_custom_logo ? status.logo_url : "";
  const siteName = status?.site_name ?? "AetherDrive";
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [url]);

  if (url && !failed) {
    return (
      <img
        src={url}
        alt={siteName}
        width={size}
        height={size}
        onError={() => setFailed(true)}
        className={`object-contain shrink-0 ${className}`}
        style={{ width: size, height: size }}
      />
    );
  }

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
      className={`shrink-0 ${className}`}
    >
      {/* Left faceted prism leg — accent primary facet */}
      <path d="M15.35 3.2 3.6 27.2h5.75l6-13.9V3.2Z" fill="var(--accent, #14B8A6)" />
      {/* Right faceted prism leg — crisp white secondary facet */}
      <path d="M16.65 3.2 28.4 27.2h-5.75l-6-13.9V3.2Z" fill="#FFFFFF" />
      {/* Upward cloud-link chevron nested inside the vault */}
      <path
        d="m11.7 22.1 4.3-4.2 4.3 4.2"
        stroke="var(--accent, #14B8A6)"
        strokeWidth="2.3"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
