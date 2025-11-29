import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ArrowRight, Link as LinkIcon } from "lucide-react";

import { StatsBadge } from "@/components/stats-badge";
import { ShortenForm } from "@/components/shorten-form";

export default function Home() {
  return (
    <main className="flex min-h-[calc(100vh-3.5rem)] flex-col items-center justify-center bg-background relative overflow-hidden">
      {/* Grid Background */}
      <div className="absolute inset-0 -z-10 h-full w-full bg-white bg-[linear-gradient(to_right,#8080800a_1px,transparent_1px),linear-gradient(to_bottom,#8080800a_1px,transparent_1px)] bg-[size:14px_24px]">
        <div className="absolute left-0 right-0 top-0 -z-10 m-auto h-[310px] w-[310px] rounded-full bg-primary/20 opacity-20 blur-[100px]"></div>
      </div>

      <div className="container px-4 md:px-6 flex flex-col items-center text-center space-y-8">
        {/* Stats Badge */}
        <StatsBadge />

        {/* Headlines */}
        <div className="space-y-4 max-w-3xl">
          <h1 className="text-4xl font-bold tracking-tighter sm:text-5xl md:text-6xl lg:text-7xl">
            Shorten links, <span className="text-primary">expand reach</span>
          </h1>
          <p className="mx-auto max-w-[700px] text-muted-foreground md:text-xl/relaxed lg:text-base/relaxed xl:text-xl/relaxed">
            A powerful URL shortener built for performance. <span className="font-semibold text-foreground">Blazing fast redirects</span>, detailed analytics, and 100% open source.
          </p>
        </div>

        {/* Input Component */}
        <ShortenForm />
      </div>
    </main>
  );
}
