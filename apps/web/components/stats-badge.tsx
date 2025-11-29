import { Badge } from "@/components/ui/badge";
import { ArrowUpRight } from "lucide-react";

async function getGlobalStats() {
  try {
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:4000';
    const apiKey = process.env.API_KEY || "dev-api-key";
    const res = await fetch(`${apiUrl}/api/v1/analytics/global`, {
      next: { revalidate: 60 },
      headers: {
        "X-API-Key": apiKey,
      },
    });
    if (!res.ok) {
      console.error("Stats Badge: API returned", res.status);
      return null;
    }
    return res.json();
  } catch (error) {
    console.error("Stats Badge Error:", error);
    return null;
  }
}

export async function StatsBadge() {
  const stats = await getGlobalStats();

  // Fallback if stats fail (so badge is always visible)
  const count = stats ? stats.total_urls : 10000; 

  return (
    <Badge variant="outline" className="rounded-full py-1 px-3 border-border/50 bg-background/50 backdrop-blur hover:bg-background/80 transition-colors cursor-default">
      <span className="font-semibold text-primary mr-1">
        {new Intl.NumberFormat('en-US', { notation: "compact", compactDisplay: "short" }).format(count)}
        {(!stats) && "+"} 
      </span>
      links shortened
      <ArrowUpRight className="ml-1 h-3 w-3 text-muted-foreground" />
    </Badge>
  );
}
