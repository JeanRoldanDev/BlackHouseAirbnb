import { useMemo, useState } from "react";

type Vista = "mensual" | "anual";

type MonthPoint = {
  key: string;
  label: string;
  value: number;
};

/**
 * Mock abr–dic (9): pixel-ref proportions on a $1.2K axis —
 * only sept / nov / dic drawn; others 0 (empty columns).
 */
const MONTHLY: MonthPoint[] = [
  { key: "abr", label: "abr", value: 0 },
  { key: "may", label: "may", value: 0 },
  { key: "jun", label: "jun", value: 0 },
  { key: "jul", label: "jul", value: 0 },
  { key: "ago", label: "ago", value: 0 },
  { key: "sept", label: "sept", value: 89 },
  { key: "oct", label: "oct", value: 0 },
  { key: "nov", label: "nov", value: 1048 },
  { key: "dic", label: "dic", value: 656 },
];

/** Vista anual: 12 years of mock ingresos. */
const YEARLY: MonthPoint[] = [
  { key: "2015", label: "2015", value: 2100 },
  { key: "2016", label: "2016", value: 2800 },
  { key: "2017", label: "2017", value: 3400 },
  { key: "2018", label: "2018", value: 3900 },
  { key: "2019", label: "2019", value: 4500 },
  { key: "2020", label: "2020", value: 3200 },
  { key: "2021", label: "2021", value: 5100 },
  { key: "2022", label: "2022", value: 4200 },
  { key: "2023", label: "2023", value: 6100 },
  { key: "2024", label: "2024", value: 7800 },
  { key: "2025", label: "2025", value: 9100 },
  { key: "2026", label: "2026", value: 5410 },
];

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

/** Single source of truth — order and labels must stay exact. */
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

/** Headroom so the tallest bar never sits flush with the top grid line. */
const Y_AXIS_HEADROOM = 1.14;

/** Snap step up to a clean 50/100 grain so ticks read like $300 / $1.2 K. */
function yTicks(max: number): number[] {
  const padded = Math.max(max, 1) * Y_AXIS_HEADROOM;
  const grain = padded >= 5000 ? 100 : 50;
  const step = Math.max(grain, Math.ceil(padded / 4 / grain) * grain);
  return [0, step, step * 2, step * 3, step * 4];
}

export function DesempenoPanel() {
  const [vista, setVista] = useState<Vista>("mensual");
  const [vistaOpen, setVistaOpen] = useState(false);
  const [selectedKey, setSelectedKey] = useState("dic");

  const series = vista === "mensual" ? MONTHLY : YEARLY;
  const maxValue = useMemo(
    () => Math.max(...series.map((p) => p.value), 1),
    [series],
  );
  const ticks = useMemo(() => yTicks(maxValue), [maxValue]);
  const chartMax = ticks[ticks.length - 1] ?? maxValue;

  const selected = series.find((p) => p.key === selectedKey) ?? series[series.length - 1]!;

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
          <strong>{formatFullUsd(selected.value)}</strong>
        </p>

        <div className="income-chart" role="img" aria-label="Gráfico de ingresos">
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
                  const heightPct =
                    point.value <= 0
                      ? 0
                      : Math.max(2, (point.value / chartMax) * 100);
                  return (
                    <button
                      key={point.key}
                      type="button"
                      className={`income-bar-col${active ? " is-active" : ""}`}
                      onClick={() => setSelectedKey(point.key)}
                      aria-pressed={active}
                      aria-label={`${point.label}: ${formatFullUsd(point.value)}`}
                    >
                      <span className="income-bar-track">
                        {heightPct > 0 ? (
                          <span
                            className={`income-bar${active ? " is-selected" : ""}`}
                            style={{ height: `${heightPct}%` }}
                            aria-hidden
                          />
                        ) : null}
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
                  <span
                    className="desempeno-summary-dot is-outline"
                    aria-hidden
                  />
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
