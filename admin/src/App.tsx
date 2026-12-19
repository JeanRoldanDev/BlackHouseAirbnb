import { useEffect, useRef, useState, type DragEvent } from "react";
import {
  fetchCargas,
  fetchProximos,
  fetchTransacciones,
  uploadCSV,
  uploadProximosCSV,
  type Carga,
  type Transaccion,
} from "./api";
import { DesempenoPanel } from "./DesempenoPanel";
import { Dropzone } from "./Dropzone";
import { InformesPanel } from "./InformesPanel";
import { type InformeRow } from "./InformesTable";
import { IngresosTable } from "./IngresosTable";
import { isPagado } from "./pagoSplit";
import { Sidebar, type IngresosNav } from "./Sidebar";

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

function toInforme(row: Transaccion): InformeRow {
  const year = Number(row.fechaInicio.slice(0, 4));
  return {
    id: row.id,
    year: Number.isFinite(year) ? year : 0,
    reservationCode: row.codigoReserva,
    type: row.type,
    date: row.fechaInicio,
    checkoutDate: row.fechaSalida,
    amount: row.valorPagado,
    serviceFee: row.tarifaServicio,
    cleaningFee: row.tarifaLimpieza,
    petFee: row.tarifaMascota,
    gross: row.ingresosBrutos,
    guest: row.huesped || "—",
    total: row.total,
    estado: row.estado ?? "",
  };
}

export default function App() {
  const [nav, setNav] = useState<IngresosNav>("pagado");
  const [cargas, setCargas] = useState<Carga[]>([]);
  const [transacciones, setTransacciones] = useState<Transaccion[]>([]);
  const [proximos, setProximos] = useState<Transaccion[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [okMessage, setOkMessage] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  async function refresh() {
    const [nextCargas, nextTransacciones, nextProximos] = await Promise.all([
      fetchCargas(),
      fetchTransacciones(),
      fetchProximos(),
    ]);
    setCargas(nextCargas);
    setTransacciones(nextTransacciones);
    setProximos(nextProximos);
  }

  useEffect(() => {
    void refresh().catch((err: unknown) => {
      setError(err instanceof Error ? err.message : "No se pudo leer el servidor");
    });
  }, []);

  async function upload(file: File) {
    setBusy(true);
    setError(null);
    setOkMessage(null);
    try {
      const result = await uploadCSV(file);
      const omitted =
        result.omitidas > 0 ? ` · ${result.omitidas} ya existían` : "";
      setOkMessage(
        `Carga registrada: ${result.carga.numeroReservas} reservas nuevas · ${formatDay(result.carga.fecha)} · ${formatMoney(result.carga.total)}${omitted}`,
      );
      await refresh();
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : "Error al subir el archivo";
      setError(message);
      throw new Error(message);
    } finally {
      setBusy(false);
      if (inputRef.current) inputRef.current.value = "";
    }
  }

  async function uploadProximos(file: File) {
    setError(null);
    setOkMessage(null);
    try {
      const result = await uploadProximosCSV(file);
      const skipped =
        result.skipped > 0
          ? ` · ${result.skipped} omitida(s) de ${result.sheetDataRows} en el archivo`
          : "";
      setOkMessage(
        `Próximos actualizados: ${result.proximos.length} transacciones${skipped}`,
      );
      await refresh();
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : "Error al subir el archivo";
      setError(message);
      throw new Error(message);
    }
  }

  function handleFile(file: File | undefined) {
    if (!file || busy) return;
    void upload(file).catch(() => {
      /* el mensaje ya quedó en error */
    });
  }

  function onDrop(e: DragEvent<HTMLElement>) {
    e.preventDefault();
    void handleFile(e.dataTransfer.files?.[0]);
  }

  const pagadas = transacciones.filter((row) => isPagado(row));

  return (
    <div className="shell">
      <Sidebar active={nav} onSelect={setNav} />

      <main className="main">
        {nav === "pagado" ? (
          <div className="pagado">
            <header className="page-head">
              <h1>Carga</h1>
              <p>
                Cada fila es una carga del CSV: reservas nuevas, la fecha de
                hoy y el total de esas filas. Si el código de reserva ya
                existe, esa transacción no se vuelve a guardar.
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
                <span>{cargas.length} grupos</span>
              </div>
              <IngresosTable
                groups={cargas}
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
                Reservas cuya estadía ya cerró: la fecha de salida es hoy o
                anterior.
              </p>
            </header>

            <InformesPanel
              rows={pagadas.map(toInforme)}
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
                  Reservas que aún no cierran: la salida es posterior a hoy, o
                  no hay fecha de salida.
                </p>
              </div>
            </header>

            {error ? <p className="status error">{error}</p> : null}
            {okMessage ? <p className="status ok">{okMessage}</p> : null}

            <InformesPanel
              rows={proximos.map(toInforme)}
              formatDay={formatDay}
              formatMoney={formatMoney}
              showYearFilter={false}
              showCargar
              onUploadCsv={uploadProximos}
            />
          </div>
        ) : nav === "desempeno" ? (
          <DesempenoPanel transacciones={transacciones} cargas={cargas} />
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
