"use server";

import { revalidatePath } from "next/cache";
import { featureSchema } from "@/lib/features";

export async function createFeature(input: unknown) {
  const parsed = featureSchema.safeParse(input);
  if (!parsed.success) return { error: "Invalid feature details" };
  const res = await fetch(`${process.env.API_BASE_URL}/api/features`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(parsed.data),
  });
  if (!res.ok) return { error: "Could not submit feature" };
  revalidatePath("/");
  return { error: null };
}

export async function voteFeature(id: number) {
  if (!Number.isSafeInteger(id) || id <= 0) return { error: "Invalid ID" };
  const res = await fetch(`${process.env.API_BASE_URL}/api/features`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id }),
  });
  if (!res.ok) return { error: "Could not vote" };
  revalidatePath("/");
  return { error: null };
}
