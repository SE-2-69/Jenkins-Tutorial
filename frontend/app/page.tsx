import { Suspense } from "react";
import { createItem } from "./actions";
import { getItems, type Item } from "./lib/api";

export default function Home() {
  return (
    <main className="container">
      <h1>Jenkins Tutorial</h1>
      <p className="sub">Next.js + Go + PostgreSQL</p>

      <form action={createItem} className="add">
        <input name="name" placeholder="ชื่อรายการ" maxLength={100} required />
        <button type="submit">เพิ่ม</button>
      </form>

      <Suspense fallback={<p>กำลังโหลด...</p>}>
        <ItemList />
      </Suspense>
    </main>
  );
}

async function ItemList() {
  let items: Item[];
  try {
    items = await getItems();
  } catch (e) {
    return <p className="error">ต่อ backend ไม่ได้: {(e as Error).message}</p>;
  }
  if (items.length === 0) return <p className="muted">ยังไม่มีรายการ</p>;
  return (
    <ul className="items">
      {items.map((it) => (
        <li key={it.id}>
          <span>{it.name}</span>
          <small>#{it.id}</small>
        </li>
      ))}
    </ul>
  );
}
