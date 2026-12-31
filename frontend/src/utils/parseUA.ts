// Lightweight pure-TS User-Agent parser for the Active Sessions list.
// Turns raw UA strings into human cards: device kind + "Chrome on Windows",
// "Firefox on Linux", "Safari on macOS", "CLI / API Client (curl)", etc.
// Zero dependencies; the raw UA stays available for the title tooltip.

export type DeviceKind = "desktop" | "mobile" | "cli";

export interface ParsedUA {
  kind: DeviceKind;
  title: string;
  raw: string;
}

const CLI_CLIENTS: { test: RegExp; name: string }[] = [
  { test: /^curl\//i, name: "curl" },
  { test: /^wget\//i, name: "wget" },
  { test: /^httpie\//i, name: "httpie" },
  { test: /^python-requests\//i, name: "python-requests" },
  { test: /^python-urllib\//i, name: "python-urllib" },
  { test: /^go-http-client\//i, name: "Go HTTP client" },
  { test: /^node-fetch\//i, name: "node-fetch" },
  { test: /^axios\//i, name: "axios" },
  { test: /^postmanruntime\//i, name: "Postman" },
  { test: /^insomnia\//i, name: "Insomnia" },
  { test: /^(okhttp|dart|java|libwww-perl)\//i, name: "API client" },
];

function detectCli(raw: string): string | null {
  for (const c of CLI_CLIENTS) {
    if (c.test.test(raw)) return c.name;
  }
  return null;
}

function detectBrowser(raw: string): string | null {
  if (/Edg\//i.test(raw)) return "Edge";
  if (/OPR\//i.test(raw)) return "Opera";
  if (/Firefox\//i.test(raw)) return "Firefox";
  if (/Chrome\//i.test(raw) && !/Chromium\//i.test(raw)) return "Chrome";
  if (/Chromium\//i.test(raw)) return "Chromium";
  if (/Safari\//i.test(raw) && /Version\//i.test(raw)) return "Safari";
  if (/Safari\//i.test(raw) && !/Chrome\//i.test(raw)) return "Safari";
  return null;
}

function detectOS(raw: string): string | null {
  if (/iPhone|iPad|iPod/i.test(raw)) return "iOS";
  if (/Android/i.test(raw)) return "Android";
  if (/Windows NT|Windows/i.test(raw)) return "Windows";
  if (/Macintosh|Mac OS X/i.test(raw)) return "macOS";
  if (/CrOS/i.test(raw)) return "ChromeOS";
  if (/Linux|X11/i.test(raw)) return "Linux";
  return null;
}

/** Parse a raw User-Agent header into a human-readable card label. */
export function parseUserAgent(ua: string | null | undefined): ParsedUA {
  const raw = (ua || "").trim();
  if (!raw) return { kind: "desktop", title: "Unknown device", raw };

  const cli = detectCli(raw);
  if (cli) {
    return {
      kind: "cli",
      title: cli === "curl" ? "CLI / API Client (curl)" : `CLI / API Client (${cli})`,
      raw,
    };
  }

  const browser = detectBrowser(raw);
  const os = detectOS(raw);
  const mobile = /iPhone|iPad|iPod|Android|Mobile/i.test(raw);
  const kind: DeviceKind = mobile ? "mobile" : "desktop";

  let title = "Web browser";
  if (browser && os) title = `${browser} on ${os}`;
  else if (browser) title = browser;
  else if (os) title = `Browser on ${os}`;

  return { kind, title, raw };
}
