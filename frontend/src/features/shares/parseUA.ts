// parseUA.ts — tiny human-friendly user-agent parser for the share
// analytics log ("Chrome on Windows", "Safari on iPhone"). Zero deps.

/** "Mozilla/5.0 … Chrome/120 … Windows NT" → "Chrome on Windows". */
export function parseUA(ua: string): string {
  if (!ua) return "Unknown device";
  const browser =
    match(ua, [
      [/edg\//i, "Edge"],
      [/opr\/|opera/i, "Opera"],
      [/firefox|fxios/i, "Firefox"],
      [/chrome|crios/i, "Chrome"],
      [/safari/i, "Safari"],
      [/curl/i, "curl"],
      [/wget/i, "wget"],
    ]) ?? "Browser";
  const platform =
    match(ua, [
      [/windows nt/i, "Windows"],
      [/iphone|ios/i, "iPhone"],
      [/ipad|ipod/i, "iPad"],
      [/android/i, "Android"],
      [/mac os x|macintosh/i, "macOS"],
      [/cros/i, "ChromeOS"],
      [/linux/i, "Linux"],
    ]) ?? "Unknown device";
  return `${browser} on ${platform}`;
}

function match(ua: string, patterns: [RegExp, string][]): string | null {
  for (const [re, name] of patterns) {
    if (re.test(ua)) return name;
  }
  return null;
}