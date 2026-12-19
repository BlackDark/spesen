import { SearchIcon, XIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { m } from "@/paraglide/messages";

export function ListFilterBar({
  query,
  onQueryChange,
  placeholder,
  year,
  years,
  onYearChange,
}: {
  query: string;
  onQueryChange: (q: string) => void;
  placeholder: string;
  year?: number;
  years: readonly number[];
  onYearChange: (year: number | undefined) => void;
}) {
  const yearOptions =
    year !== undefined && !years.includes(year) ? [year, ...years].sort((a, b) => b - a) : years;
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_auto] gap-2">
      <div className="relative min-w-0">
        <SearchIcon
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
        <Input
          type="search"
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
          placeholder={placeholder}
          aria-label={placeholder}
          className="pr-8 pl-9"
        />
        {query ? (
          <button
            type="button"
            onClick={() => onQueryChange("")}
            aria-label={m.filter_clear_search()}
            className="absolute top-1/2 right-1.5 inline-flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
          >
            <XIcon className="size-4" />
          </button>
        ) : null}
      </div>
      {yearOptions.length > 0 ? (
        <NativeSelect
          value={year !== undefined ? String(year) : ""}
          onChange={(e) => onYearChange(e.target.value ? Number(e.target.value) : undefined)}
          aria-label={m.filter_year_label()}
          className="w-32 sm:w-36"
        >
          <option value="">{m.filter_all_years()}</option>
          {yearOptions.map((y) => (
            <option key={y} value={String(y)}>
              {y}
            </option>
          ))}
        </NativeSelect>
      ) : null}
    </div>
  );
}

export function FilterEmpty({ onClear }: { onClear: () => void }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-4 py-8 text-center">
      <p className="text-sm text-muted-foreground">{m.filter_no_matches()}</p>
      <Button variant="outline" size="sm" onClick={onClear}>
        {m.filter_clear()}
      </Button>
    </div>
  );
}
