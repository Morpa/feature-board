import FeatureBoard from "@/components/feature-board";
import type { Feature } from "@/lib/features";

export const dynamic = "force-dynamic";

export default async function Home() {
  const res = await fetch(`${process.env.API_BASE_URL}/api/features`, {
    cache: "no-store",
  });
  if (!res.ok) throw new Error("Could not load features");
  const features: Feature[] = await res.json();

  return <FeatureBoard features={features} />;
}
