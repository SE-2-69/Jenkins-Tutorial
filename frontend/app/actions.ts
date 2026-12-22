"use server";

import { refresh } from "next/cache";
import { addItem } from "./lib/api";

export async function createItem(formData: FormData) {
  const name = String(formData.get("name") ?? "").trim();
  if (!name) return;
  await addItem(name);
  refresh(); // โหลดรายการใหม่หลังเพิ่ม
}
