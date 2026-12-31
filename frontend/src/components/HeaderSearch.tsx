// HeaderSearch (Phase 6C mobile-first) — the desktop >= md inline search
// pill, split out of AppHeader to keep both files within the 300-line
// budget. Below md the ONE 36x36 Search icon lives in the AppHeader right
// cluster and opens the CommandPalette directly. Pure DOM, zero images.
interface HeaderSearchProps {
  paletteOpen: boolean;
  onOpen: () => void;
}

export default function HeaderSearch({ paletteOpen, onOpen }: HeaderSearchProps) {
  return (
    <div className="hidden md:block flex-1 max-w-[440px] min-w-0 mx-auto">
      <div className="relative">
        <input
          readOnly
          autoComplete="off"
          role="combobox"
          aria-expanded={paletteOpen ? "true" : "false"}
          aria-haspopup="listbox"
          aria-label="Search files, folders, and more"
          placeholder="Search files, folders, and more…"
          data-header-search="true"
          className="w-full h-8 pl-3 pr-[70px] rounded-lg border border-white/15 bg-white/10 text-[12.5px] text-white placeholder:text-white/55 focus:outline-none focus:border-white/35 cursor-pointer"
          onClick={onOpen}
          onFocus={onOpen}
        />
        <span className="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1 pointer-events-none">
          <kbd className="px-1.5 py-0.5 text-[10.5px] font-semibold rounded bg-white/[0.12] border border-white/20 text-white/85 leading-none">Ctrl</kbd>
          <kbd className="px-1.5 py-0.5 text-[10.5px] font-semibold rounded bg-white/[0.12] border border-white/20 text-white/85 leading-none">K</kbd>
        </span>
      </div>
    </div>
  );
}