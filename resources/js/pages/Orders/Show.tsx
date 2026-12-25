import { Link, usePoll } from '@inertiajs/react';

import { money, statuses } from '@/lib/format';
import type { Order } from '@/types';

const headlines = {
    placed: 'We have your order',
    on_the_way: 'Your bread is on the bike',
    delivered: 'Delivered. Enjoy!',
    cancelled: 'This order was cancelled',
};

export default function Show({ order }: { order: Order }) {
    usePoll(15_000, { only: ['order'] });

    return (
        <div className="min-h-dvh bg-flour p-6">
            <main className="mx-auto max-w-lg rounded-lg bg-white p-8">
                <Link href="/" className="text-4xl leading-none font-extrabold tracking-tighter text-ink">
                    Kruste
                </Link>
                <h1 className="mt-6 text-3xl leading-tight font-semibold">{headlines[order.status]}</h1>
                <p role="status" className="mt-3 inline-block rounded-full bg-butter px-3 py-1 font-semibold">
                    {statuses[order.status]}
                </p>
                <p className="mt-4">
                    From {order.branch.name} to {order.address}. Keep this page&apos;s address to follow your order.
                </p>
                <dl className="mt-6 divide-y-2 divide-flour">
                    {order.items.map((item) => (
                        <Line
                            key={item.id}
                            name={`${item.quantity} × ${item.name}`}
                            cents={item.price_cents * item.quantity}
                        />
                    ))}
                    <Line name="Delivery" cents={order.fee_cents} />
                    <div className="font-semibold">
                        <Line name="Total" cents={order.subtotal_cents + order.fee_cents} />
                    </div>
                </dl>
            </main>
        </div>
    );
}

function Line({ name, cents }: { name: string; cents: number }) {
    return (
        <div className="flex justify-between gap-4 py-2">
            <dt>{name}</dt>
            <dd className="tabular-nums">{money(cents)}</dd>
        </div>
    );
}
