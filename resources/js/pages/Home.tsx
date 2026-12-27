import { Link, router, useForm } from '@inertiajs/react';
import type { Point } from 'geojson';
import { Marker } from 'maplibre-gl';
import { type FormEvent, useCallback, useEffect, useState } from 'react';

import { distance, fee, money, openOrders } from '@/lib/format';
import { boundsOf, poppy, useBranches, useMap, useZones, zonePositions } from '@/lib/map';
import type { Branch, NearbyBranch, Offer, Product, ZoneMap } from '@/types';

interface Props {
    at: Point | null;
    branches: Branch[];
    products: Product[];
    zones: ZoneMap;
    offers: Offer[];
    nearest: NearbyBranch[];
}

export default function Home({ at, branches, products, zones, offers, nearest }: Props) {
    const [container, map] = useMap();
    const [picked, setPicked] = useState<number>();
    const [problem, setProblem] = useState('');
    const offer = offers.find((o) => o.zone_id === picked) ?? offers[0];

    useZones(map, zones, offer?.zone_id);
    useBranches(map, branches);

    const ask = useCallback((lng: number, lat: number) => {
        setProblem('');
        router.post(
            '/lookups',
            { location: { type: 'Point', coordinates: [lng, lat] } },
            {
                preserveState: true,
                preserveScroll: true,
                onError: () => setProblem("That place isn't on the map. Choose another one."),
            },
        );
    }, []);

    useEffect(() => {
        if (!map) return;
        map.getCanvas().style.cursor = 'crosshair';
        const listener = map.on('click', ({ lngLat }) => {
            const { lng, lat } = lngLat.wrap();
            ask(lng, lat);
        });
        if (zones.features.length > 0) map.fitBounds(boundsOf(zonePositions(zones)), { padding: 40, animate: false });

        return () => listener.unsubscribe();
        // The view follows the zones once, when the map has loaded.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [map, ask]);

    useEffect(() => {
        if (!map || !at) return;
        const marker = new Marker({ color: poppy }).setLngLat(at.coordinates as [number, number]).addTo(map);

        return () => void marker.remove();
    }, [map, at]);

    function locate() {
        navigator.geolocation.getCurrentPosition(
            ({ coords }) => {
                map?.flyTo({ center: [coords.longitude, coords.latitude], zoom: 13 });
                ask(coords.longitude, coords.latitude);
            },
            () => setProblem("Your browser didn't share your location. Click your street on the map instead."),
        );
    }

    return (
        <div className="flex h-dvh flex-col md:flex-row-reverse">
            <div
                ref={container}
                className="h-[42dvh] shrink-0 md:h-auto md:flex-1"
                aria-label="Map of delivery areas"
            />

            <main className="flex-1 overflow-y-auto border-ink md:w-[27rem] md:flex-none md:border-r-4">
                <header className="flex items-end justify-between bg-ink px-6 pt-6 pb-5 text-white">
                    <h1 className="text-6xl leading-[0.8] font-extrabold tracking-tighter">Kruste</h1>
                    <Link href="/login" className="text-sm font-semibold hover:underline">
                        Staff
                    </Link>
                </header>

                <div className="space-y-6 p-6">
                    {!at && (
                        <p className="text-2xl leading-tight font-semibold">
                            Bread by bike, still warm. Click your street on the map to see who bakes for you.
                        </p>
                    )}
                    {at && offers.length === 0 && <NotYet nearest={nearest} />}
                    {offer && (
                        <>
                            <fieldset>
                                <legend className="text-2xl leading-tight font-semibold">
                                    {offers.length === 1
                                        ? 'One branch delivers to you'
                                        : `${offers.length} branches deliver to you`}
                                </legend>
                                <div className="mt-3 space-y-2">
                                    {offers.map((o) => (
                                        <label
                                            key={o.zone_id}
                                            className="flex cursor-pointer items-baseline gap-3 rounded-md border-2 border-ink/20 px-4 py-3 has-checked:border-ink has-checked:bg-butter"
                                        >
                                            <input
                                                type="radio"
                                                name="offer"
                                                checked={o.zone_id === offer.zone_id}
                                                onChange={() => setPicked(o.zone_id)}
                                                className="accent-ink"
                                            />
                                            <span className="flex-1">
                                                <span className="font-semibold">{o.branch_name}</span>
                                                <span className="block text-sm">
                                                    {distance(o.distance)} away, orders from {money(o.minimum_cents)}
                                                </span>
                                                <span className="block text-sm">{openOrders(o.open_orders)}</span>
                                            </span>
                                            <span className="text-sm font-semibold">{fee(o.fee_cents)}</span>
                                        </label>
                                    ))}
                                </div>
                            </fieldset>
                            <Basket
                                offer={offer}
                                at={at!}
                                products={products}
                                // The branches may be in another order if the form comes back with errors.
                                onSubmit={() => setPicked(offer.zone_id)}
                            />
                        </>
                    )}

                    {problem && (
                        <p role="alert" className="font-semibold text-poppy">
                            {problem}
                        </p>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <button type="button" onClick={locate} className="button-quiet">
                            Use my location
                        </button>
                        <button
                            type="button"
                            disabled={!map}
                            onClick={() => {
                                const { lng, lat } = map!.getCenter().wrap();
                                ask(lng, lat);
                            }}
                            className="button-quiet"
                        >
                            Use the middle of the map
                        </button>
                    </div>
                </div>
            </main>
        </div>
    );
}

function NotYet({ nearest }: { nearest: NearbyBranch[] }) {
    return (
        <section>
            <h2 className="text-2xl leading-tight font-semibold">We don&apos;t deliver there yet</h2>
            <p className="mt-2">
                We&apos;ve counted your request, and it helps us choose where to ride next. Until then, collect your
                bread here:
            </p>
            <ul className="mt-3 space-y-2">
                {nearest.map((branch) => (
                    <li key={branch.id} className="flex justify-between gap-4 rounded-md bg-flour px-4 py-3">
                        <span>
                            <span className="font-semibold">{branch.name}</span>
                            <span className="block text-sm">{branch.address}</span>
                        </span>
                        <span className="text-sm font-semibold whitespace-nowrap">{distance(branch.distance)}</span>
                    </li>
                ))}
            </ul>
        </section>
    );
}

interface BasketProps {
    offer: Offer;
    at: Point;
    products: Product[];
    onSubmit: () => void;
}

function Basket({ offer, at, products, onSubmit }: BasketProps) {
    const [quantities, setQuantities] = useState<Record<number, number>>({});
    const { data, setData, post, transform, processing, errors } = useForm({ name: '', phone: '', address: '' });
    const messages = errors as Record<string, string | undefined>;
    const subtotal = products.reduce((sum, p) => sum + p.price_cents * (quantities[p.id] ?? 0), 0);
    const missing = offer.minimum_cents - subtotal;

    function change(id: number, by: number) {
        setQuantities((q) => ({ ...q, [id]: Math.min(50, Math.max(0, (q[id] ?? 0) + by)) }));
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        onSubmit();
        transform((form) => ({
            ...form,
            zone_id: offer.zone_id,
            location: at,
            items: Object.entries(quantities)
                .filter(([, quantity]) => quantity > 0)
                .map(([id, quantity]) => ({ product_id: Number(id), quantity })),
        }));
        post('/orders', { preserveScroll: true });
    }

    return (
        <form onSubmit={submit} className="space-y-5">
            <ul className="divide-y-2 divide-flour">
                {products.map((product) => (
                    <li key={product.id} className="flex items-center gap-3 py-2">
                        <span className="flex-1">{product.name}</span>
                        <span className="tabular-nums">{money(product.price_cents)}</span>
                        <span className="flex items-center gap-1">
                            <Step
                                label={`Remove one ${product.name}`}
                                sign="−"
                                disabled={!quantities[product.id]}
                                onClick={() => change(product.id, -1)}
                            />
                            <output aria-label={`${product.name} in basket`} className="w-6 text-center tabular-nums">
                                {quantities[product.id] ?? 0}
                            </output>
                            <Step label={`Add one ${product.name}`} sign="+" onClick={() => change(product.id, 1)} />
                        </span>
                    </li>
                ))}
            </ul>

            <Field
                label="Name"
                value={data.name}
                onChange={(v) => setData('name', v)}
                error={messages.name}
                autoComplete="name"
            />
            <Field
                label="Phone"
                value={data.phone}
                onChange={(v) => setData('phone', v)}
                error={messages.phone}
                autoComplete="tel"
            />
            <Field
                label="Street, house number and floor"
                value={data.address}
                onChange={(v) => setData('address', v)}
                error={messages.address}
                autoComplete="street-address"
            />

            {(messages.items ?? messages.zone_id) && (
                <p role="alert" className="font-semibold text-poppy">
                    {messages.items ?? messages.zone_id}
                </p>
            )}
            <button type="submit" disabled={processing || missing > 0} className="button w-full">
                {missing > 0
                    ? `Add ${money(missing)} more to order`
                    : `Place order for ${money(subtotal + offer.fee_cents)}`}
            </button>
        </form>
    );
}

function Step({ label, sign, ...button }: { label: string; sign: string; disabled?: boolean; onClick: () => void }) {
    return (
        <button
            type="button"
            aria-label={label}
            className="size-8 rounded-full bg-flour text-lg leading-none font-semibold text-ink hover:bg-ink hover:text-white disabled:pointer-events-none disabled:opacity-40"
            {...button}
        >
            {sign}
        </button>
    );
}

interface FieldProps {
    label: string;
    value: string;
    onChange: (value: string) => void;
    error?: string;
    autoComplete: string;
}

function Field({ label, value, onChange, error, autoComplete }: FieldProps) {
    return (
        <label className="block font-semibold">
            {label}
            <input
                className="field font-normal"
                value={value}
                required
                autoComplete={autoComplete}
                aria-invalid={error ? true : undefined}
                onChange={(event) => onChange(event.target.value)}
            />
            {error && <span className="mt-1 block text-sm text-poppy">{error}</span>}
        </label>
    );
}
