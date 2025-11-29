"use client";

import { useState, useTransition } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ArrowRight, Link as LinkIcon, Loader2, Copy, Check } from "lucide-react";
import { toast } from "sonner";
import { shortenUrl } from "@/app/actions";
import { Card, CardContent } from "@/components/ui/card";
import { motion, AnimatePresence } from "framer-motion";

export function ShortenForm() {
  const [isPending, startTransition] = useTransition();
  const [result, setResult] = useState<{ short_url: string; original_url: string } | null>(null);
  const [copied, setCopied] = useState(false);

  async function handleSubmit(formData: FormData) {
    startTransition(async () => {
      const res = await shortenUrl(null, formData);

      if (res.error) {
        toast.error(res.error);
        return;
      }

      if (res.success && res.data) {
        setResult(res.data);
        toast.success("Link shortened successfully!");
      }
    });
  }

  const handleCopy = () => {
    if (!result) return;
    navigator.clipboard.writeText(result.short_url);
    setCopied(true);
    toast.success("Copied to clipboard!");
    setTimeout(() => setCopied(false), 2000);
  };

  const resetForm = () => {
    setResult(null);
    setCopied(false);
  };

  return (
    <div className="w-full max-w-md space-y-4">
      <AnimatePresence mode="wait">
        {!result ? (
          <motion.div
            key="form"
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -10 }}
            transition={{ duration: 0.2 }}
          >
            <form action={handleSubmit} className="flex w-full max-w-sm items-center space-x-2 mx-auto bg-background p-1.5 rounded-full border shadow-lg">
              <div className="pl-3 text-muted-foreground">
                <LinkIcon className="h-4 w-4" />
              </div>
              <Input
                name="url"
                type="url"
                required
                placeholder="Paste your long link here..."
                className="border-0 shadow-none focus-visible:ring-0 h-10 bg-transparent"
                disabled={isPending}
              />
              <Button type="submit" className="rounded-full px-6" disabled={isPending}>
                {isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <>
                    Shorten
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </>
                )}
              </Button>
            </form>
            <p className="text-xs text-muted-foreground text-center mt-2">
              100% Open Source and free.
            </p>
          </motion.div>
        ) : (
          <motion.div
            key="result"
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            exit={{ opacity: 0, scale: 0.95 }}
            transition={{ duration: 0.2 }}
            className="w-full"
          >
            <div className="w-full max-w-md bg-card border border-border/50 rounded-xl shadow-[0_8px_30px_rgb(0,0,0,0.04)] p-6 space-y-4">
              {/* Header */}
              <div className="flex items-center justify-between">
                <h3 className="font-medium text-sm text-foreground">Successfully shortened</h3>
                <div className="inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 border-green-500/20 bg-green-500/10 text-green-600 hover:bg-green-500/20">
                  <span className="relative flex h-1.5 w-1.5 mr-1.5">
                    <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
                    <span className="relative inline-flex rounded-full h-1.5 w-1.5 bg-green-500"></span>
                  </span>
                  Active
                </div>
              </div>

              {/* Link Display */}
              <div className="flex items-center gap-2 p-1.5 border rounded-lg bg-background shadow-sm">
                <div className="flex-1 px-3 py-1 font-mono text-sm truncate text-foreground font-medium">
                  {result.short_url}
                </div>
                <Button 
                  size="sm" 
                  className="h-8 px-4 shadow-none rounded-md transition-all active:scale-95"
                  onClick={handleCopy}
                >
                  {copied ? <Check className="h-3.5 w-3.5 mr-1.5" /> : <Copy className="h-3.5 w-3.5 mr-1.5" />}
                  {copied ? "Copied" : "Copy"}
                </Button>
              </div>

              {/* Original Link */}
              <div className="flex items-center space-x-2 px-1">
                <ArrowRight className="h-3 w-3 text-muted-foreground rotate-90 sm:rotate-0" />
                <p className="text-xs text-muted-foreground truncate flex-1">
                  {result.original_url}
                </p>
              </div>

              {/* Footer */}
              <div className="flex justify-center pt-2">
                <Button 
                  variant="ghost" 
                  size="sm" 
                  onClick={resetForm} 
                  className="text-muted-foreground h-auto p-0 hover:bg-transparent hover:text-primary transition-colors"
                >
                  Shorten another link
                </Button>
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
