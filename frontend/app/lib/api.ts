import { connection } from "next/server";

export type Item = { id: number; name: string; created_at: string };

// URL ของ backend อ่านตอนรัน (runtime) ไม่ใช่ตอน build
// ใน Docker ใช้ชื่อ service เช่น http://backend:8000
function backendUrl(): string {
  return process.env.BACKEND_URL ?? "http://localhost:8000";
}

export async function getItems(): Promise<Item[]> {
  await connection(); // ดึงข้อมูลใหม่ทุก request ไม่ทำตอน build
  const res = await fetch(`${backendUrl()}/api/items`, { cache: "no-store" });
  if (!res.ok) throw new Error(`backend ตอบ ${res.status}`);
  return res.json();
}

export async function addItem(name: string): Promise<void> {
  const res = await fetch(`${backendUrl()}/api/items`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });
  if (!res.ok) throw new Error(`เพิ่มข้อมูลไม่สำเร็จ (${res.status})`);
}
