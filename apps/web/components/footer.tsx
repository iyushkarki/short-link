import Link from "next/link";

export function Footer() {
  return (
    <footer className="border-t py-6 md:py-0 bg-muted/20">
      <div className="container flex flex-col items-center justify-between gap-4 md:h-16 md:flex-row max-w-screen-2xl mx-auto px-4 md:px-8">
        <p className="text-center text-sm leading-loose text-muted-foreground md:text-left">
          &copy; {new Date().getFullYear()} ShortLink. Open source and free.
        </p>
        <p className="text-center text-sm text-muted-foreground md:text-right">
          Built by <Link href="https://github.com/iyushkarki" target="_blank" className="font-medium underline underline-offset-4 hover:text-primary">Iyush</Link>
        </p>
      </div>
    </footer>
  );
}
