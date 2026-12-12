import { useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { InformesTable, type InformeRow } from "./InformesTable";

type Props = {
  rows: InformeRow[];
  formatDay: (isoDate: string) => string;
  formatMoney: (value: number) => string;
  /** Informes keeps year filter; Próximos hides it. Default true. */
  showYearFilter?: boolean;
  /**
   * Pendientes / Próximos: Descargar → Airbnb pending Excel upload.
   * Targets SQLite `proximas` only (never Pagado/transactions).
   */
  showCargar?: boolean;
  /** Called with the pending .xlsx; parent posts to /api/proximas. */
  onPendingFile?: (file: File) => Promise<void>;
  /** Show Airbnb Tipo column (Pendientes). */
  showTransactionType?: boolean;
  /** Show Airbnb Estado column (Pendientes). */
  showStatus?: boolean;
};

const MONTH_NAMES = [
  "enero",
  "febrero",
  "marzo",
  "abril",
  "mayo",
  "junio",
  "julio",
  "agosto",
  "septiembre",
  "octubre",
  "noviembre",
  "diciembre",
] as const;

const YEAR_OPTIONS = [2025, 2026, 2027, 2028] as const;

function monthBounds(
  year: number,
  monthIndex: number,
): { start: string; end: string } {
  const start = new Date(Date.UTC(year, monthIndex, 1));
  const end = new Date(Date.UTC(year, monthIndex + 1, 0));
  const iso = (d: Date) => d.toISOString().slice(0, 10);
  return { start: iso(start), end: iso(end) };
}

function rowYear(row: InformeRow): number {
  return Number(row.date.slice(0, 4));
}

function rowMonthIndex(row: InformeRow): number {
  return Number(row.date.slice(5, 7)) - 1;
}

function matchesSearch(row: InformeRow, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  return (
    row.reservationCode.toLowerCase().includes(q) ||
    row.guest.toLowerCase().includes(q)
  );
}

export function InformesPanel({
  rows,
  formatDay,
  formatMoney,
  showYearFilter = true,
  showCargar = false,
  onPendingFile,
  showTransactionType = false,
  showStatus = false,
}: Props) {
  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [selectedYear, setSelectedYear] = useState<number | null>(null);
  const [selectedMonth, setSelectedMonth] = useState<number | null>(null);
  const [yearModalOpen, setYearModalOpen] = useState(false);
  const [monthModalOpen, setMonthModalOpen] = useState(false);
  const [cargarError, setCargarError] = useState<string | null>(null);
  const [cargarBusy, setCargarBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  const filtered = useMemo(() => {
    return rows.filter((row) => {
      if (showYearFilter) {
        if (selectedYear !== null && rowYear(row) !== selectedYear) return false;
        if (selectedMonth !== null) {
          if (selectedYear === null) return false;
          const { start, end } = monthBounds(selectedYear, selectedMonth);
          if (row.date < start || row.date > end) return false;
        }
      } else if (selectedMonth !== null) {
        // Próximos: Mes filters by calendar month across years (no Año control).
        if (rowMonthIndex(row) !== selectedMonth) return false;
      }
      return matchesSearch(row, query);
    });
  }, [rows, selectedYear, selectedMonth, query, showYearFilter]);

  const visibleTotal = useMemo(
    () => filtered.reduce((sum, row) => sum + row.total, 0),
    [filtered],
  );

  const yearActive = showYearFilter && selectedYear !== null;
  const monthActive = selectedMonth !== null;

  function clearAllPeriod() {
    setSelectedYear(null);
    setSelectedMonth(null);
  }

  function applyYear(year: number) {
    setSelectedYear(year);
    setYearModalOpen(false);
  }

  function clearYearFilter() {
    setSelectedYear(null);
    setSelectedMonth(null);
    setYearModalOpen(false);
  }

  function applyMonth(monthIndex: number) {
    if (showYearFilter) {
      // Si no hay año seleccionado y el usuario elige un mes, ese mes
      // corresponde al año actual (2026). Con año elegido, el mes se
      // aplica dentro de ese año.
      const year = selectedYear ?? 2026;
      setSelectedYear(year);
    }
    setSelectedMonth(monthIndex);
    setMonthModalOpen(false);
  }

  function clearMonthFilter() {
    setSelectedMonth(null);
    setMonthModalOpen(false);
  }

  async function handlePendingFile(file: File | undefined) {
    if (!file || !onPendingFile) return;
    setCargarBusy(true);
    setCargarError(null);
    try {
      await onPendingFile(file);
      clearAllPeriod();
      setQuery("");
    } catch (err: unknown) {
      setCargarError(
        err instanceof Error
          ? err.message
          : "No se pudo cargar el Excel pending",
      );
    } finally {
      setCargarBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  const yearModal =
    showYearFilter && yearModalOpen && typeof document !== "undefined"
      ? createPortal(
          <>
            <div
              className="month-modal-backdrop"
              role="presentation"
              onClick={() => setYearModalOpen(false)}
            />
            <div
              className="month-modal"
              role="dialog"
              aria-modal="true"
              aria-labelledby="year-modal-title"
            >
              <div className="month-modal-head">
                <h3 id="year-modal-title">Elegir año</h3>
                <button
                  type="button"
                  className="month-modal-close"
                  aria-label="Cerrar"
                  onClick={() => setYearModalOpen(false)}
                >
                  ×
                </button>
              </div>

              <div className="year-grid" role="listbox" aria-label="Años">
                {YEAR_OPTIONS.map((year) => (
                  <button
                    key={year}
                    type="button"
                    role="option"
                    aria-selected={selectedYear === year}
                    className={`month-cell${selectedYear === year ? " is-active" : ""}`}
                    onClick={() => applyYear(year)}
                  >
                    {year}
                  </button>
                ))}
              </div>

              <button
                type="button"
                className="month-clear"
                onClick={clearYearFilter}
              >
                Limpiar filtro
              </button>
            </div>
          </>,
          document.body,
        )
      : null;

  const monthModal =
    monthModalOpen && typeof document !== "undefined"
      ? createPortal(
          <>
            <div
              className="month-modal-backdrop"
              role="presentation"
              onClick={() => setMonthModalOpen(false)}
            />
            <div
              className="month-modal"
              role="dialog"
              aria-modal="true"
              aria-labelledby="month-modal-title"
            >
              <div className="month-modal-head">
                <h3 id="month-modal-title">Elegir mes</h3>
                <button
                  type="button"
                  className="month-modal-close"
                  aria-label="Cerrar"
                  onClick={() => setMonthModalOpen(false)}
                >
                  ×
                </button>
              </div>

              <div className="month-grid" role="listbox" aria-label="Meses">
                {MONTH_NAMES.map((name, monthIndex) => {
                  const active = selectedMonth === monthIndex;
                  return (
                    <button
                      key={name}
                      type="button"
                      role="option"
                      aria-selected={active}
                      className={`month-cell${active ? " is-active" : ""}`}
                      onClick={() => applyMonth(monthIndex)}
                    >
                      {name}
                    </button>
                  );
                })}
              </div>

              <button
                type="button"
                className="month-clear"
                onClick={clearMonthFilter}
              >
                Limpiar filtro
              </button>
            </div>
          </>,
          document.body,
        )
      : null;

  return (
    <div className="informes-layout">
      <section
        className="block informes-table-card"
        aria-labelledby="informes-title"
      >
        <div className="block-head informes-head">
          <h2 id="informes-title">{filtered.length} registros</h2>
          <div className="informes-head-actions">
            <div className="filter-pills" role="group" aria-label="Periodo">
              <button
                type="button"
                className={`filter-pill${
                  !yearActive && !monthActive ? " is-active" : ""
                }`}
                aria-pressed={!yearActive && !monthActive}
                onClick={clearAllPeriod}
              >
                Todos
              </button>
              {showYearFilter ? (
                <button
                  type="button"
                  className={`filter-pill${yearActive ? " is-active" : ""}`}
                  aria-pressed={yearActive}
                  aria-haspopup="dialog"
                  onClick={() => setYearModalOpen(true)}
                >
                  {yearActive ? String(selectedYear) : "Año"}
                </button>
              ) : null}
              <button
                type="button"
                className={`filter-pill${monthActive ? " is-active" : ""}`}
                aria-pressed={monthActive}
                aria-haspopup="dialog"
                onClick={() => setMonthModalOpen(true)}
              >
                {monthActive ? MONTH_NAMES[selectedMonth!] : "Mes"}
              </button>
            </div>
            <button
              type="button"
              className={`search-fab${searchOpen ? " is-open" : ""}`}
              aria-label={searchOpen ? "Ocultar búsqueda" : "Buscar"}
              aria-expanded={searchOpen}
              onClick={() => setSearchOpen((v) => !v)}
            >
              <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden>
                <circle
                  cx="11"
                  cy="11"
                  r="6.5"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                />
                <path
                  d="M16.2 16.2 L20 20"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                />
              </svg>
            </button>
            {showCargar ? (
              <>
                <button
                  type="button"
                  className="cargar-btn"
                  disabled={cargarBusy}
                  title="Excel Airbnb pending (carpeta Descargar) → solo Pendientes / proximas"
                  onClick={() => fileRef.current?.click()}
                >
                  {cargarBusy ? "Cargando…" : "Cargar"}
                </button>
                <input
                  ref={fileRef}
                  type="file"
                  accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                  hidden
                  onChange={(e) => void handlePendingFile(e.target.files?.[0])}
                />
              </>
            ) : null}
          </div>
        </div>

        {searchOpen ? (
          <div className="informes-filters" role="search">
            <label className="informes-search">
              <span className="visually-hidden">
                Buscar por código de reserva o huésped
              </span>
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Buscar código o huésped"
                autoFocus
              />
            </label>
          </div>
        ) : null}

        {cargarError ? <p className="status error">{cargarError}</p> : null}

        <InformesTable
          rows={filtered}
          formatDay={formatDay}
          formatMoney={formatMoney}
          showTransactionType={showTransactionType}
          showStatus={showStatus}
        />
      </section>

      <aside className="informes-total" aria-live="polite">
        <span>Total</span>
        <strong>{formatMoney(visibleTotal)}</strong>
      </aside>

      {yearModal}
      {monthModal}
    </div>
  );
}
