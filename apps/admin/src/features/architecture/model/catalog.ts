interface Table {
  name: string;
  title: string;
  purpose: string;
  fields: string[];
  migration: string;
  indexes?: string[];
  references?: Record<string, string>;
}

const files = import.meta.glob<Table[]>("../catalog/domains/*.json", { eager: true, import: "default" });

export const tables = Object.entries(files).flatMap(([path, list]) => {
  const owner = path.slice(path.lastIndexOf("/") + 1, -5);
  return list.map(t => ({ ...t, owner, fullName: owner + "." + t.name }));
});

export const owners = Array.from(new Set(tables.map(t => t.owner))).sort();

export function searchCatalog(owner: string, query: string) {
  const key = query.trim().toLowerCase();
  return tables.filter(t => (!owner || t.owner === owner) &&
    [t.title, t.fullName, t.purpose, t.migration, ...t.fields, ...(t.indexes ?? []), ...Object.values(t.references ?? {})].some(text => text.toLowerCase().includes(key)));
}

export function exportTables() {
  const file = new Blob([JSON.stringify(tables, null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(file);
  const link = document.createElement("a");
  link.download = "campusos-modular-catalog.json";
  link.href = url;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
