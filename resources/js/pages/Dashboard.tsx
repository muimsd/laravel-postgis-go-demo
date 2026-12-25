import { Link } from '@inertiajs/react';
import { useEffect } from 'react';

import StaffLayout from '@/components/StaffLayout';
import { area } from '@/lib/format';
import { boundsOf, useBranches, useDemand, useMap, useZones, zonePositions } from '@/lib/map';
import type { Branch, ZoneMap } from '@/types';

interface Props {
    summary: { lookups: number; unserved: number; covered_area: number };
    zones: ZoneMap;
    branches: Branch[];
}

export default function Dashboard({ summary, zones, branches }: Props) {
    const [container, map] = useMap();
    useZones(map, zones);
    useBranches(map, branches);
    useDemand(map);

    useEffect(() => {
        if (map && zones.features.length > 0) {
            map.fitBounds(boundsOf(zonePositions(zones)), { padding: 60, animate: false });
        }
    }, [map, zones]);

    return (
        <StaffLayout>
            <main className="flex flex-1 flex-col md:flex-row">
                <section className="space-y-4 p-6 md:w-96">
                    <h1 className="text-3xl leading-tight font-semibold">
                        {summary.unserved === 0
                            ? 'Your zones cover everyone who asked for delivery'
                            : `${summary.unserved} of ${summary.lookups} people asked for delivery where nobody rides`}
                    </h1>
                    <p>
                        Each red dot is one of them, from the last 30 days and to the nearest 100 metres. Draw a zone
                        around a cluster and its dots go away.
                    </p>
                    <p>Your zones cover {area(summary.covered_area)} together.</p>
                    <Link href="/zones/create" className="button">
                        Draw a zone
                    </Link>
                </section>
                <div ref={container} className="min-h-[60dvh] flex-1" aria-label="Map of unserved requests" />
            </main>
        </StaffLayout>
    );
}
