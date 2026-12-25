import { Link, router } from '@inertiajs/react';

import StaffLayout from '@/components/StaffLayout';
import { money, statuses, time } from '@/lib/format';
import type { Order, Paginator } from '@/types';

export default function Index({ orders }: { orders: Paginator<Order> }) {
    return (
        <StaffLayout>
            <main className="mx-auto w-full max-w-6xl p-6">
                <h1 className="text-3xl font-semibold">Orders</h1>
                {orders.data.length === 0 && (
                    <p className="mt-6">No orders yet. They appear here as customers place them.</p>
                )}
                <ul className="mt-6 divide-y-2 divide-flour border-t-4 border-ink">
                    {orders.data.map((order) => (
                        <li
                            key={order.id}
                            className="grid gap-x-6 gap-y-2 py-4 md:grid-cols-[1fr_1.4fr_auto_auto] md:items-center"
                        >
                            <div>
                                <p className="font-semibold">{order.name}</p>
                                <p className="text-sm">{order.address}</p>
                                <p className="text-sm">{order.phone}</p>
                            </div>
                            <div>
                                <p>{order.items.map((item) => `${item.quantity} × ${item.name}`).join(', ')}</p>
                                <p className="text-sm">
                                    {order.branch.name}, {time(order.created_at)}
                                </p>
                            </div>
                            <p className="font-semibold tabular-nums">
                                {money(order.subtotal_cents + order.fee_cents)}
                            </p>
                            <select
                                aria-label={`Status of the order for ${order.name}`}
                                value={order.status}
                                onChange={(event) =>
                                    router.patch(
                                        `/deliveries/${order.id}`,
                                        { status: event.target.value },
                                        { preserveScroll: true },
                                    )
                                }
                                className={`rounded-full border-2 border-ink px-3 py-1.5 font-semibold ${order.status === 'placed' ? 'bg-butter' : 'bg-white'}`}
                            >
                                {Object.entries(statuses).map(([value, name]) => (
                                    <option key={value} value={value}>
                                        {name}
                                    </option>
                                ))}
                            </select>
                        </li>
                    ))}
                </ul>
                <nav aria-label="Pages" className="mt-6 flex gap-3">
                    {orders.prev_page_url && (
                        <Link href={orders.prev_page_url} className="button-quiet">
                            Newer
                        </Link>
                    )}
                    {orders.next_page_url && (
                        <Link href={orders.next_page_url} className="button-quiet">
                            Older
                        </Link>
                    )}
                </nav>
            </main>
        </StaffLayout>
    );
}
