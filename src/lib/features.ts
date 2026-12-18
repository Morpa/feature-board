import { z } from "zod";

export const featureSchema = z.object({
  title: z.string().trim().min(1, "Title is required").max(150),
  description: z.string().trim().min(1, "Description is required").max(2000),
});
export type FeatureInput = z.infer<typeof featureSchema>;
export type Feature = FeatureInput & { id: number; votes: number };
