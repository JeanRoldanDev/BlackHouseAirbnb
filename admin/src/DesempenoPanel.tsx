import { useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { Carga, Transaccion } from "./api";
import { isPagado, todayISO } from "./pagoSplit";

type Vista = "mensual" | "anual";

type PeriodPoint = {
  key: string;
  label: string;
  title: string;
  pagado: number;
  proximos: number;
  carga: number;
};

const MONTHS = [
  { key: "abr", month: 4, label: "abr", name: "abril" },
  { key: "may", month: 5, label: "may", name: "mayo" },
  { key: "jun", month: 6, label: "jun", name: "junio" },
  { key: "jul", month: 7, label: "jul", name: "julio" },
  { key: "ago", month: 8, label: "ago", name: "agosto" },
  { key: "sept", month: 9, label: "sept", name: "septiembre" },
  { key: "oct", month: 10, label: "oct", name: "octubre" },
  { key: "nov", month: 11, label: "nov", name: "noviembre" },
  { key: "dic", month: 12, label: "dic", name: "diciembre" },
] as const;

function round2(n: number): number {
  return Math.round(n * 100) / 100;
}

function isoParts(iso: string): { year: number; month: number } | null {
  const match = /^(\d{4})-(\d{2})/.exec(iso);
  if (!match) return null;
  return { year: Number(match[1]), month: Number(match[2]) };
}

function inPeriod(row: Transaccion, year: number, month?: number): boolean {
  const parts = isoParts(row.fechaInicio);
  if (!parts || parts.year !== year) return false;
  if (month !== undefined && parts.month !== month) return false;
  return true;
}

function sumValor(rows: Transaccion[]): number {
  return rows.reduce((sum, row) => sum + row.valorPagado, 0);
}

function buildMonthly(
  transacciones: Transaccion[],
  proximosRows: Transaccion[],
  cargas: Carga[],
  year: number,
  today: string,
): PeriodPoint[] {
  return MONTHS.map((month) => {
    const pagado = sumValor(
      transacciones.filter(
        (row) => inPeriod(row, year, month.month) && isPagado(row, today),
      ),
    );
    const proximos = sumValor(
      proximosRows.filter((row) => inPeriod(row, year, month.month)),
    );
    const carga = cargas.reduce((sum, item) => {
      const parts = isoParts(item.fecha);
      if (!parts || parts.year !== year || parts.month !== month.month) return sum;
      return sum + item.total;
    }, 0);
    return {
      key: month.key,
      label: month.label,
      title: `${month.name} de ${year}`,
      pagado: round2(pagado),
      proximos: round2(proximos),
      carga: round2(carga),
    };
  });
}

function buildYearly(
  transacciones: Transaccion[],
  proximosRows: Transaccion[],
  cargas: Carga[],
  endYear: number,
  today: string,
): PeriodPoint[] {
  const years: PeriodPoint[] = [];
  for (let year = endYear - 11; year <= endYear; year++) {
    const pagado = sumValor(
      transacciones.filter((row) => inPeriod(row, year) && isPagado(row, today)),
    );
    const proximos = sumValor(proximosRows.filter((row) => inPeriod(row, year)));
    const carga = cargas.reduce((sum, item) => {
      const parts = isoParts(item.fecha);
      if (!parts || parts.year !== year) return sum;
      return sum + item.total;
    }, 0);
    years.push({
      key: String(year),
      label: String(year),
      title: `año ${year}`,
      pagado: round2(pagado),
      proximos: round2(proximos),
      carga: round2(carga),
    });
  }
  return years;
}

function periodTotal(p: PeriodPoint): number {
  return round2(p.pagado + p.proximos);
}

type BarRow = { row: Transaccion; paid: boolean; key: string };

function transactionsForBar(
  transacciones: Transaccion[],
  proximosRows: Transaccion[],
  vista: Vista,
  selectedKey: string,
  year: number,
  today: string,
): BarRow[] {
  const month = MONTHS.find((item) => item.key === selectedKey)?.month;
  const match = (row: Transaccion) => {
    const parts = isoParts(row.fechaInicio);
    if (!parts) return false;
    if (vista === "anual") return parts.year === Number(selectedKey);
    return parts.year === year && parts.month === month;
  };
  const paid = transacciones
    .filter((row) => match(row) && isPagado(row, today))
    .map((row) => ({ row, paid: true, key: `pagado-${row.id}` }));
  const upcoming = proximosRows
    .filter(match)
    .map((row) => ({ row, paid: false, key: `proximos-${row.id}` }));
  return [...paid, ...upcoming].sort((a, b) =>
    a.row.fechaInicio.localeCompare(b.row.fechaInicio),
  );
}

function formatAxisUsd(n: number): string {
  if (n >= 1000) {
    const k = n / 1000;
    const label = Number.isInteger(k) ? `${k}` : k.toFixed(1);
    return `$${label} K USD`;
  }
  return `$${n} USD`;
}

function formatMoneyUsd(n: number, withCode = false): string {
  const amount = new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(n);
  return withCode ? `${amount} USD` : amount;
}

const Y_AXIS_HEADROOM = 1.14;

/** 5 Y labels → 4 adaptive intervals (ref: $0/$300/$600/$900/$1.2K). */
function yTicks(max: number): number[] {
  const padded = Math.max(max, 1) * Y_AXIS_HEADROOM;
  const grain = padded >= 5000 ? 100 : 50;
  const step = Math.max(grain, Math.ceil(padded / 4 / grain) * grain);
  return [0, step, step * 2, step * 3, step * 4];
}

function barHeightPct(value: number, chartMax: number): number {
  if (value <= 0) return 0;
  return Math.max(2, (value / chartMax) * 100);
}

type TipState = {
  point: PeriodPoint;
  x: number;
  y: number;
};

type Props = {
  transacciones: Transaccion[];
  proximos: Transaccion[];
  cargas: Carga[];
};

export function DesempenoPanel({ transacciones, proximos, cargas }: Props) {
  const today = todayISO();
  const year = Number(today.slice(0, 4));
  const month = Number(today.slice(5, 7));
  const currentMonthKey =
    MONTHS.find((item) => item.month === month)?.key ?? "dic";

  const [vista, setVista] = useState<Vista>("mensual");
  const [vistaOpen, setVistaOpen] = useState(false);
  const [selectedKey, setSelectedKey] = useState<string>(currentMonthKey);
  const [tip, setTip] = useState<TipState | null>(null);
  const chartPlotRef = useRef<HTMLDivElement | null>(null);

  const monthly = useMemo(
    () => buildMonthly(transacciones, proximos, cargas, year, today),
    [transacciones, proximos, cargas, year, today],
  );
  const yearly = useMemo(
    () => buildYearly(transacciones, proximos, cargas, year, today),
    [transacciones, proximos, cargas, year, today],
  );
  const series = vista === "mensual" ? monthly : yearly;
  const maxValue = useMemo(
    () => Math.max(1, ...series.flatMap((p) => [p.pagado, p.proximos])),
    [series],
  );
  const ticks = useMemo(() => yTicks(maxValue), [maxValue]);
  const chartMax = ticks[ticks.length - 1] ?? maxValue;

  const selected =
    series.find((p) => p.key === selectedKey) ?? series[series.length - 1]!;
  const selectedRows = useMemo(
    () => transactionsForBar(transacciones, proximos, vista, selected.key, year, today),
    [transacciones, proximos, vista, selected.key, year, today],
  );

  /** Tip ORIGINATES at chart plot bottom-center, then follows mouse.
   *  tip.x/y = viewport anchor at tip bottom-center (CSS translate -50%/-100%). */
  function tipAtChartBottomCenter(point: PeriodPoint) {
    const plot = chartPlotRef.current;
    if (!plot) {
      setTip({ point, x: 0, y: 0 });
      return;
    }
    const r = plot.getBoundingClientRect();
    setTip({
      point,
      x: r.left + r.width / 2,
      y: r.bottom - 8,
    });
  }

  function followTip(point: PeriodPoint, clientX: number, clientY: number) {
    setTip({ point, x: clientX, y: clientY - 12 });
  }

  return (
    <div className="desempeno">
      <header className="desempeno-top">
        <h1>Desempeño</h1>
        <div className="desempeno-icon-row" aria-hidden>
          <button type="button" className="desempeno-icon-btn" tabIndex={-1}>
            <svg viewBox="0 0 24 24" width="18" height="18">
              <path
                d="M12 5v10M8 11l4 4 4-4M5 19h14"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>
          <button type="button" className="desempeno-icon-btn" tabIndex={-1}>
            <svg viewBox="0 0 24 24" width="18" height="18">
              <circle cx="12" cy="12" r="7" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path
                d="M12 9v3.2M12 15.2h.01"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
              />
            </svg>
          </button>
        </div>
      </header>

      <section className="desempeno-card" aria-labelledby="resumen-title">
        <div className="desempeno-card-head">
          <div className="desempeno-card-head-left">
            <h2 id="resumen-title">Resumen</h2>
            <div className="vista-wrap">
              <button
                type="button"
                className="vista-trigger"
                aria-haspopup="listbox"
                aria-expanded={vistaOpen}
                onClick={() => setVistaOpen((v) => !v)}
              >
                {vista === "mensual" ? "Vista mensual" : "Vista anual"}
                <span aria-hidden>▾</span>
              </button>
              {vistaOpen ? (
                <ul className="vista-menu" role="listbox" aria-label="Vista">
                  <li>
                    <button
                      type="button"
                      role="option"
                      aria-selected={vista === "mensual"}
                      onClick={() => {
                        setVista("mensual");
                        setSelectedKey(currentMonthKey);
                        setVistaOpen(false);
                        setTip(null);
                      }}
                    >
                      Vista mensual
                    </button>
                  </li>
                  <li>
                    <button
                      type="button"
                      role="option"
                      aria-selected={vista === "anual"}
                      onClick={() => {
                        setVista("anual");
                        setSelectedKey(String(year));
                        setVistaOpen(false);
                        setTip(null);
                      }}
                    >
                      Vista anual
                    </button>
                  </li>
                </ul>
              ) : null}
            </div>
          </div>
          <div className="desempeno-card-tools" aria-hidden>
            <button type="button" className="desempeno-icon-btn" tabIndex={-1}>
              <svg viewBox="0 0 24 24" width="18" height="18">
                <rect x="4" y="4" width="7" height="7" rx="1.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
                <rect x="13" y="4" width="7" height="7" rx="1.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
                <rect x="4" y="13" width="7" height="7" rx="1.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
                <rect x="13" y="13" width="7" height="7" rx="1.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
              </svg>
            </button>
            <button type="button" className="desempeno-icon-btn" tabIndex={-1}>
              <svg viewBox="0 0 24 24" width="18" height="18">
                <path
                  d="M4 8h11M15 8a2.2 2.2 0 1 0 4.4 0A2.2 2.2 0 0 0 15 8M4 16h7M11 16a2.2 2.2 0 1 0 4.4 0A2.2 2.2 0 0 0 11 16M20 16h-4.6"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                />
              </svg>
            </button>
          </div>
        </div>

        <div
          className="income-chart"
          role="img"
          aria-label="Gráfico de ingresos Pagado y Próximos"
        >
          <div className="income-chart-plot" ref={chartPlotRef}>
            <div
              className={`income-bars-wrap${vista === "anual" ? " is-anual" : ""}`}
            >
              <div className="income-grid" aria-hidden>
                {ticks.map((t) => (
                  <div key={t} className="income-grid-line" />
                ))}
              </div>
              <div className="income-bars">
                {series.map((point) => {
                  const active = point.key === selected.key;
                  const pagadoH = barHeightPct(point.pagado, chartMax);
                  const proximosH = barHeightPct(point.proximos, chartMax);
                  const hasPair = pagadoH > 0 && proximosH > 0;
                  return (
                    <button
                      key={point.key}
                      type="button"
                      className={`income-bar-col${active ? " is-active" : ""}${hasPair ? " has-pair" : ""}`}
                      style={{
                        width: hasPair
                          ? "var(--income-pair-width)"
                          : "var(--income-col-width)",
                      }}
                      onClick={() => setSelectedKey(point.key)}
                      onMouseEnter={() => tipAtChartBottomCenter(point)}
                      onMouseMove={(e) =>
                        followTip(point, e.clientX, e.clientY)
                      }
                      onMouseLeave={() => setTip(null)}
                      onFocus={() => tipAtChartBottomCenter(point)}
                      onBlur={() => setTip(null)}
                      aria-pressed={active}
                      aria-label={`${point.label}: Pagado ${formatMoneyUsd(point.pagado)}, Próximos ${formatMoneyUsd(point.proximos, true)}, Total ${formatMoneyUsd(periodTotal(point), true)}`}
                    >
                      <span
                        className="income-bar-track"
                        style={{
                          width: hasPair
                            ? "var(--income-pair-width)"
                            : "var(--income-bar-width)",
                        }}
                      >
                        {/* Pagado behind (z-index 1); Próximos in front (z-index 2) */}
                        <span
                          className={`income-bar is-pagado${active ? " is-selected" : ""}${pagadoH <= 0 ? " is-empty" : ""}`}
                          style={pagadoH > 0 ? { height: `${pagadoH}%` } : undefined}
                          aria-hidden
                        />
                        <span
                          className={`income-bar is-proximos${active ? " is-selected" : ""}${proximosH <= 0 ? " is-empty" : ""}`}
                          style={proximosH > 0 ? { height: `${proximosH}%` } : undefined}
                          aria-hidden
                        />
                      </span>
                      <span className={`income-x${active ? " is-active" : ""}`}>
                        {point.label}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
            <div className="income-y" aria-hidden>
              {[...ticks].reverse().map((t) => (
                <span key={t}>{formatAxisUsd(t)}</span>
              ))}
            </div>
          </div>
        </div>
      </section>

      {tip
        ? createPortal(
            <div
              className="income-tooltip"
              role="tooltip"
              style={{ left: tip.x, top: tip.y }}
            >
              <div className="income-tooltip-title">
                {tip.point.title}
              </div>
              <div className="income-tooltip-row">
                <span className="income-tooltip-label">
                  <span className="desempeno-summary-dot is-solid" aria-hidden />
                  Pagado
                </span>
                <span className="income-tooltip-value">
                  {formatMoneyUsd(tip.point.pagado)}
                </span>
              </div>
              <div className="income-tooltip-row">
                <span className="income-tooltip-label">
                  <span
                    className="desempeno-summary-dot is-outline"
                    aria-hidden
                  />
                  Próximos
                </span>
                <span className="income-tooltip-value">
                  {formatMoneyUsd(tip.point.proximos, true)}
                </span>
              </div>
              <div className="income-tooltip-divider" aria-hidden />
              <div className="income-tooltip-row is-total">
                <span className="income-tooltip-label">Total (USD)</span>
                <span className="income-tooltip-value">
                  {formatMoneyUsd(periodTotal(tip.point), true)}
                </span>
              </div>
            </div>,
            document.body,
          )
        : null}

      <section
        className="desempeno-summary-card"
        aria-labelledby="desempeno-summary-title"
      >
        <h2 id="desempeno-summary-title" className="desempeno-summary-period">
          {selected.title}
        </h2>
        <div className="desempeno-summary-metrics">
          {[
            {
              key: "pagado",
              label: "Pagado",
              amount: selected.pagado,
              withCode: true,
              dot: "solid" as const,
            },
            {
              key: "proximos",
              label: "Próximos",
              amount: selected.proximos,
              withCode: false,
              dot: "outline" as const,
            },
            {
              key: "total",
              label: "Total",
              amount: periodTotal(selected),
              withCode: true,
              dot: null,
            },
            {
              key: "carga",
              label: "Carga",
              amount: selected.carga,
              withCode: false,
              dot: null,
            },
          ].map((col) => (
            <div
              key={col.key}
              className="desempeno-summary-metric"
              data-summary-key={col.key}
            >
              <p className="desempeno-summary-amount">
                {formatMoneyUsd(col.amount, col.withCode)}
              </p>
              <p className="desempeno-summary-label" data-summary-label={col.label}>
                {col.dot === "solid" ? (
                  <span className="desempeno-summary-dot is-solid" aria-hidden />
                ) : null}
                {col.dot === "outline" ? (
                  <span className="desempeno-summary-dot is-outline" aria-hidden />
                ) : null}
                {col.label}
              </p>
            </div>
          ))}
        </div>
      </section>

      <section
        className="desempeno-month-card"
        aria-labelledby="desempeno-month-title"
      >
        <div className="desempeno-month-head">
          <h2 id="desempeno-month-title">Transacciones de {selected.title}</h2>
          <span>{selectedRows.length} registros</span>
        </div>
        {selectedRows.length === 0 ? (
          <p className="desempeno-month-empty">
            No hay transacciones en este periodo.
          </p>
        ) : (
          <ul className="desempeno-month-list">
            {selectedRows.map(({ row, paid, key }) => {
              return (
                <li key={key}>
                  <div>
                    <strong>{row.huesped || "—"}</strong>
                    <span>
                      {row.codigoReserva} · {row.fechaInicio}
                      {row.fechaSalida ? ` – ${row.fechaSalida}` : ""}
                    </span>
                  </div>
                  <div className="desempeno-month-amount">
                    <span className={paid ? "is-paid" : "is-upcoming"}>
                      {paid ? "Pagado" : "Próximos"}
                    </span>
                    <strong>{formatMoneyUsd(row.valorPagado)}</strong>
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </div>
  );
}
