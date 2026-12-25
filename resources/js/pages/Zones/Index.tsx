import { Link } from '@inertiajs/react';

import StaffLayout from '@/components/StaffLayout';
import { area, money } from '@/lib/format';

interface Row {
    id: number;
    name: string;
    branch_name: string;
    fee_cents: number;
    minimum_cents: number;
    size: number;
    shared: number;
    orders: number;
    just_outside: number;
}

export default function Index({ rows }: { rows: Row[] }) {
    return (
        <StaffLayout>
            <main className="mx-auto w-full max-w-6xl p-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <h1 className="text-3xl font-semibold">Zones</h1>
                    <Link href="/zones/create" className="button">
                        Draw a zone
                    </Link>
                </div>
                {rows.length === 0 ? (
                    <p className="mt-6">No branch delivers anywhere yet. Draw the first zone to open the shop.</p>
                ) : (
                    <div className="mt-6 overflow-x-auto">
                        <table className="w-full min-w-[52rem] text-left">
                            <thead className="border-b-4 border-ink align-bottom text-sm">
                                <tr>
                                    <th className="py-2 pr-4">Zone</th>
                                    <th className="py-2 pr-4">Branch</th>
                                    <Heading>Fee</Heading>
                                    <Heading>Orders from</Heading>
                                    <Heading>Size</Heading>
                                    <Heading>Shared with other branches</Heading>
                                    <Heading>Orders in 30 days</Heading>
                                    <Heading>Asked within 500 m outside</Heading>
                                </tr>
                            </thead>
                            <tbody className="divide-y-2 divide-flour">
                                {rows.map((row) => (
                                    <tr key={row.id}>
                                        <td className="py-3 pr-4">
                                            <Link
                                                href={`/zones/${row.id}/edit`}
                                                className="font-semibold text-ink underline"
                                            >
                                                {row.name}
                                            </Link>
                                        </td>
                                        <td className="py-3 pr-4">{row.branch_name}</td>
                                        <Cell>{row.fee_cents === 0 ? 'Free' : money(row.fee_cents)}</Cell>
                                        <Cell>{money(row.minimum_cents)}</Cell>
                                        <Cell>{area(row.size)}</Cell>
                                        <Cell>{Math.round((row.shared / row.size) * 100)}%</Cell>
                                        <Cell>{row.orders}</Cell>
                                        <Cell>{row.just_outside}</Cell>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </main>
        </StaffLayout>
    );
}

const Heading = ({ children }: { children: React.ReactNode }) => (
    <th className="max-w-28 py-2 pl-4 text-right">{children}</th>
);
const Cell = ({ children }: { children: React.ReactNode }) => (
    <td className="py-3 pl-4 text-right tabular-nums">{children}</td>
);
