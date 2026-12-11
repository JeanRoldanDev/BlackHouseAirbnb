import { useMemo, useState } from "react";

type Vista = "mensual" | "anual";

type MonthPoint = {
  key: string;
  label: string;
  value: number;
};

/** Mock: last 9 months (abr–dic). sept bajo, nov alto, dic medio (seleccionado). */
const MONTHLY: MonthPoint[] = [
  { key: "abr", label: "abr", value: 310 },
  { key: "may", label: "may", value: 390 },
  { key: "jun", label: "jun", value: 520 },
  { key: "jul", label: "jul", value: 680 },
  { key: "ago", label: "ago", value: 610 },
  { key: "sept", label: "sept", value: 70 },
  { key: "oct", label: "oct", value: 480 },
  { key: "nov", label: "nov", value: 1320 },
  { key: "dic", label: "dic", value: 590 },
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

/** Exact vertical stops sampled from reference (offset 0 = bottom). */
const FILL_GRADIENT_ID = "desempenoIncomeFill";

/**
 * Ref PNG: filled bar ~117px wide, top corner radius ~16px.
 * Scale in SVG viewBox units so live CSS width always keeps ratio 16/117.
 */
const BAR_VIEW_W = 40;
const BAR_VIEW_H = 100;
const BAR_TOP_RADIUS_RATIO = 16 / 117;
const BAR_TOP_RADIUS_VB = BAR_VIEW_W * BAR_TOP_RADIUS_RATIO;

/** Rounded-top, flat-bottom bar path in viewBox coords (CSS border-radius does not clip SVG rect fills). */
function barTopRoundedPath(
  w = BAR_VIEW_W,
  h = BAR_VIEW_H,
  r = BAR_TOP_RADIUS_VB,
): string {
  const rr = Math.min(r, w / 2, h);
  return [
    `M ${rr} 0`,
    `H ${w - rr}`,
    `A ${rr} ${rr} 0 0 1 ${w} ${rr}`,
    `V ${h}`,
    `H 0`,
    `V ${rr}`,
    `A ${rr} ${rr} 0 0 1 ${rr} 0`,
    "Z",
  ].join(" ");
}

const BAR_ROUNDED_TOP_PATH = barTopRoundedPath();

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

function yTicks(max: number): number[] {
  const nice = Math.ceil(max / 4) * 4 || 4;
  const step = nice / 4;
  return [0, step, step * 2, step * 3, nice];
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
      <svg width={0} height={0} aria-hidden className="desempeno-gradient-defs">
        <defs>
          <linearGradient
            id={FILL_GRADIENT_ID}
            x1="0"
            y1="1"
            x2="0"
            y2="0"
          >
            <stop offset="0" stopColor="#b23c99" />
            <stop offset="0.25" stopColor="#c1388d" />
            <stop offset="0.45" stopColor="#ce397f" />
            <stop offset="0.65" stopColor="#d83d70" />
            <stop offset="0.85" stopColor="#e04661" />
            <stop offset="1" stopColor="#e24d5b" />
          </linearGradient>
        </defs>
      </svg>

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
                  const height = Math.max(2, (point.value / chartMax) * 100);
                  const active = point.key === selected.key;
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
                        <svg
                          className={`income-bar${active ? " is-selected" : ""}`}
                          viewBox={`0 0 ${BAR_VIEW_W} ${BAR_VIEW_H}`}
                          preserveAspectRatio="none"
                          style={{ height: `${height}%` }}
                          aria-hidden
                        >
                          <path
                            d={BAR_ROUNDED_TOP_PATH}
                            fill={
                              active
                                ? "#ffd6e5"
                                : `url(#${FILL_GRADIENT_ID})`
                            }
                          />
                        </svg>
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
