// Searchable Country Combobox — portaled dropdown, keyboard accessible,
// theme-harmonized. Lightweight country metadata only (no world-atlas JSON).
// Uses the shared portaled pattern (never clipped, closes on outside/Escape).
import { useRef, useState, useEffect, useCallback, type KeyboardEvent, type ChangeEvent } from "react";
import { Globe, ChevronDown, Check, X, Search } from "lucide-react";
import { createPortal } from "react-dom";

// Lightweight country metadata — single source of truth for picker.
// NEVER import world-atlas JSON here (keeps map in its own lazy chunk).
export interface Country {
  code: string;
  name: string;
  region: string;
}

export const COUNTRIES: Country[] = [
  { code: "BD", name: "Bangladesh", region: "Asia" },
  { code: "US", name: "United States", region: "Americas" },
  { code: "GB", name: "United Kingdom", region: "Europe" },
  { code: "DE", name: "Germany", region: "Europe" },
  { code: "SG", name: "Singapore", region: "Asia" },
  { code: "IN", name: "India", region: "Asia" },
  { code: "JP", name: "Japan", region: "Asia" },
  { code: "AU", name: "Australia", region: "Oceania" },
  { code: "CA", name: "Canada", region: "Americas" },
  { code: "FR", name: "France", region: "Europe" },
  { code: "NL", name: "Netherlands", region: "Europe" },
  { code: "AE", name: "United Arab Emirates", region: "Middle East" },
  { code: "CN", name: "China", region: "Asia" },
  { code: "BR", name: "Brazil", region: "Americas" },
  { code: "RU", name: "Russia", region: "Europe/Asia" },
  { code: "ZA", name: "South Africa", region: "Africa" },
  { code: "IT", name: "Italy", region: "Europe" },
  { code: "ES", name: "Spain", region: "Europe" },
  { code: "CH", name: "Switzerland", region: "Europe" },
  { code: "SE", name: "Sweden", region: "Europe" },
  { code: "NO", name: "Norway", region: "Europe" },
  { code: "FI", name: "Finland", region: "Europe" },
  { code: "PL", name: "Poland", region: "Europe" },
  { code: "TR", name: "Turkey", region: "Europe/Asia" },
  { code: "KR", name: "South Korea", region: "Asia" },
  { code: "ID", name: "Indonesia", region: "Asia" },
  { code: "MY", name: "Malaysia", region: "Asia" },
  { code: "TH", name: "Thailand", region: "Asia" },
  { code: "VN", name: "Vietnam", region: "Asia" },
  { code: "PH", name: "Philippines", region: "Asia" },
  { code: "PK", name: "Pakistan", region: "Asia" },
  { code: "LK", name: "Sri Lanka", region: "Asia" },
  { code: "NP", name: "Nepal", region: "Asia" },
  { code: "EG", name: "Egypt", region: "Africa" },
  { code: "NG", name: "Nigeria", region: "Africa" },
  { code: "KE", name: "Kenya", region: "Africa" },
  { code: "AR", name: "Argentina", region: "Americas" },
  { code: "MX", name: "Mexico", region: "Americas" },
  { code: "NZ", name: "New Zealand", region: "Oceania" },
  { code: "IE", name: "Ireland", region: "Europe" },
  { code: "PT", name: "Portugal", region: "Europe" },
  { code: "BE", name: "Belgium", region: "Europe" },
  { code: "AT", name: "Austria", region: "Europe" },
  { code: "DK", name: "Denmark", region: "Europe" },
  { code: "IL", name: "Israel", region: "Middle East" },
  { code: "SA", name: "Saudi Arabia", region: "Middle East" },
].sort((a, b) => a.name.localeCompare(b.name));

interface CountryPickerProps {
  value: string; // ISO alpha-2 code
  onChange: (code: string) => void;
  disabled?: boolean;
  ariaLabel?: string;
  className?: string;
}

export default function CountryPicker({
  value,
  onChange,
  disabled = false,
  ariaLabel = "Server country",
  className = "",
}: CountryPickerProps) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [highlightedIndex, setHighlightedIndex] = useState(-1);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const searchRef = useRef<HTMLInputElement>(null);

  const filtered = COUNTRIES.filter(
    (c) =>
      c.name.toLowerCase().includes(query.toLowerCase()) ||
      c.code.toLowerCase().includes(query.toLowerCase()) ||
      c.region.toLowerCase().includes(query.toLowerCase())
  );

  const selectedCountry = COUNTRIES.find((c) => c.code === value.toUpperCase());

  // Close on outside click
  useEffect(() => {
    function onDown(e: MouseEvent) {
      if (triggerRef.current?.contains(e.target as Node)) return;
      if (listRef.current?.contains(e.target as Node)) return;
      setOpen(false);
      setQuery("");
      setHighlightedIndex(-1);
    }
    if (open) document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [open]);

  // Focus search input when opened
  useEffect(() => {
    if (open) {
      setTimeout(() => searchRef.current?.focus(), 0);
    } else {
      setQuery("");
      setHighlightedIndex(-1);
    }
  }, [open]);

  // Keyboard navigation
  const onKeyDown = useCallback(
    (e: KeyboardEvent<HTMLButtonElement | HTMLInputElement | HTMLUListElement>) => {
      if (!open && (e.key === "ArrowDown" || e.key === "Enter" || e.key === " ")) {
        e.preventDefault();
        setOpen(true);
        return;
      }
      if (!open) return;

      switch (e.key) {
        case "Escape":
          setOpen(false);
          triggerRef.current?.focus();
          break;
        case "ArrowDown":
          e.preventDefault();
          setHighlightedIndex((i) => Math.min(i + 1, filtered.length - 1));
          break;
        case "ArrowUp":
          e.preventDefault();
          setHighlightedIndex((i) => Math.max(i - 1, -1));
          break;
        case "Enter":
          e.preventDefault();
          if (highlightedIndex >= 0 && filtered[highlightedIndex]) {
            onChange(filtered[highlightedIndex].code);
            setOpen(false);
          }
          break;
        case "Tab":
          setOpen(false);
          break;
      }
    },
    [open, filtered, highlightedIndex, onChange]
  );

  const selectCountry = (code: string) => {
    onChange(code);
    setOpen(false);
  };

  const clearSearch = () => {
    setQuery("");
    searchRef.current?.focus();
  };

  const portalContent = (
    <ul
      ref={listRef}
      role="listbox"
      aria-label="Countries"
      className="ad-pop-in fixed z-50 w-[340px] max-h-[320px] overflow-y-auto rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] shadow-xl divide-y divide-[var(--border-subtle)]"
      style={{
        top: triggerRef.current?.getBoundingClientRect().bottom ?? 0,
        left: triggerRef.current?.getBoundingClientRect().left ?? 0,
      }}
    >
      <li className="p-2 sticky top-0 bg-[var(--canvas-surface)] z-10">
        <div className="relative">
          <Search size={14} strokeWidth={1.75} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-tertiary shrink-0" />
          <input
            ref={searchRef}
            type="search"
            placeholder="Search country or code (e.g. Bangladesh, BD, Germany)…"
            value={query}
            onChange={(e: ChangeEvent<HTMLInputElement>) => {
              setQuery(e.target.value);
              setHighlightedIndex(-1);
            }}
            onKeyDown={onKeyDown}
            className="w-full h-9 pl-9 pr-8 rounded-lg hairline bg-input text-[13px] text-primary placeholder:text-tertiary outline-none focus:border-accent focus:ring-2 focus:ring-accent/25"
            aria-label="Filter countries"
          />
          {query && (
            <button
              type="button"
              onClick={clearSearch}
              className="micro absolute right-2 top-1/2 -translate-y-1/2 w-6 h-6 grid place-items-center rounded-md text-tertiary hover:text-primary hover:bg-white/5"
              aria-label="Clear search"
            >
              <X size={12} strokeWidth={1.75} />
            </button>
          )}
        </div>
      </li>
      {filtered.length === 0 ? (
        <li className="px-3 py-4 text-center text-[13px] text-tertiary">No countries match</li>
      ) : (
        filtered.map((c, i) => (
          <li
            key={c.code}
            role="option"
            aria-selected={c.code === value.toUpperCase()}
            onMouseEnter={() => setHighlightedIndex(i)}
            onClick={() => selectCountry(c.code)}
            className={`px-3 py-2.5 flex items-center gap-3 cursor-pointer transition-colors ${
              i === highlightedIndex
                ? "bg-[var(--accent-soft,rgba(20,184,166,0.12))]"
                : "hover:bg-white/5"
            }`}
          >
            <span className="text-[13.5px] font-medium text-primary truncate flex-1 min-w-0">
              {c.name}
            </span>
            <span
              className="shrink-0 px-2 py-0.5 rounded-md text-[11px] font-semibold uppercase tracking-wider bg-[var(--accent-soft,rgba(20,184,166,0.12))] text-[var(--accent)]"
            >
              {c.code}
            </span>
            {c.code === value.toUpperCase() && (
              <Check size={14} strokeWidth={2} className="text-[var(--accent)] shrink-0 ml-auto" />
            )}
          </li>
        ))
      )}
    </ul>
  );

  return (
    <div className={`w-full ${className}`}>
      <button
        ref={triggerRef}
        type="button"
        disabled={disabled}
        onClick={() => setOpen(!open)}
        onKeyDown={onKeyDown}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        className="flex items-center gap-2 w-full h-10 px-3.5 rounded-lg hairline bg-input text-[14px] text-primary placeholder:text-tertiary outline-none focus:border-accent focus:ring-2 focus:ring-accent/25 transition-colors disabled:opacity-50 disabled:cursor-not-allowed justify-between"
      >
        <span className="flex items-center gap-2 min-w-0 flex-1">
          <Globe size={15} strokeWidth={1.75} className="text-tertiary shrink-0" />
          <span className="truncate font-medium">{selectedCountry?.name ?? "Select country"}</span>
        </span>
        <span
          className="shrink-0 px-2 py-0.5 rounded-md text-[11px] font-semibold uppercase tracking-wider bg-[var(--accent-soft,rgba(20,184,166,0.12))] text-[var(--accent)]"
        >
          {value.toUpperCase() || "—"}
        </span>
        <ChevronDown
          size={14}
          strokeWidth={1.75}
          className={`text-tertiary shrink-0 transition-transform ${open ? "rotate-180" : ""}`}
        />
      </button>
      {open && createPortal(portalContent, document.body)}
    </div>
  );
}