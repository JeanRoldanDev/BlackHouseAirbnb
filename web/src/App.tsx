import { useEffect, useRef, useState, type DragEvent } from "react";
import {
  fetchLoadups,
  fetchProximas,
  uploadCBV,
  uploadProximas,
  type Loadup,
  type Proxima,
} from "./api";
import { DesempenoPanel } from "./DesempenoPanel";
import { Dropzone } from "./Dropzone";
import { InformesPanel } from "./InformesPanel";
import { sampleInformes, type InformeRow } from "./InformesTable";
import { IngresosTable } from "./IngresosTable";
import { sampleProximos } from "./proximosData";
import { Sidebar, type IngresosNav } from "./Sidebar";

function proximasToInformes(rows: Proxima[]): InformeRow[] {
  return rows.map((row) => ({
    id: row.id,
    year: Number(row.date.slice(0, 4)) || 0,
    reservationCode: row.reservationCode,
    date: row.date,
    amount: row.amount,
    serviceFee: row.serviceFee,
    cleaningFee: row.cleaningFee,
    petFee: row.petFee,
    guest: row.guest,
    total: row.total,
    transactionType: row.transactionType || "Reserva",
    status: row.status || "",
  }));
}

function formatMoney(value: number): string {
  return new Intl.NumberFormat("es-EC", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
  }).format(value);
}

function formatDay(isoDate: string): string {
  const [y, m, d] = isoDate.split("-").map(Number);
  if (!y || !m || !d) return isoDate;
  const date = new Date(Date.UTC(y, m - 1, d));
  return new Intl.DateTimeFormat("es-EC", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(date);
}

export default function App() {
  const [nav, setNav] = useState<IngresosNav>("pagado");
  const [loadups, setLoadups] = useState<Loadup[]>([]);
  const [proximosRows, setProximosRows] = useState<InformeRow[]>(sampleProximos);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [okMessage, setOkMessage] = useState<string | null>(null);
  const [pendingOk, setPendingOk] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  function selectNav(id: IngresosNav) {
    setNav(id);
    setError(null);
    setOkMessage(null);
    setPendingOk(null);
  }

  async function refresh() {
    setLoadups(await fetchLoadups());
  }

  async function refreshProximas() {
    const rows = await fetchProximas();
    if (rows.length > 0) {
      setProximosRows(proximasToInformes(rows));
    }
  }

  useEffect(() => {
    void refresh();
    void refreshProximas();
  }, []);

  async function handlePendingUpload(file: File) {
    const result = await uploadProximas(file);
    setProximosRows(proximasToInformes(result.proximas));
    const skipNote =
      result.skipped > 0
        ? ` · ${result.skipped} omitida(s) de ${result.sheetDataRows} en el archivo`
        : ` · ${result.sheetDataRows} en el archivo`;
    setPendingOk(
      `Pendientes: ${result.count} transacciones desde ${result.fileName}${skipNote} (proximas; Pagado intacto)`,
    );
  }

  async function handleFile(file: File | undefined) {
    if (!file || busy) return;
    setBusy(true);
    setError(null);
    setOkMessage(null);
    try {
      const result = await uploadCBV(file);
      setOkMessage(
        `Grupo cargado: ${result.loadup.reservationCount} reservas · cobro ${formatDay(result.loadup.paymentDate)} · ${formatMoney(result.loadup.fileTotal)}`,
      );
      await refresh();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Error al subir el archivo");
    } finally {
      setBusy(false);
      if (inputRef.current) inputRef.current.value = "";
    }
  }

  function onDrop(e: DragEvent<HTMLElement>) {
    e.preventDefault();
    void handleFile(e.dataTransfer.files?.[0]);
  }

  return (
    <div className="shell">
      <Sidebar active={nav} onSelect={selectNav} />

      <main className="main">
        {nav === "pagado" ? (
          <div className="pagado">
            <header className="page-head">
              <h1>Carga</h1>
              <p>
                Cada fila de Ingresos es un grupo de cobro (una carga CBV):
                cantidad de reservas del archivo, fecha en que se recibió el
                pago y total del grupo. Datos de ejemplo en el navegador.
              </p>
            </header>

            <Dropzone
              busy={busy}
              inputRef={inputRef}
              onDrop={onDrop}
              onFile={(file) => void handleFile(file)}
            />

            {error ? <p className="status error">{error}</p> : null}
            {okMessage ? <p className="status ok">{okMessage}</p> : null}

            <section className="block" aria-labelledby="ingresos-title">
              <div className="block-head">
                <h2 id="ingresos-title">Ingresos</h2>
                <span>{loadups.length} grupos</span>
              </div>
              <IngresosTable
                groups={loadups}
                formatDay={formatDay}
                formatMoney={formatMoney}
              />
            </section>
          </div>
        ) : nav === "informes" ? (
          <div className="pagado">
            <header className="page-head">
              <h1>Pagado</h1>
              <p>
                Detalle por reserva con tarifas y total. Datos de ejemplo en el
                navegador.
              </p>
            </header>

            <InformesPanel
              rows={sampleInformes}
              formatDay={formatDay}
              formatMoney={formatMoney}
            />
          </div>
        ) : nav === "proximos" ? (
          <div className="pagado">
            <header className="page-head page-head-with-action">
              <div>
                <h1>Próximos</h1>
                <p>
                  Pendientes: estadías cuyo cobro Airbnb aún no ha pagado. Usa
                  Cargar el Excel «Airbnb pending» (desde Descargar) — reemplaza
                  solo la tabla <code>proximas</code>, nunca Pagado ni Carga.
                </p>
              </div>
            </header>

            {pendingOk ? <p className="status ok">{pendingOk}</p> : null}

            <InformesPanel
              rows={proximosRows}
              formatDay={formatDay}
              formatMoney={formatMoney}
              showYearFilter={false}
              showCargar
              showTransactionType
              showStatus
              onPendingFile={async (file) => {
                setPendingOk(null);
                await handlePendingUpload(file);
              }}
            />
          </div>
        ) : nav === "desempeno" ? (
          <DesempenoPanel />
        ) : (
          <div className="placeholder">
            <h1>Carga</h1>
            <p>Disponible más adelante. Por ahora trabaja en Carga, Próximos, Pagado o Desempeño.</p>
            <button type="button" className="text-btn" onClick={() => setNav("pagado")}>
              Ir a Carga
            </button>
          </div>
        )}
      </main>
    </div>
  );
}
