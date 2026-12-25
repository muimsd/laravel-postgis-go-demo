import { Link, router, useForm } from '@inertiajs/react';
import type { FeatureCollection } from 'geojson';
import type { MapLayerMouseEvent, MapMouseEvent } from 'maplibre-gl';
import { type FormEvent, useEffect, useMemo, useRef, useState } from 'react';

import StaffLayout from '@/components/StaffLayout';
import { boundsOf, butter, ink, useBranches, useDemand, useGeoJSON, useMap, useZones, zonePositions } from '@/lib/map';
import type { Branch, Zone, ZoneMap } from '@/types';

interface Props {
    zone: Zone | null;
    zones: ZoneMap;
    branches: Branch[];
}

type Corner = [number, number];

const layers: Parameters<typeof useGeoJSON>[3] = [
    {
        id: 'draft-fill',
        type: 'fill',
        source: 'draft',
        filter: ['==', ['geometry-type'], 'Polygon'],
        paint: { 'fill-color': butter, 'fill-opacity': 0.5 },
    },
    {
        id: 'draft-line',
        type: 'line',
        source: 'draft',
        filter: ['==', ['geometry-type'], 'LineString'],
        paint: { 'line-color': ink, 'line-width': 3 },
    },
    {
        id: 'draft-middles',
        type: 'circle',
        source: 'draft',
        filter: ['==', ['get', 'kind'], 'middle'],
        paint: { 'circle-radius': 5, 'circle-color': '#fff', 'circle-stroke-width': 2, 'circle-stroke-color': ink },
    },
    {
        id: 'draft-corners',
        type: 'circle',
        source: 'draft',
        filter: ['==', ['get', 'kind'], 'corner'],
        paint: {
            'circle-radius': 8,
            'circle-color': ['case', ['get', 'selected'], butter, ink],
            'circle-stroke-width': 3,
            'circle-stroke-color': ['case', ['get', 'selected'], ink, '#fff'],
        },
    },
];

/** The outline as features: its area or line, a handle on each corner, and one between them to add another. */
function draft(corners: Corner[], closed: boolean, selected: number | null): FeatureCollection {
    const features: FeatureCollection['features'] = corners.map((coordinates, index) => ({
        type: 'Feature',
        properties: { kind: 'corner', index, selected: index === selected },
        geometry: { type: 'Point', coordinates },
    }));
    const outline = closed ? [...corners, corners[0]] : corners;
    if (outline.length > 1) {
        // A line of its own, because the map leaves out an area whose crossing halves cancel out.
        features.push({ type: 'Feature', properties: {}, geometry: { type: 'LineString', coordinates: outline } });
    }
    if (closed) {
        features.push({ type: 'Feature', properties: {}, geometry: { type: 'Polygon', coordinates: [outline] } });
        corners.forEach(([x, y], index) => {
            const [nextX, nextY] = outline[index + 1];
            features.push({
                type: 'Feature',
                properties: { kind: 'middle', index },
                geometry: { type: 'Point', coordinates: [(x + nextX) / 2, (y + nextY) / 2] },
            });
        });
    }

    return { type: 'FeatureCollection', features };
}

export default function Edit({ zone, zones, branches }: Props) {
    const [container, map] = useMap();
    const [corners, setCorners] = useState<Corner[]>(() => (zone?.area.coordinates[0].slice(0, -1) ?? []) as Corner[]);
    const [closed, setClosed] = useState(zone !== null);
    const [selected, setSelected] = useState<number | null>(null);
    const others = useMemo(
        () => ({ ...zones, features: zones.features.filter((feature) => feature.id !== zone?.id) }),
        [zones, zone],
    );
    const features = useMemo(() => draft(corners, closed, selected), [corners, closed, selected]);

    useZones(map, others);
    useBranches(map, branches);
    useDemand(map);
    useGeoJSON(map, 'draft', features, layers);

    // The map's listeners stay the same while the outline changes.
    const latest = useRef({ corners, closed });
    latest.current = { corners, closed };

    useEffect(() => {
        if (!map) return;
        const canvas = map.getCanvas();

        const click = (event: MapMouseEvent) => {
            const { corners, closed } = latest.current;
            if (closed) {
                if (map.queryRenderedFeatures(event.point, { layers: ['draft-corners'] }).length === 0)
                    setSelected(null);
                return;
            }
            const hit = map.queryRenderedFeatures(event.point, { layers: ['draft-corners'] })[0];
            if (hit?.properties.index === 0 && corners.length > 2) {
                setClosed(true);
                return;
            }
            if (!hit) setCorners([...corners, event.lngLat.toArray() as Corner]);
        };

        const drag = (index: number) => {
            const move = (event: MapMouseEvent) => {
                setCorners((all) =>
                    all.map((corner, i) => (i === index ? (event.lngLat.toArray() as Corner) : corner)),
                );
            };
            const moving = map.on('mousemove', move);
            // On the window, because the button may be released outside the map.
            window.addEventListener('mouseup', () => moving.unsubscribe(), { once: true });
        };
        const grabCorner = (event: MapLayerMouseEvent) => {
            if (!latest.current.closed) return;
            event.preventDefault();
            const index = event.features![0].properties.index as number;
            setSelected(index);
            drag(index);
        };
        const grabMiddle = (event: MapLayerMouseEvent) => {
            if (event.defaultPrevented) return;
            event.preventDefault();
            const index = (event.features![0].properties.index as number) + 1;
            setCorners((all) => all.toSpliced(index, 0, event.lngLat.toArray() as Corner));
            setSelected(index);
            drag(index);
        };
        const pointer = () => void (canvas.style.cursor = 'pointer');
        const cross = () => void (canvas.style.cursor = 'crosshair');

        cross();
        const listeners = [
            map.on('click', click),
            map.on('mousedown', 'draft-corners', grabCorner),
            map.on('mousedown', 'draft-middles', grabMiddle),
            ...['draft-corners', 'draft-middles'].flatMap((layer) => [
                map.on('mouseenter', layer, pointer),
                map.on('mouseleave', layer, cross),
            ]),
        ];
        const around = zone ? zone.area.coordinates[0] : zonePositions(zones);
        if (around.length > 0) map.fitBounds(boundsOf(around), { padding: 60, animate: false });

        return () => listeners.forEach((listener) => listener.unsubscribe());
        // The listeners and the first view don't change with the page's data.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [map]);

    const { data, setData, transform, submit, processing, errors } = useForm({
        name: zone?.name ?? '',
        branch_id: zone?.branch_id ?? branches[0]?.id,
        fee: ((zone?.fee_cents ?? 200) / 100).toFixed(2),
        minimum: ((zone?.minimum_cents ?? 1000) / 100).toFixed(2),
    });
    const messages = errors as Record<string, string | undefined>;

    function save(event: FormEvent) {
        event.preventDefault();
        transform(({ fee, minimum, ...form }) => ({
            ...form,
            fee_cents: Math.round(Number(fee) * 100),
            minimum_cents: Math.round(Number(minimum) * 100),
            area: { type: 'Polygon', coordinates: [[...corners, corners[0]]] },
        }));
        submit(zone ? 'put' : 'post', zone ? `/zones/${zone.id}` : '/zones');
    }

    return (
        <StaffLayout>
            <main className="flex flex-1 flex-col md:flex-row">
                <form onSubmit={save} className="space-y-4 p-6 md:w-96">
                    <h1 className="text-3xl leading-tight font-semibold">
                        {zone ? `Edit ${zone.name}` : 'Draw a zone'}
                    </h1>
                    <p>
                        {closed
                            ? 'Drag a corner to move it. Drag a white dot to add one.'
                            : corners.length < 3
                              ? 'Click the map at each corner of the zone. Red dots asked for delivery and have none.'
                              : 'Add more corners, or click the first one to finish.'}
                    </p>
                    <div className="flex flex-wrap gap-2">
                        {closed && (
                            <button
                                type="button"
                                className="button-quiet"
                                disabled={selected === null || corners.length <= 3}
                                onClick={() => {
                                    setCorners(corners.toSpliced(selected!, 1));
                                    setSelected(null);
                                }}
                            >
                                Remove corner
                            </button>
                        )}
                        {!closed && corners.length > 2 && (
                            <button type="button" className="button-quiet" onClick={() => setClosed(true)}>
                                Finish outline
                            </button>
                        )}
                        {corners.length > 0 && (
                            <button
                                type="button"
                                className="button-quiet"
                                onClick={() => {
                                    setCorners([]);
                                    setClosed(false);
                                    setSelected(null);
                                }}
                            >
                                Start over
                            </button>
                        )}
                    </div>
                    {(messages.area ?? messages['area.type']) && (
                        <p role="alert" className="font-semibold text-poppy">
                            {messages.area ?? messages['area.type']}
                        </p>
                    )}

                    <Input label="Name" error={messages.name}>
                        <input
                            className="field font-normal"
                            required
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                        />
                    </Input>
                    <Input label="Branch" error={messages.branch_id}>
                        <select
                            className="field font-normal"
                            value={data.branch_id}
                            onChange={(e) => setData('branch_id', Number(e.target.value))}
                        >
                            {branches.map((branch) => (
                                <option key={branch.id} value={branch.id}>
                                    {branch.name}
                                </option>
                            ))}
                        </select>
                    </Input>
                    <div className="grid grid-cols-2 gap-4">
                        <Input label="Fee in €" error={messages.fee_cents}>
                            <input
                                type="number"
                                min="0"
                                step="0.01"
                                className="field font-normal"
                                value={data.fee}
                                onChange={(e) => setData('fee', e.target.value)}
                            />
                        </Input>
                        <Input label="Orders from, in €" error={messages.minimum_cents}>
                            <input
                                type="number"
                                min="0"
                                step="0.01"
                                className="field font-normal"
                                value={data.minimum}
                                onChange={(e) => setData('minimum', e.target.value)}
                            />
                        </Input>
                    </div>
                    <div className="flex flex-wrap items-center gap-3 pt-2">
                        <button type="submit" className="button" disabled={!closed || processing}>
                            Save zone
                        </button>
                        <Link href="/zones" className="font-semibold text-ink underline">
                            Cancel
                        </Link>
                        {zone && <Delete zone={zone} />}
                    </div>
                </form>
                <div ref={container} className="min-h-[60dvh] flex-1" aria-label="Map to draw the zone on" />
            </main>
        </StaffLayout>
    );
}

/** Asks once more in place, because a zone can't be restored. */
function Delete({ zone }: { zone: Zone }) {
    const [asked, setAsked] = useState(false);

    return (
        <button
            type="button"
            className="ml-auto font-semibold text-poppy underline"
            onClick={() => (asked ? router.delete(`/zones/${zone.id}`) : setAsked(true))}
            onBlur={() => setAsked(false)}
        >
            {asked ? 'Really delete it?' : 'Delete zone'}
        </button>
    );
}

function Input({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="block font-semibold">
            {label}
            {children}
            {error && <span className="mt-1 block text-sm text-poppy">{error}</span>}
        </label>
    );
}
