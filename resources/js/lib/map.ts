import 'maplibre-gl/dist/maplibre-gl.css';
import type { FeatureCollection } from 'geojson';
import {
    type AddLayerObject,
    type ExpressionSpecification,
    type GeoJSONSource,
    LngLatBounds,
    Map as MapLibreMap,
    NavigationControl,
    setWorkerUrl,
} from 'maplibre-gl';
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
import { useEffect, useRef, useState } from 'react';

import type { Branch, ZoneMap } from '@/types';

setWorkerUrl(workerUrl);

export const ink = '#16308f';
export const butter = '#ffd23f';
export const poppy = '#c22a1a';

/** Makes a map in the element that gets the ref. The map is null until it has loaded. */
export function useMap(): [React.RefObject<HTMLDivElement | null>, MapLibreMap | null] {
    const container = useRef<HTMLDivElement>(null);
    const [map, setMap] = useState<MapLibreMap | null>(null);

    useEffect(() => {
        const created = new MapLibreMap({
            container: container.current!,
            style: 'https://tiles.openfreemap.org/styles/positron',
            center: [13.39, 52.51],
            zoom: 11,
        });
        created.addControl(new NavigationControl({ showCompass: false }), 'bottom-right');
        created.on('load', () => setMap(created));

        return () => {
            setMap(null);
            created.remove();
        };
    }, []);

    return [container, map];
}

type Layer = AddLayerObject & { id: string };

/** Shows GeoJSON on the map, in layers that must stay the same between renders. */
export function useGeoJSON(map: MapLibreMap | null, id: string, data: FeatureCollection, layers: Layer[]) {
    useEffect(() => {
        if (!map) return;
        const source = map.getSource<GeoJSONSource>(id);
        if (source) {
            void source.setData(data);
            return;
        }
        map.addSource(id, { type: 'geojson', data });
        for (const layer of layers) map.addLayer({ ...layer, source: id } as AddLayerObject);
    }, [map, id, data, layers]);
}

const zoneLayers: Layer[] = [
    { id: 'zones-fill', type: 'fill', source: 'zones', paint: { 'fill-color': ink, 'fill-opacity': 0.1 } },
    { id: 'zones-line', type: 'line', source: 'zones', paint: { 'line-color': ink, 'line-width': 1.5 } },
];

/** Draws every zone, with the chosen one in butter. */
export function useZones(map: MapLibreMap | null, zones: ZoneMap, chosen?: number) {
    useGeoJSON(map, 'zones', zones, zoneLayers);
    useEffect(() => {
        if (!map?.getLayer('zones-fill')) return;
        const isChosen: ExpressionSpecification = ['==', ['id'], chosen ?? -1];
        map.setPaintProperty('zones-fill', 'fill-color', ['case', isChosen, butter, ink]);
        map.setPaintProperty('zones-fill', 'fill-opacity', ['case', isChosen, 0.55, 0.1]);
        map.setPaintProperty('zones-line', 'line-width', ['case', isChosen, 3, 1.5]);
    }, [map, chosen, zones]);
}

const branchLayers: Layer[] = [
    {
        id: 'branches',
        type: 'circle',
        source: 'branches',
        paint: { 'circle-radius': 7, 'circle-color': ink, 'circle-stroke-width': 3, 'circle-stroke-color': '#fff' },
    },
    {
        id: 'branches-name',
        type: 'symbol',
        source: 'branches',
        layout: {
            'text-field': ['get', 'name'],
            'text-font': ['Noto Sans Bold'],
            'text-size': 13,
            'text-anchor': 'top',
            'text-offset': [0, 0.8],
        },
        paint: { 'text-color': ink, 'text-halo-color': '#fff', 'text-halo-width': 2 },
    },
];

const branchFeatures = new WeakMap<Branch[], FeatureCollection>();

export function useBranches(map: MapLibreMap | null, branches: Branch[]) {
    let features = branchFeatures.get(branches);
    if (!features) {
        features = {
            type: 'FeatureCollection',
            features: branches.map(({ name, location }) => ({
                type: 'Feature',
                properties: { name },
                geometry: location,
            })),
        };
        branchFeatures.set(branches, features);
    }
    useGeoJSON(map, 'branches', features, branchLayers);
}

/** Shows a dot where someone asked for delivery and no zone covers them. Only staff can load it. */
export function useDemand(map: MapLibreMap | null) {
    useEffect(() => {
        if (!map || map.getSource('demand')) return;
        map.addSource('demand', {
            type: 'vector',
            tiles: [`${window.location.origin}/dashboard/demand/{z}/{x}/{y}`],
            maxzoom: 14,
        });
        map.addLayer({
            id: 'demand',
            type: 'circle',
            source: 'demand',
            'source-layer': 'demand',
            paint: {
                'circle-radius': ['interpolate', ['linear'], ['zoom'], 9, 2.5, 14, 8],
                'circle-color': poppy,
                'circle-opacity': 0.6,
            },
        });
    }, [map]);
}

/** Returns the box around some positions, to fit the map to. */
export function boundsOf(positions: number[][]): LngLatBounds {
    const bounds = new LngLatBounds();
    for (const [x, y] of positions) bounds.extend([x, y]);

    return bounds;
}

export const zonePositions = (zones: ZoneMap) => zones.features.flatMap((zone) => zone.geometry.coordinates[0]);
