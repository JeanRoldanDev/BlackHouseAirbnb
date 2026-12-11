import { useState, type DragEvent, type RefObject } from "react";

type Props = {
  busy: boolean;
  inputRef: RefObject<HTMLInputElement | null>;
  onDrop: (e: DragEvent<HTMLElement>) => void;
  onFile: (file: File | undefined) => void;
};

export function Dropzone({ busy, inputRef, onDrop, onFile }: Props) {
  const [active, setActive] = useState(false);

  return (
    <label
      className={`dropzone${active ? " active" : ""}${busy ? " busy" : ""}`}
      onDragEnter={(e) => {
        e.preventDefault();
        setActive(true);
      }}
      onDragOver={(e) => {
        e.preventDefault();
        setActive(true);
      }}
      onDragLeave={(e) => {
        e.preventDefault();
        setActive(false);
      }}
      onDrop={(e) => {
        setActive(false);
        onDrop(e);
      }}
    >
      <input
        ref={inputRef}
        type="file"
        accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
        disabled={busy}
        onChange={(e) => onFile(e.target.files?.[0])}
      />
      <div className="dropzone-copy">
        <strong>{busy ? "Procesando CBV…" : "Suelta el Excel CBV aquí"}</strong>
        <span>
          O haz clic para elegir el .xlsx. Arrastrar o seleccionar usan el mismo
          flujo.
        </span>
        <span className="dropzone-cta">{busy ? "Leyendo…" : "Elegir archivo"}</span>
      </div>
    </label>
  );
}
