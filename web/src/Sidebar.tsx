export type IngresosNav =
  | "desempeno"
  | "proximos"
  | "pagado"
  | "informes";

const items: { id: IngresosNav; label: string }[] = [
  { id: "desempeno", label: "Desempeño" },
  { id: "proximos", label: "Próximos" },
  { id: "pagado", label: "Cargas" },
  { id: "informes", label: "Informes" },
];

type Props = {
  active: IngresosNav;
  onSelect: (id: IngresosNav) => void;
};

export function Sidebar({ active, onSelect }: Props) {
  return (
    <aside className="sidebar" aria-label="Navegación de ingresos">
      <div className="sidebar-brand">
        <span className="sidebar-mark" aria-hidden>
          B
        </span>
        <div>
          <p className="sidebar-title">BlackHouse</p>
          <p className="sidebar-subtitle">Panel de anfitrión</p>
        </div>
      </div>

      <p className="sidebar-section">Ingresos</p>
      <nav className="sidebar-nav">
        {items.map((item) => (
          <button
            key={item.id}
            type="button"
            className={`sidebar-link${active === item.id ? " is-active" : ""}`}
            aria-current={active === item.id ? "page" : undefined}
            onClick={() => onSelect(item.id)}
          >
            {item.label}
          </button>
        ))}
      </nav>
    </aside>
  );
}
