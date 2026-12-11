import { useMemo, useState } from "react";
import { createPortal } from "react-dom";

type Vista = "mensual" | "anual";

type PeriodPoint = {
  key: string;
  label: string;
  pagado: number;
  proximos: number;
};

/**
 * Mensual abr–dic (9): side-by-side Pagado | Próximos (grouped-ref).
 * nov = tall Pagado; dic = tall Próximos; Y headroom to $1.2K.
 */
const MONTHLY: PeriodPoint[] = [
  { key: "abr", label: "abr", pagado: 0, proximos: 0 },
  { key: "may", label: "may", pagado: 0, proximos: 0 },
  { key: "jun", label: "jun", pagado: 0, proximos: 0 },
  { key: "jul", label: "jul", pagado: 0, proximos: 0 },
  { key: "ago", label: "ago", pagado: 0, proximos: 0 },
  { key: "sept", label: "sept", pagado: 89, proximos: 0 },
  { key: "oct", label: "oct", pagado: 0, proximos: 0 },
  { key: "nov", label: "nov", pagado: 1044.96, proximos: 0 },
  { key: "dic", label: "dic", pagado: 0, proximos: 1044.96 },
];

const MONTH_TITLE: Record<string, string> = {
  abr: "abril de 2026",
  may: "mayo de 2026",
  jun: "junio de 2026",
  jul: "julio de 2026",
  ago: "agosto de 2026",
  sept: "septiembre de 2026",
  oct: "octubre de 2026",
  nov: "noviembre de 2026",
  dic: "diciembre de 2026",
};

/** Vista anual: 12 years × Pagado + Próximos. */
const YEARLY: PeriodPoint[] = [
  { key: "2015", label: "2015", pagado: 1400, proximos: 700 },
  { key: "2016", label: "2016", pagado: 1900, proximos: 900 },
  { key: "2017", label: "2017", pagado: 2300, proximos: 1100 },
  { key: "2018", label: "2018", pagado: 2700, proximos: 1200 },
  { key: "2019", label: "2019", pagado: 3100, proximos: 1400 },
  { key: "2020", label: "2020", pagado: 2100, proximos: 1100 },
  { key: "2021", label: "2021", pagado: 3600, proximos: 1500 },
  { key: "2022", label: "2022", pagado: 2900, proximos: 1300 },
  { key: "2023", label: "2023", pagado: 4200, proximos: 1900 },
  { key: "2024", label: "2024", pagado: 5400, proximos: 2400 },
  { key: "2025", label: "2025", pagado: 6300, proximos: 2800 },
  { key: "2026", label: "2026", pagado: 3200, proximos: 2210 },
];

function periodTotal(p: PeriodPoint): number {
  return p.pagado + p.proximos;
}

function periodTooltipTitle(point: PeriodPoint, vista: Vista): string {
  if (vista === "anual") return `año ${point.label}`;
  return MONTH_TITLE[point.key] ?? point.label;
}

function formatAxisUsd(n: number): string {
  if (n >= 1000) {
    const k = n / 1000;
    const label = Number.isInteger(k) ? `${k}` : k.toFixed(1);
    return `$${label} K USD`;
  }
  return `$${n} USD`;
}

function formatFullUsd(n: number): string {
  return new Intl.NumberFormat("es-EC", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(n);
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

const DECEMBER_SUMMARY = {
  periodLabel: "diciembre de 2026",
  pagado: 0,
  proximos: 653.65,
  carga: 590,
} as const;

const SUMMARY_COLUMNS = [
  {
    key: "pagado",
    label: "Pagado",
    amount: DECEMBER_SUMMARY.pagado,
    withCode: true,
    dot: "solid" as const,
  },
  {
    key: "proximos",
    label: "Próximos",
    amount: DECEMBER_SUMMARY.proximos,
    withCode: false,
    dot: "outline" as const,
  },
  {
    key: "total",
    label: "Total",
    amount: DECEMBER_SUMMARY.pagado + DECEMBER_SUMMARY.proximos,
    withCode: true,
    dot: null,
  },
  {
    key: "carga",
    label: "Carga",
    amount: DECEMBER_SUMMARY.carga,
    withCode: false,
    dot: null,
  },
] as const;

const Y_AXIS_HEADROOM = 1.14;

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

export function DesempenoPanel() {
  const [vista, setVista] = useState<Vista>("mensual");
  const [vistaOpen, setVistaOpen] = useState(false);
  const [selectedKey, setSelectedKey] = useState("dic");
  const [tip, setTip] = useState<TipState | null>(null);

  const series = vista === "mensual" ? MONTHLY : YEARLY;
  const maxValue = useMemo(
    () => Math.max(1, ...series.flatMap((p) => [p.pagado, p.proximos])),
    [series],
  );
  const ticks = useMemo(() => yTicks(maxValue), [maxValue]);
  const chartMax = ticks[ticks.length - 1] ?? maxValue;

  const selected =
    series.find((p) => p.key === selectedKey) ?? series[series.length - 1]!;

  function showTipFor(point: PeriodPoint, el: HTMLElement) {
    const track = el.querySelector(".income-bar-track") as HTMLElement | null;
    const visibleBars = [
      ...el.querySelectorAll<HTMLElement>(".income-bar:not(.is-empty)"),
    ];
    const anchor = track ?? el;
    const ar = anchor.getBoundingClientRect();
    /* Tallest visible bar top — not the empty track top */
    let topY = Number.POSITIVE_INFINITY;
    for (const bar of visibleBars) {
      topY = Math.min(topY, bar.getBoundingClientRect().top);
    }
    if (!Number.isFinite(topY)) topY = ar.top + 24;
    /* Center X on the bar group; Y at the crown of the tallest bar */
    setTip({
      point,
      x: ar.left + ar.width / 2,
      y: topY - 8,
    });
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
                        setSelectedKey("dic");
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
                        setSelectedKey("2026");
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

        <p className="desempeno-selected">
          <span className="desempeno-selected-label">{selected.label}</span>
          <strong>{formatFullUsd(periodTotal(selected))}</strong>
          <span className="desempeno-selected-breakdown">
            Pagado {formatFullUsd(selected.pagado)} · Próximos{" "}
            {formatFullUsd(selected.proximos)}
          </span>
        </p>

        <div
          className="income-chart"
          role="img"
          aria-label="Gráfico de ingresos Pagado y Próximos"
        >
          <div className="income-chart-plot">
            <div
              className={`income-bars-wrap${vista === "anual" ? " is-anual" : ""}`}
            >
              <div className="income-grid" aria-hidden>
                {ticks.map((t) => (
                  <div key={t} className="income-grid-line" />
                ))}
              </div>
              <div
                className="income-bars"
                style={{
                  gridTemplateColumns:
                    vista === "anual"
                      ? `repeat(${series.length}, var(--income-anual-col-width))`
                      : `repeat(${series.length}, minmax(0, 1fr))`,
                }}
              >
                {series.map((point) => {
                  const active = point.key === selected.key;
                  const pagadoH = barHeightPct(point.pagado, chartMax);
                  const proximosH = barHeightPct(point.proximos, chartMax);
                  return (
                    <button
                      key={point.key}
                      type="button"
                      className={`income-bar-col${active ? " is-active" : ""}`}
                      onClick={() => setSelectedKey(point.key)}
                      onMouseEnter={(e) => showTipFor(point, e.currentTarget)}
                      onMouseLeave={() => setTip(null)}
                      onFocus={(e) => showTipFor(point, e.currentTarget)}
                      onBlur={() => setTip(null)}
                      aria-pressed={active}
                      aria-label={`${point.label}: Pagado ${formatMoneyUsd(point.pagado)}, Próximos ${formatMoneyUsd(point.proximos, true)}, Total ${formatMoneyUsd(periodTotal(point), true)}`}
                    >
                      <span className="income-bar-track">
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
                {periodTooltipTitle(tip.point, vista)}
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
          {DECEMBER_SUMMARY.periodLabel}
        </h2>
        <div className="desempeno-summary-metrics">
          {SUMMARY_COLUMNS.map((col) => (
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
    </div>
  );
}
