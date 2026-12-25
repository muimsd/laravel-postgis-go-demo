import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

const pages = [
    ['/dashboard', 'Demand'],
    ['/zones', 'Zones'],
    ['/deliveries', 'Orders'],
];

export default function StaffLayout({ children }: { children: ReactNode }) {
    const { url, flash } = usePage();

    return (
        <div className="flex min-h-dvh flex-col">
            <header className="flex flex-wrap items-center gap-x-6 gap-y-2 bg-ink px-5 py-3 text-white">
                <Link href="/" className="text-2xl leading-none font-extrabold tracking-tight">
                    Kruste
                </Link>
                <nav className="flex gap-1">
                    {pages.map(([href, name]) => (
                        <Link
                            key={href}
                            href={href}
                            aria-current={url.startsWith(href) ? 'page' : undefined}
                            className="rounded-full px-3 py-1 font-semibold hover:bg-night aria-[current]:bg-white aria-[current]:text-ink"
                        >
                            {name}
                        </Link>
                    ))}
                </nav>
                <Link href="/logout" method="post" as="button" className="ml-auto font-semibold hover:underline">
                    Log out
                </Link>
            </header>
            {typeof flash.toast === 'string' && (
                <p role="status" className="bg-butter px-5 py-2 font-semibold">
                    {flash.toast}
                </p>
            )}
            {children}
        </div>
    );
}
