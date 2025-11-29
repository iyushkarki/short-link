import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Github, Link as LinkIcon } from "lucide-react";

export function Navbar() {
  return (
    <nav className="fixed top-0 left-0 right-0 z-50 border-b border-border/40 bg-background/80 backdrop-blur-md">
      <div className="container flex h-14 max-w-screen-2xl items-center justify-between px-4 md:px-8 mx-auto">
        <div className="flex items-center gap-2">
          <Link href="/" className="flex items-center space-x-2 transition-opacity hover:opacity-90">
            <div className="bg-primary/10 p-1 rounded-md">
              <LinkIcon className="h-4 w-4 text-primary" />
            </div>
            <span className="font-bold text-lg tracking-tight">ShortLink</span>
          </Link>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" className="h-8 gap-2 rounded-full" asChild>
            <Link href="https://github.com/iyushkarki/short-link" target="_blank">
              <Github className="h-4 w-4" />
              <span className="hidden sm:inline">Star on GitHub</span>
            </Link>
          </Button>
        </div>
      </div>
    </nav>
  );
}
